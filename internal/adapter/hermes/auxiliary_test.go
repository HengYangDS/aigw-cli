package hermes

// The tests in this file hold the requirements "Hermes runs approval, titles
// and compression on the auxiliary model", "A Hermes auxiliary slot that the
// user set stays the user's" and the scenario "An auxiliary block keeps the
// keys that AIGW does not write": which slots AIGW writes, what it records of
// them, and that withdrawal gives each back as it was.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// auxiliaryEntry is the provider entry that auxiliaryDesired writes.
const auxiliaryEntry = "aigw-gateway-anthropic"

// auxiliaryDesired is a projection whose selection, main-model, has the
// auxiliary model fast-model of the same entry, at the windows main and fast.
func auxiliaryDesired(main, fast int) Desired {
	return Desired{
		SelectedProvider: auxiliaryEntry, SelectedModel: "main-model",
		Providers: []Provider{{
			ID: auxiliaryEntry, Models: []Model{{ID: "main-model", ContextWindow: main}, {ID: "fast-model", ContextWindow: fast}},
			Endpoint: "https://gateway.test", Protocol: "anthropic", CredentialCommand: "aigw credential hermes auxiliary-test",
		}},
		Auxiliary: Selection{Provider: auxiliaryEntry, Model: "fast-model"},
	}
}

// auxiliaryFile is a Hermes configuration in the shape that Hermes writes:
// the three slots on auto in several spellings, each with keys that AIGW does
// not write in several quotings, title_generation without a model key, and
// tasks that AIGW leaves, one of them pinned to a local model.
var auxiliaryFile = lines(
	"auxiliary:",
	"  transient_retries: 2",
	"  vision:",
	"    provider: custom:ollama",
	"    model: qwen3.8:27b-mlx",
	"    base_url: http://localhost:11434/v1",
	"    timeout: 120",
	"  compression:",
	"    provider: auto",
	"    model: ''",
	"    base_url: ''",
	"    api_key: ''",
	"    timeout: 120",
	"    extra_body: {}",
	`    reasoning_effort: ""`,
	"  approval:",
	`    provider: "auto" # the main model`,
	"    model:",
	"    timeout: 30",
	"    extra_body:",
	"      provider: {order: [anthropic], sort: throughput}",
	"    reasoning_effort: 'low'",
	"  title_generation:",
	"    provider: auto",
	"    timeout: 30",
	`    extra_body: {"temperature": 0.2}`,
	`    reasoning_effort: ""`,
	"  mcp:",
	"    provider: auto",
	"    model: ''",
	"  background_review:",
	"    enabled: true",
	"    provider: auto",
	"terminal:",
	"  backend: local",
)

// untouchedTasks are the blocks of auxiliaryFile that AIGW leaves.
var untouchedTasks = []string{"transient_retries", "vision", "mcp", "background_review"}

// canonical is text as AIGW encodes it, so that a file that AIGW gives back
// compares byte for byte.
func canonical(t *testing.T, text string) []byte {
	t.Helper()
	root, err := parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	data, err := encode(root)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// writeHermes writes data as Hermes' configuration in a new directory.
func writeHermes(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// applied prepares desired, nil for a withdrawal, at path and applies it.
func applied(t *testing.T, path string, desired *Desired) Plan {
	t.Helper()
	plan, err := prepare(path, desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	return plan
}

// slotBlock is task's block in root.
func slotBlock(root *yaml.Node, task string) *yaml.Node {
	return field(field(root, auxiliarySection), task)
}

// encodedNode is node as AIGW encodes it.
func encodedNode(t *testing.T, node *yaml.Node) string {
	t.Helper()
	if node == nil {
		return "<absent>"
	}
	data, err := encode(node)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// withoutRoute is block without its provider and model, as AIGW encodes it:
// the keys that AIGW leaves, with their values, order and quoting.
func withoutRoute(t *testing.T, block *yaml.Node) string {
	t.Helper()
	rest := mapping()
	for index := 0; index+1 < len(block.Content); index += 2 {
		if key := block.Content[index].Value; key != "provider" && key != "model" {
			rest.Content = append(rest.Content, block.Content[index], block.Content[index+1])
		}
	}
	return encodedNode(t, rest)
}

// keysOf is the keys of a mapping, in their order.
func keysOf(node *yaml.Node) []string {
	var keys []string
	for index := 0; node != nil && index+1 < len(node.Content); index += 2 {
		keys = append(keys, node.Content[index].Value)
	}
	return keys
}

// recordKeys is the sorted keys of the record of owned settings beside path,
// nil when there is no record.
func recordKeys(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(adapter.OwnedSettingsPath(path))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var record adapter.OwnedSettings
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(record.Keys))
	for key := range record.Keys {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// slotKeys is the record's and status's keys of tasks, sorted when sorted is
// set.
func slotKeys(sorted bool, tasks ...string) []string {
	keys := make([]string, 0, len(tasks))
	for _, task := range tasks {
		keys = append(keys, auxiliarySlotKey(task))
	}
	if sorted {
		slices.Sort(keys)
	}
	return keys
}

// requireRoute fails unless task's slot in root names route.
func requireRoute(t *testing.T, root *yaml.Node, task string, route Selection) {
	t.Helper()
	block := slotBlock(root, task)
	if got := (Selection{Provider: scalar(field(block, "provider")), Model: scalar(field(block, "model"))}); got != route {
		t.Fatalf("slot %s names %+v, want %+v", task, got, route)
	}
}

// Scenario "The slots are on `auto`" and "An auxiliary block keeps the keys
// that AIGW does not write".
func TestAuxiliarySlotsOnAutoNameAIGWsEntryAndKeepTheirOtherKeys(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	path := writeHermes(t, original)
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(plan.Effects(), adapter.OwnedSettingsPath(path)) {
		t.Fatalf("the plan's effects %v leave out the record of owned settings", plan.Effects())
	}
	if got := plan.Auxiliary(); !slices.Equal(got.Written, slotKeys(false, auxiliaryTasks...)) || got.UserSlots != nil || got.Withheld != nil {
		t.Fatalf("the plan's slots = %+v, want the three written", got)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	before, err := parse(original)
	if err != nil {
		t.Fatal(err)
	}
	after := projectedFile(t, path)
	for _, task := range auxiliaryTasks {
		requireRoute(t, after, task, desired.Auxiliary)
		was, is := slotBlock(before, task), slotBlock(after, task)
		if got, want := withoutRoute(t, is), withoutRoute(t, was); got != want {
			t.Errorf("slot %s keeps\n%s\nwant\n%s", task, got, want)
		}
		want := keysOf(was)
		if !slices.Contains(want, "model") {
			want = append(want, "model")
		}
		if got := keysOf(is); !slices.Equal(got, want) {
			t.Errorf("slot %s keys = %v, want %v", task, got, want)
		}
	}
	if comment := field(slotBlock(after, "approval"), "provider").LineComment; comment != "# the main model" {
		t.Errorf("the comment on approval's provider = %q", comment)
	}
	for _, task := range untouchedTasks {
		if got, want := encodedNode(t, slotBlock(after, task)), encodedNode(t, slotBlock(before, task)); got != want {
			t.Errorf("task %s = %s, want %s", task, got, want)
		}
	}
	if got, want := recordKeys(t, path), slotKeys(true, auxiliaryTasks...); !slices.Equal(got, want) {
		t.Fatalf("the record's entries = %v, want %v", got, want)
	}
	if plan, err = prepare(path, &desired); err != nil || plan.Action != "unchanged" {
		t.Fatalf("second pass = %s, %v", plan.Action, err)
	}
}

// Scenario "AIGW withdraws Hermes": each slot gets back what it held,
// absent keys and blocks, a null block and each quoting included, and the
// record goes with its last entry.
func TestWithdrawalReturnsEachAuxiliarySlotToWhatItHeld(t *testing.T) {
	for name, text := range map[string]string{
		"blocks on auto":       auxiliaryFile,
		"no auxiliary section": lines("terminal:", "  backend: local"),
		"null blocks":          lines("auxiliary:", "  approval:", "  title_generation: null", "  vision: {provider: auto}", "terminal:", "  backend: local"),
	} {
		t.Run(name, func(t *testing.T) {
			original := canonical(t, text)
			path := writeHermes(t, original)
			desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
			applied(t, path, &desired)
			projected := projectedFile(t, path)
			for _, task := range auxiliaryTasks {
				requireRoute(t, projected, task, desired.Auxiliary)
			}
			applied(t, path, nil)
			if got, _ := os.ReadFile(path); !bytes.Equal(got, original) {
				t.Fatalf("withdrawal left\n%s\nwant\n%s", got, original)
			}
			for _, record := range []string{adapter.OwnedSettingsPath(path), path + adapter.StateSuffix} {
				if _, err := os.Stat(record); !os.IsNotExist(err) {
					t.Fatalf("withdrawal left %s: %v", record, err)
				}
			}
		})
	}
}

// Scenario "The user pinned a slot to another model": a slot that names a
// provider other than auto, or its own address and key, is the user's. AIGW
// neither writes nor records it, and reports it as the user's.
func TestAUserSetSlotIsKeptUnrecordedAndReported(t *testing.T) {
	text := lines(
		"auxiliary:",
		"  title_generation:",
		"    provider: custom:ollama",
		"    model: qwen3.8:27b-mlx",
		"    base_url: http://localhost:11434/v1",
		"  compression:",
		"    provider: auto",
		"    base_url: http://localhost:8080/v1",
		"    api_key: local-placeholder",
	)
	original := canonical(t, text)
	path := writeHermes(t, original)
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	plan := applied(t, path, &desired)
	got := plan.Auxiliary()
	if want := slotKeys(false, "title_generation", "compression"); !slices.Equal(got.UserSlots, want) || !slices.Equal(got.Written, slotKeys(false, "approval")) {
		t.Fatalf("the plan's slots = %+v, want approval written and %v the user's", got, want)
	}
	before, err := parse(original)
	if err != nil {
		t.Fatal(err)
	}
	after := projectedFile(t, path)
	for _, task := range []string{"title_generation", "compression"} {
		if got, want := encodedNode(t, slotBlock(after, task)), encodedNode(t, slotBlock(before, task)); got != want {
			t.Errorf("the user's slot %s = %s, want %s", task, got, want)
		}
	}
	if got, want := recordKeys(t, path), slotKeys(true, "approval"); !slices.Equal(got, want) {
		t.Fatalf("the record's entries = %v, want %v", got, want)
	}
}

// editSlot rewrites task's block in the file at path with edit.
func editSlot(t *testing.T, path, task string, edit func(block *yaml.Node)) {
	t.Helper()
	editRoot(t, path, func(root *yaml.Node) { edit(slotBlock(root, task)) })
}

// Scenario "The user changes a slot that AIGW wrote": the slot is the user's
// from then on, with no outside edit, its entry goes, and a later withdrawal
// leaves it. A slot that the user returns to auto is AIGW's again at the next
// projection, and its entry then holds the auto that the user wrote.
func TestASlotThatTheUserChangesAfterAIGWWroteItBecomesTheUsers(t *testing.T) {
	path := writeHermes(t, canonical(t, auxiliaryFile))
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	applied(t, path, &desired)
	picked := "custom:" + auxiliaryEntry
	editSlot(t, path, "approval", func(block *yaml.Node) { setString(block, "provider", picked) })
	editSlot(t, path, "title_generation", func(block *yaml.Node) {
		setString(block, "provider", "auto")
		setString(block, "model", "")
	})
	reset := encodedNode(t, slotBlock(projectedFile(t, path), "title_generation"))
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatalf("a slot that the user changed was refused: %v", err)
	}
	if got := plan.Auxiliary(); !slices.Equal(got.UserSlots, slotKeys(false, "approval")) || !slices.Equal(got.Written, slotKeys(false, "title_generation", "compression")) {
		t.Fatalf("the plan's slots = %+v", got)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	after := projectedFile(t, path)
	if provider := scalar(field(slotBlock(after, "approval"), "provider")); provider != picked {
		t.Fatalf("the user's approval provider became %q", provider)
	}
	requireRoute(t, after, "title_generation", desired.Auxiliary)
	if got, want := recordKeys(t, path), slotKeys(true, "title_generation", "compression"); !slices.Equal(got, want) {
		t.Fatalf("the record's entries = %v, want %v", got, want)
	}
	if plan, err = prepare(path, &desired); err != nil || plan.Action != "unchanged" {
		t.Fatalf("second pass = %s, %v", plan.Action, err)
	}
	applied(t, path, nil)
	withdrawn := projectedFile(t, path)
	if provider := scalar(field(slotBlock(withdrawn, "approval"), "provider")); provider != picked {
		t.Fatalf("withdrawal changed the user's approval provider to %q", provider)
	}
	if got := encodedNode(t, slotBlock(withdrawn, "title_generation")); got != reset {
		t.Fatalf("withdrawal gave title_generation\n%s\nwant the auto the user wrote\n%s", got, reset)
	}
}

// Scenario "A record that the previous release reads keeps its shape": an
// entry that this release does not know stays in the record, through a
// projection and a withdrawal, and its setting is left.
func TestTheRecordKeepsAnEntryThatThisReleaseDoesNotKnow(t *testing.T) {
	path := writeHermes(t, canonical(t, auxiliaryFile))
	unknown := json.RawMessage(`{"original":{"present":false},"written_sha256":"later-release","since":"a later release"}`)
	if err := os.WriteFile(adapter.OwnedSettingsPath(path), adapter.EncodeOwnedSettings(map[string]json.RawMessage{"auxiliary.vision": unknown}), 0o600); err != nil {
		t.Fatal(err)
	}
	vision := encodedNode(t, slotBlock(projectedFile(t, path), "vision"))
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	for _, step := range []*Desired{&desired, nil} {
		applied(t, path, step)
		data, err := os.ReadFile(adapter.OwnedSettingsPath(path))
		if err != nil {
			t.Fatalf("the record with an unknown entry is gone: %v", err)
		}
		var record adapter.OwnedSettings
		if err := json.Unmarshal(data, &record); err != nil {
			t.Fatal(err)
		}
		if !adapter.SameJSON(record.Keys["auxiliary.vision"], unknown) {
			t.Fatalf("the unknown entry became %s", record.Keys["auxiliary.vision"])
		}
		if got := encodedNode(t, slotBlock(projectedFile(t, path), "vision")); got != vision {
			t.Fatalf("the unknown entry's setting became %s", got)
		}
	}
	if got := recordKeys(t, path); !slices.Equal(got, []string{"auxiliary.vision"}) {
		t.Fatalf("the record after withdrawal = %v", got)
	}
}

// A selection without an auxiliary model returns every slot that AIGW wrote
// to its original, and writes none.
func TestASelectionWithoutAnAuxiliaryModelReturnsTheSlots(t *testing.T) {
	original := canonical(t, auxiliaryFile)
	path := writeHermes(t, original)
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	applied(t, path, &desired)
	desired.Auxiliary = Selection{}
	plan := applied(t, path, &desired)
	if got := plan.Auxiliary(); got.Written != nil || got.UserSlots != nil || got.Withheld != nil {
		t.Fatalf("a selection without an auxiliary model reports %+v", got)
	}
	before, err := parse(original)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := encodedNode(t, field(projectedFile(t, path), auxiliarySection)), encodedNode(t, field(before, auxiliarySection)); got != want {
		t.Fatalf("the slots became\n%s\nwant\n%s", got, want)
	}
	if got := recordKeys(t, path); got != nil {
		t.Fatalf("the record kept %v", got)
	}
}

// Desired refuses an auxiliary model that its entry does not list.
func TestValidateRefusesAnUnlistedAuxiliaryModel(t *testing.T) {
	desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
	if err := desired.Validate(); err != nil {
		t.Fatalf("a listed auxiliary model was refused: %v", err)
	}
	desired.Auxiliary.Model = "unlisted-model"
	if err := desired.Validate(); err == nil {
		t.Fatal("an unlisted auxiliary model was accepted")
	}
}
