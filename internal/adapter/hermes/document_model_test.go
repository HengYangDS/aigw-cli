package hermes

// The tests in this file hold the requirements "A Hermes configuration keeps
// what AIGW does not own" and "Hermes compresses on the auxiliary model only
// when its window holds the threshold": the YAML document model that reads
// merge keys and refuses shared values, scalar aliases in the threshold, and
// the selection probe that leaves the parsed root as it was.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"

	"go.yaml.in/yaml/v4"
)

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Scenario "Anchors, aliases and merge keys in the Hermes file": outside the
// values AIGW owns, an anchor, an alias and a merge key keep their values and
// references through projection and withdrawal.
func TestAnchorsAliasesAndMergeKeysOutsideOwnedValuesRoundTrip(t *testing.T) {
	text := lines(
		"defaults: &defaults",
		"  timeout: 30",
		"  retries: 2",
		"tools:",
		"  web:",
		"    <<: *defaults",
		"    timeout: 60",
		"  browser: *defaults",
	)
	kept := func(t *testing.T, data string) {
		t.Helper()
		for _, want := range []string{"defaults: &defaults", "<<: *defaults", "browser: *defaults"} {
			if !strings.Contains(data, want) {
				t.Errorf("configuration lost %q:\n%s", want, data)
			}
		}
		root, err := parse([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		tools := field(root, "tools")
		if got := lookupValue(field(tools, "web"), "retries"); got == nil || got.Value != "2" {
			t.Errorf("the merged key retries = %v, want 2", got)
		}
		if got := lookupValue(field(tools, "browser"), "timeout"); got == nil || got.Value != "30" {
			t.Errorf("the alias browser reads timeout %v, want 30", got)
		}
	}
	path := writeHermes(t, []byte(text))
	desired := testDesired()
	applied(t, path, &desired)
	kept(t, readText(t, path))
	applied(t, path, nil)
	kept(t, readText(t, path))
}

// A merge key or anchor on a value AIGW must write is refused before writing,
// with a reason naming it, and the file keeps its bytes.
func TestAMergeKeyOrAnchorOnAManagedValueIsRefusedByName(t *testing.T) {
	desired := testDesired()
	entry := []string{
		"    base_url: https://provider.test/v1",
		"    transport: codex_responses",
		"    key_cmd: aigw credential hermes projection-test",
		"    models:",
		"      model-test:",
		"        context_length: 256000",
		"    discover_models: false",
	}
	for _, item := range []struct {
		name string
		text string
		want string
	}{
		{
			name: "a merge key supplies model.default",
			text: lines("shared: &shared", "  default: model-test", "model:", "  <<: *shared", "  provider: aigw"),
			want: "model.default",
		},
		{
			name: "a merge key supplies providers",
			text: lines("shared: &shared", "  providers: {}", "<<: *shared"),
			want: "providers",
		},
		{
			name: "a merge key supplies an owned provider",
			text: lines(append([]string{"shared: &shared", "  aigw:"}, append(entry, "providers:", "  <<: *shared")...)...),
			want: "providers.aigw",
		},
		{
			name: "an anchor on an owned provider",
			text: lines(append([]string{"providers:", "  aigw: &entry"}, append(entry, "  copy: *entry")...)...),
			want: "providers.aigw",
		},
		{
			name: "an anchor inside an owned provider's models",
			text: lines(
				"providers:",
				"  aigw:",
				"    base_url: https://provider.test/v1",
				"    transport: codex_responses",
				"    key_cmd: aigw credential hermes projection-test",
				"    models: &models",
				"      model-test:",
				"        context_length: 256000",
				"    discover_models: false",
				"  copy: *models",
			),
			want: "providers.aigw.models",
		},
		{
			name: "an anchor on model",
			text: lines("model: &m", "  provider: previous", "copy: *m"),
			want: "model",
		},
	} {
		t.Run(item.name, func(t *testing.T) {
			path := writeHermes(t, []byte(item.text))
			_, err := prepare(path, &desired)
			if err == nil {
				t.Fatal("a shared managed value was accepted")
			}
			if !strings.Contains(err.Error(), item.want) {
				t.Fatalf("error %q does not name %q", err, item.want)
			}
			if !strings.Contains(err.Error(), "YAML anchor") && !strings.Contains(err.Error(), "YAML merge key") {
				t.Fatalf("error %q does not name the anchor or merge key", err)
			}
			if got := readText(t, path); got != item.text {
				t.Fatalf("the refused preparation changed the file to\n%s", got)
			}
		})
	}
}

// An edit that would leave an alias without its anchor does not read back, so
// encodeDocument refuses it before writing.
func TestAnEditThatOrphansAnAliasIsRefusedBeforeWriting(t *testing.T) {
	root, err := parse([]byte(lines("defaults: &defaults", "  timeout: 30", "tools:", "  browser: *defaults")))
	if err != nil {
		t.Fatal(err)
	}
	setField(root, "defaults", nil)
	if _, err := encodeDocument(root); err == nil || !strings.Contains(err.Error(), "unknown anchor 'defaults'") {
		t.Fatalf("encoding an orphaned alias = %v, want the unknown anchor refused", err)
	}
}

// A withdrawal without an ownership record finds a managed provider entry
// that a merge key supplies and refuses it by name.
func TestAMergeInheritedManagedProviderIsRefusedOnWithdrawal(t *testing.T) {
	text := lines(
		"shared: &shared",
		"  aigw-extra:",
		"    key_cmd: aigw credential hermes old",
		"providers:",
		"  <<: *shared",
	)
	path := writeHermes(t, []byte(text))
	if _, err := prepare(path, nil); err == nil || !strings.Contains(err.Error(), "aigw-extra") {
		t.Fatalf("withdrawal with a merge-inherited managed provider = %v, want it named", err)
	}
}

// A scalar alias resolves for the compression threshold, and a compression
// section inherited through a merge key decides auxiliary.compression as its
// scalar does.
func TestAScalarAliasAndAMergedCompressionSectionDecideTheThreshold(t *testing.T) {
	scalar := lines("compression:", "  threshold: 0.4")
	scalarRoot, err := parse([]byte(scalar))
	if err != nil {
		t.Fatal(err)
	}
	main := domain.DefaultContextWindow
	threshold := compressionThreshold(scalarRoot, main)
	for _, item := range []struct {
		name string
		text string
	}{
		{name: "an alias in the compression section", text: lines("compression:", "  threshold: &ratio 0.4", "copy: *ratio")},
		{name: "a compression section supplied through a merge key", text: lines("defaults: &defaults", "  compression:", "    threshold: &ratio 0.4", "<<: *defaults", "copy: *ratio")},
	} {
		t.Run(item.name, func(t *testing.T) {
			root, err := parse([]byte(item.text))
			if err != nil {
				t.Fatal(err)
			}
			for _, window := range []int{1_000_000, 256_000, 64_000} {
				if got, want := compressionThreshold(root, window), compressionThreshold(scalarRoot, window); got != want {
					t.Errorf("threshold of %d tokens = %d, want %d", window, got, want)
				}
			}
			path := writeHermes(t, []byte(item.text))
			narrow := auxiliaryDesired(main, threshold-1)
			plan := applied(t, path, &narrow)
			want := []adapter.WithheldSlot{{Slot: auxiliarySlotKey(compressionTask), Window: threshold - 1, Threshold: threshold}}
			if !slices.Equal(plan.Auxiliary().Withheld, want) || !slices.Equal(plan.Auxiliary().Written, slotKeys(false, "approval", "title_generation")) {
				t.Fatalf("the plan's slots = %+v, want compression withheld at %+v", plan.Auxiliary(), want)
			}
		})
	}
}

// A slot whose provider or model is anchored, or whose block or section comes
// through a merge key, is the user's: AIGW leaves it unchanged and unrecorded.
func TestAMergedOrAnchoredAuxiliarySlotIsTheUsers(t *testing.T) {
	for name, text := range map[string]string{
		"merge inherited slot": lines(
			"defaults: &defaults",
			"  approval:",
			"    provider: custom:ollama",
			"    model: qwen3.8:27b-mlx",
			"auxiliary:",
			"  <<: *defaults",
		),
		"anchored provider": lines(
			"auxiliary:",
			"  approval:",
			"    provider: &provider auto",
			"    model: qwen3.8:27b-mlx",
			"copy: *provider",
		),
	} {
		t.Run(name, func(t *testing.T) {
			original := canonical(t, text)
			before, err := parse(original)
			if err != nil {
				t.Fatal(err)
			}
			if got := readSlot(before, "approval").route(); string(got) != `{"shared":true}` {
				t.Fatalf("the slot's route = %s, want shared", got)
			}
			path := writeHermes(t, original)
			desired := auxiliaryDesired(domain.DefaultContextWindow, domain.DefaultContextWindow)
			plan := applied(t, path, &desired)
			got := plan.Auxiliary()
			if !slices.Equal(got.UserSlots, slotKeys(false, "approval")) || !slices.Equal(got.Written, slotKeys(false, "title_generation", "compression")) {
				t.Fatalf("the plan's slots = %+v, want approval the user's and the other two written", got)
			}
			after := projectedFile(t, path)
			if got, want := encodedNode(t, slotBlock(after, "approval")), encodedNode(t, slotBlock(before, "approval")); got != want {
				t.Fatalf("the shared slot became\n%s\nwant\n%s", got, want)
			}
			if keys := recordKeys(t, path); !slices.Equal(keys, slotKeys(true, "title_generation", "compression")) {
				t.Fatalf("the record's entries = %v, want the two written slots", keys)
			}
		})
	}
}

// onlySelectionDiffers probes a temporary mapping and leaves the parsed root,
// with its comments and key order, as it was.
func TestOnlySelectionDiffersLeavesTheParsedRootAsItWas(t *testing.T) {
	desired := twoProviders()
	path := projectedSelectionIn(t, desired, func(t *testing.T, path string) {
		editRoot(t, path, func(root *yaml.Node) {
			model := field(root, "model")
			root.Content[indexOfKey(root, "model")].LineComment = "# the selected model"
			model.HeadComment = "# kept"
		})
	}, "other", "other-model")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	root, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	stateData, err := os.ReadFile(path + adapter.StateSuffix)
	if err != nil {
		t.Fatal(err)
	}
	state, err := readOwnershipRecord(path, stateData)
	if err != nil {
		t.Fatal(err)
	}
	before, err := encode(root)
	if err != nil {
		t.Fatal(err)
	}
	if !onlySelectionDiffers(root, state) {
		t.Fatal("a selection that only moved was not admitted")
	}
	after, err := encode(root)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("probing the selection changed the root:\n%s\nwant\n%s", after, before)
	}
}

func indexOfKey(node *yaml.Node, key string) int {
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return index
		}
	}
	return -1
}

// A withdrawal transition refuses a file whose written provider entries list
// their models in another order.
func TestWithdrawalRefusesReorderedWrittenModels(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, ".hermes", "config.yaml")
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["team"] = domain.Provider{Label: "Team", Endpoints: domain.Endpoints{Responses: "https://responses.test/v1"}}
	cfg.Models[domain.NewModelRef("team", "a-model")] = qualifiedModel("A", "team", "a-model", domain.ProtocolResponses)
	cfg.Models[domain.NewModelRef("team", "b-model")] = qualifiedModel("B", "team", "b-model", domain.ProtocolResponses)
	cfg.Clients[ID] = domain.ClientBinding{Model: domain.NewModelRef("team", "a-model"), Enabled: true, Protocol: domain.ProtocolResponses, Targets: []string{target}}
	store := secret.NewMemoryStore()
	if err := store.Set("team", "fixture-token"); err != nil {
		t.Fatal(err)
	}
	deps := adapter.Dependencies{Secrets: store, AIGWExecutable: filepath.Join(home, "aigw")}
	plans, _, err := hermesPlans(deps, domain.NewConfig(testAdmission()), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plans[0].Apply(); err != nil {
		t.Fatal(err)
	}
	editRoot(t, target, func(root *yaml.Node) {
		models := field(field(field(root, "providers"), "aigw-team-responses"), "models")
		if len(models.Content) < 4 {
			t.Fatalf("the provider lists %d model entries, want two", len(models.Content)/2)
		}
		reversed := make([]*yaml.Node, 0, len(models.Content))
		for index := len(models.Content) - 2; index >= 0; index -= 2 {
			reversed = append(reversed, models.Content[index], models.Content[index+1])
		}
		models.Content = reversed
	})
	withdrawn := cfg.Clone()
	withdrawn.Clients[ID] = domain.ClientBinding{}
	if _, _, err := hermesPlans(deps, cfg, withdrawn); !errors.Is(err, errExternalEdit) {
		t.Fatalf("withdrawal over reordered written models = %v, want an outside edit", err)
	}
}

// A provider key that an alias stands for is read as the scalar it names: a
// first install refuses the user's merged entry instead of shadowing it.
func TestAnAliasedProviderKeyIsReadAsItsScalar(t *testing.T) {
	text := lines(
		"id: &p aigw",
		"defaults: &d",
		"  *p:",
		"    name: mine",
		"providers:",
		"  <<: *d",
	)
	path := writeHermes(t, []byte(text))
	desired := testDesired()
	if _, err := prepare(path, &desired); err == nil || !strings.Contains(err.Error(), "providers.aigw") || !strings.Contains(err.Error(), "YAML merge key") {
		t.Fatalf("first install over an aliased provider key = %v, want it named as merged", err)
	}
	if got := readText(t, path); got != text {
		t.Fatalf("the refused preparation changed the file to\n%s", got)
	}
	for _, item := range []struct {
		name string
		text string
		want string
	}{
		{name: "an aliased provider key", text: lines("id: &p aigw-old", "providers:", "  *p:", "    key_cmd: aigw credential hermes old"), want: "aigw-old"},
		{name: "an aliased key command", text: lines("cmd: &cmd aigw credential hermes projection-test", "providers:", "  custom:", "    key_cmd: *cmd"), want: "custom"},
	} {
		t.Run(item.name, func(t *testing.T) {
			path := writeHermes(t, []byte(item.text))
			if _, err := prepare(path, nil); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("withdrawal without a record = %v, want %q named", err, item.want)
			}
		})
	}
}

// An inline merge key inside an owned provider's models is refused before
// withdrawal deletes the edited entry.
func TestAnInlineMergeInOwnedModelsIsRefusedOnWithdrawal(t *testing.T) {
	desired := testDesired()
	path := writeHermes(t, nil)
	applied(t, path, &desired)
	text := lines(
		"model:",
		"  provider: aigw",
		"  default: model-test",
		"  base_url: https://provider.test/v1",
		"  api_mode: codex_responses",
		"providers:",
		"  aigw:",
		"    base_url: https://provider.test/v1",
		"    transport: codex_responses",
		"    key_cmd: aigw credential hermes projection-test",
		"    models:",
		"      <<:",
		"        model-test:",
		"          context_length: 256000",
		"    discover_models: false",
	)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(path, nil); err == nil || !strings.Contains(err.Error(), "providers.aigw.models") || !strings.Contains(err.Error(), "YAML merge key") {
		t.Fatalf("withdrawal over inline merged models = %v, want it named", err)
	}
	if got := readText(t, path); got != text {
		t.Fatal("the refused withdrawal changed the file")
	}
}

// A merge source that repeats an owned provider ID stays effective after the
// entry is removed, so the withdrawal refuses it by name.
func TestAHiddenMergedProviderIsRefusedOnWithdrawal(t *testing.T) {
	desired := testDesired()
	path := writeHermes(t, nil)
	applied(t, path, &desired)
	text := lines(
		"model:",
		"  provider: aigw",
		"  default: model-test",
		"  base_url: https://provider.test/v1",
		"  api_mode: codex_responses",
		"providers:",
		"  <<:",
		"    aigw:",
		"      name: fallback",
		"  aigw:",
		"    base_url: https://provider.test/v1",
		"    transport: codex_responses",
		"    key_cmd: aigw credential hermes projection-test",
		"    models:",
		"      model-test:",
		"        context_length: 256000",
		"    discover_models: false",
	)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(path, nil); err == nil || !strings.Contains(err.Error(), "providers.aigw") || !strings.Contains(err.Error(), "YAML merge key") {
		t.Fatalf("withdrawal over a hidden merged provider = %v, want it named", err)
	}
	if got := readText(t, path); got != text {
		t.Fatal("the refused withdrawal changed the file")
	}
}
