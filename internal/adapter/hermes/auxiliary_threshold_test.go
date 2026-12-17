package hermes

// The tests in this file hold the requirements "Hermes compresses on the
// auxiliary model only when its window holds the threshold" and "A record that
// the previous release reads keeps its shape": Hermes' compression threshold,
// the compression slot that AIGW withholds, and the ownership record that the
// slots leave as it was.

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// Hermes' compression trigger, as agent/context_compressor.py of Hermes
// v0.23.5 computes it from the window and the `compression` section.
func TestCompressionThresholdIsHermesTrigger(t *testing.T) {
	for _, item := range []struct {
		name    string
		section string
		window  int
		want    int
	}{
		{name: "default ratio", window: 1_000_000, want: 500_000},
		{name: "the file's ratio", section: "  threshold: 0.4", window: 1_000_000, want: 400_000},
		{name: "a ratio as text", section: "  threshold: '0.4'", window: 1_000_000, want: 400_000},
		{name: "small window floor", window: 256_000, want: 192_000},
		{name: "small window keeps a higher ratio", section: "  threshold: 0.9", window: 256_000, want: 230_400},
		{name: "minimum floor bounded by 85 percent", window: 64_000, want: 54_400},
		{name: "a whole window", section: "  threshold: 1.0", window: 100_000, want: 85_000},
		{name: "token cap", section: "  threshold_tokens: 300000", window: 1_000_000, want: 300_000},
		{name: "token cap above the window", section: lines("  threshold: 0.95", "  threshold_tokens: 2000000"), window: 1_000_000, want: 950_000},
		{name: "no positive cap", section: "  threshold_tokens: 0", window: 1_000_000, want: 500_000},
		{name: "an unreadable ratio", section: "  threshold: half", window: 1_000_000, want: 1_000_000},
	} {
		t.Run(item.name, func(t *testing.T) {
			text := "terminal: {}\n"
			if item.section != "" {
				text = "compression:\n" + item.section + "\n"
			}
			root, err := parse([]byte(text))
			if err != nil {
				t.Fatal(err)
			}
			if got := compressionThreshold(root, item.window); got != item.want {
				t.Fatalf("threshold of %d tokens = %d, want %d", item.window, got, item.want)
			}
		})
	}
}

// Scenario "The auxiliary model's window is below the compression threshold":
// AIGW writes approval and title_generation, leaves compression as the file
// holds it, and reports both numbers. A compression slot that AIGW wrote
// before goes back to its original, and the file's own ratio decides.
func TestCompressionStaysWhereTheAuxiliaryWindowIsBelowTheThreshold(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	before, err := parse(original)
	if err != nil {
		t.Fatal(err)
	}
	main := domain.DefaultContextWindow
	threshold := compressionThreshold(before, main)
	for name, written := range map[string]bool{"first projection": false, "after AIGW wrote compression": true} {
		t.Run(name, func(t *testing.T) {
			path := writeHermes(t, original)
			if written {
				wide := auxiliaryDesired(main, main)
				applied(t, path, &wide)
			}
			narrow := auxiliaryDesired(main, threshold-1)
			plan := applied(t, path, &narrow)
			got := plan.Auxiliary()
			want := []adapter.WithheldSlot{{Slot: auxiliarySlotKey(compressionTask), Window: threshold - 1, Threshold: threshold}}
			if !slices.Equal(got.Withheld, want) || !slices.Equal(got.Written, slotKeys(false, "approval", "title_generation")) || got.UserSlots != nil {
				t.Fatalf("the plan's slots = %+v, want compression withheld at %+v", got, want)
			}
			after := projectedFile(t, path)
			for _, task := range []string{"approval", "title_generation"} {
				requireRoute(t, after, task, narrow.Auxiliary)
			}
			if got, want := encodedNode(t, slotBlock(after, compressionTask)), encodedNode(t, slotBlock(before, compressionTask)); got != want {
				t.Fatalf("compression became\n%s\nwant\n%s", got, want)
			}
			if got, want := recordKeys(t, path), slotKeys(true, "approval", "title_generation"); !slices.Equal(got, want) {
				t.Fatalf("the record's entries = %v, want %v", got, want)
			}
		})
	}
	t.Run("the file's ratio", func(t *testing.T) {
		path := writeHermes(t, original)
		var lowered int
		editRoot(t, path, func(root *yaml.Node) {
			section := mapping()
			setField(section, "threshold", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: "0.2"})
			setField(root, "compression", section)
			lowered = compressionThreshold(root, main)
		})
		if lowered >= threshold {
			t.Fatalf("a ratio of 0.2 gives %d tokens, not below %d", lowered, threshold)
		}
		narrow := auxiliaryDesired(main, threshold-1)
		if plan := applied(t, path, &narrow); !slices.Equal(plan.Auxiliary().Written, slotKeys(false, auxiliaryTasks...)) {
			t.Fatalf("at the file's ratio the plan's slots = %+v, want all three written", plan.Auxiliary())
		}
		requireRoute(t, projectedFile(t, path), compressionTask, narrow.Auxiliary)
	})
}

// D5: the ownership record and its digest are what they would be without
// the slots, so the previous release reads the file after a rollback, finds
// nothing changed outside AIGW, and decides the slots by the record of owned
// settings alone.
func TestTheOwnershipRecordIsTheSameWithAndWithoutTheSlots(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	with := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	without := with
	without.Auxiliary = Selection{}
	states := make([][]byte, 0, 2)
	for _, desired := range []Desired{with, without} {
		plan, err := prepare(writeHermes(t, original), &desired)
		if err != nil {
			t.Fatal(err)
		}
		states = append(states, plan.stateAfter)
	}
	if !bytes.Equal(states[0], states[1]) {
		t.Fatalf("the ownership record with slots\n%s\ndiffers from the one without\n%s", states[0], states[1])
	}
	path := writeHermes(t, original)
	applied(t, path, &with)
	if _, changed, err := ObserveSelection(path); err != nil || changed {
		t.Fatalf("the file with slots reads as changed outside AIGW: %t, %v", changed, err)
	}
	state, err := os.ReadFile(path + adapter.StateSuffix)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(state, states[0]) {
		t.Fatalf("the written ownership record\n%s\nwant\n%s", state, states[0])
	}
}

// Compensation gives back the configuration, the record of owned settings and
// the ownership record exactly as they were.
func TestRollbackRestoresTheSlotsAndBothRecords(t *testing.T) {
	path := writeHermes(t, canonical(t, auxiliaryFile))
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	desired.Auxiliary = Selection{}
	applied(t, path, &desired)
	files := []string{path, path + adapter.StateSuffix, adapter.OwnedSettingsPath(path)}
	before := make([][]byte, len(files))
	for index, file := range files {
		before[index], _ = os.ReadFile(file)
	}
	desired = auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	desired.SelectedModel = "fast-model"
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	if got := recordKeys(t, path); len(got) != len(auxiliaryTasks) {
		t.Fatalf("the projection recorded %v", got)
	}
	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	for index, file := range files {
		got, err := os.ReadFile(file)
		if before[index] == nil && !os.IsNotExist(err) {
			t.Fatalf("rollback left %s", file)
		}
		if before[index] != nil && !bytes.Equal(got, before[index]) {
			t.Fatalf("rollback gave %s\n%s\nwant\n%s", file, got, before[index])
		}
	}
}

// A verification projects the slots into its isolated copy.
func TestVerificationCarriesTheSlots(t *testing.T) {
	path := writeHermes(t, canonical(t, auxiliaryFile))
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	data, err := plan.PrepareVerification()
	if err != nil {
		t.Fatal(err)
	}
	root, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range auxiliaryTasks {
		requireRoute(t, root, task, desired.Auxiliary)
	}
}

// Risk "The previous release withdraws Hermes after a rollback": the previous
// release withdrew its providers and its ownership record, and only the record
// of owned settings says what is AIGW's. A withdrawal returns the slots that
// it records, removes the record, and leaves the rest of the file as it is.
func TestAWithdrawalWithOnlyTheOwnedRecordReturnsTheSlots(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	path := writeHermes(t, original)
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	applied(t, path, &desired)
	if err := os.Remove(path + adapter.StateSuffix); err != nil {
		t.Fatal(err)
	}
	editRoot(t, path, func(root *yaml.Node) {
		setField(field(root, "providers"), auxiliaryEntry, nil)
		setField(root, "model", nil)
	})
	projected := projectedFile(t, path)
	applied(t, path, nil)
	after := projectedFile(t, path)
	before, err := parse(original)
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range auxiliaryTasks {
		if got, want := encodedNode(t, slotBlock(after, task)), encodedNode(t, slotBlock(before, task)); got != want {
			t.Fatalf("%s became\n%s\nwant\n%s", task, got, want)
		}
	}
	if got, want := encodedNode(t, field(after, "providers")), encodedNode(t, field(projected, "providers")); got != want {
		t.Fatalf("the withdrawal changed the provider entries without their record:\n%s\nwant\n%s", got, want)
	}
	if _, err := os.Stat(adapter.OwnedSettingsPath(path)); !os.IsNotExist(err) {
		t.Fatalf("the withdrawal left the record of owned settings: %v", err)
	}
}

// A withdrawal without Hermes' ownership record refuses a configuration that
// still holds AIGW's provider entries: an aigw or aigw-... ID, or a key_cmd
// that invokes AIGW's credential command. The file stays unchanged.
func TestAWithdrawalWithoutTheRecordRefusesRemainingProviders(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	cases := map[string]func(root *yaml.Node){
		"aigw- provider": func(root *yaml.Node) {},
		"aigw provider": func(root *yaml.Node) {
			providers := field(root, "providers")
			setField(providers, auxiliaryEntry, nil)
			provider := mapping()
			setString(provider, providerFieldKeyCommand, "aigw credential hermes projection-test")
			setField(providers, legacyProviderID, provider)
		},
		"credential command under another ID": func(root *yaml.Node) {
			providers := field(root, "providers")
			setField(providers, auxiliaryEntry, nil)
			provider := mapping()
			setString(provider, providerFieldKeyCommand, "'/usr/local/bin/aigw' credential hermes projection-test")
			setField(providers, "gateway", provider)
		},
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeHermes(t, original)
			applied(t, path, &desired)
			if err := os.Remove(path + adapter.StateSuffix); err != nil {
				t.Fatal(err)
			}
			editRoot(t, path, edit)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = prepare(path, nil)
			if status, refused := adapter.ConflictStatus(err); !refused || !strings.Contains(status.Issue, "config.yaml.aigw-state.json") {
				t.Fatalf("the withdrawal = %v", err)
			}
			if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
				t.Fatalf("the refusal changed the file:\n%s", after)
			}
		})
	}
}

// A file without AIGW's provider entries withdraws as unchanged when no
// record remains.
func TestAWithdrawalWithoutTheRecordLeavesAFileWithoutAIGWContentUnchanged(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	path := writeHermes(t, original)
	editRoot(t, path, func(root *yaml.Node) {
		providers := mapping()
		provider := mapping()
		setString(provider, providerFieldBaseURL, "https://mine.test/v1")
		setField(providers, "mine", provider)
		setField(root, "providers", providers)
	})
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := prepare(path, nil)
	if err != nil || plan.Action != "unchanged" {
		t.Fatalf("the withdrawal = %#v, %v", plan, err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
		t.Fatalf("the withdrawal changed the file:\n%s", after)
	}
}
