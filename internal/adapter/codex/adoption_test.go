package codex

import (
	"aigw-cli/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestObserveSelectionReportsOnlyAModelOnlyChange(t *testing.T) {
	for _, test := range []struct {
		name, from, to string
		model          string
		state          selectionState
	}{
		{name: "unchanged"},
		{name: "comment removed", from: `model = "gpt-test" # managed by AIGW`, to: `model = "gpt-test"`},
		{name: "model", from: `model = "gpt-test" # managed by AIGW`, to: `model = "gpt-other"`, model: "gpt-other", state: selectionChosen},
		{name: "native rewrite", from: `model_provider = "aigw" # managed by AIGW` + "\n" + `model = "gpt-test" # managed by AIGW`, to: `model_provider = "aigw"` + "\n" + `model = "gpt-other"`, model: "gpt-other", state: selectionChosen},
		{name: "provider", from: `model_provider = "aigw" # managed by AIGW` + "\n" + `model = "gpt-test" # managed by AIGW`, to: `model_provider = "openai"` + "\n" + `model = "gpt-other"`, state: selectionDrifted},
		{name: "provider table", from: `base_url = "https://example.test/v1"`, to: `base_url = "https://other.test/v1"`, state: selectionDrifted},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte("model_provider = \"native\"\nmodel = \"gpt-original\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, ownershipTestRuntime(), ownershipTestRuntime(), false); err != nil {
				t.Fatal(err)
			}
			projected, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			current := string(projected)
			if test.from != "" {
				if !strings.Contains(current, test.from) {
					t.Fatalf("projection lacks %q:\n%s", test.from, current)
				}
				current = strings.Replace(current, test.from, test.to, 1)
				if test.name == "provider table" {
					current = strings.Replace(current, `model = "gpt-test" # managed by AIGW`, `model = "gpt-other"`, 1)
				}
				if err := os.WriteFile(path, []byte(current), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			observed, err := observeSelection(path)
			if err != nil || observed.model != test.model || observed.state != test.state || observed.recorded != "gpt-test" {
				t.Fatalf("observeSelection() = %+v, %v; want model %q, state %d beside the recorded gpt-test", observed, err, test.model, test.state)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != current {
				t.Fatalf("observation changed the Codex configuration: %v", err)
			}
		})
	}
}

func TestObserveSelectionNeedsTheRecordedProjection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("model = \"gpt-native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if observed, err := observeSelection(path); err != nil || observed != (observation{}) {
		t.Fatalf("unprojected target = %+v, %v", observed, err)
	}
	legacy := filepath.Join(t.TempDir(), "config.toml")
	writeLegacyCodexProjection(t, legacy, atomicTestRuntime().UpstreamModel)
	projected, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatal(err)
	}
	drifted := strings.Replace(string(projected), `model = "gpt-5.6-terra" # managed by AIGW`, `model = "gpt-other"`, 1)
	if err := os.WriteFile(legacy, []byte(drifted), 0o600); err != nil {
		t.Fatal(err)
	}
	if observed, err := observeSelection(legacy); err != nil || observed != (observation{}) {
		t.Fatalf("a sidecar without a projected model was attributed: %+v, %v", observed, err)
	}
}

func TestReconcileConfigsTransitionAcceptsTheModelBeingProjected(t *testing.T) {
	for _, test := range []struct {
		name, native string
		accepted     bool
	}{
		{name: "chosen", native: "gpt-next", accepted: true},
		{name: "foreign", native: "gpt-foreign"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			previous := ownershipTestRuntime()
			if err := os.WriteFile(path, []byte("model = \"gpt-original\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, previous, previous, false); err != nil {
				t.Fatal(err)
			}
			projected, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			drifted := strings.Replace(string(projected), `model = "gpt-test" # managed by AIGW`, `model = "`+test.native+`"`, 1)
			if err := os.WriteFile(path, []byte(drifted), 0o600); err != nil {
				t.Fatal(err)
			}
			next := previous
			next.Model, next.ModelLabel, next.UpstreamModel = domain.NewModelRef(next.ProviderID, "gpt-next"), "Next", "gpt-next"
			target := HomeTarget(path)
			_, err = ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, previous, next, false)
			after, readErr := os.ReadFile(path)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if !test.accepted {
				if err == nil || !strings.Contains(err.Error(), "model selection changed") || string(after) != drifted {
					t.Fatalf("a foreign model was overwritten: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("the model being projected was refused: %v", err)
			}
			if !strings.Contains(string(after), `model = "gpt-next" # managed by AIGW`) || !strings.Contains(string(after), `name = "AIGW: Next"`) {
				t.Fatalf("transition did not project the chosen Route:\n%s", after)
			}
		})
	}
}

// Each file is compared against the model its own record names: two files may
// record different models, and the one that chose the selected model still
// shows the selection.
func TestShowsSelectionUsesTheTargetsOwnRecordedModel(t *testing.T) {
	cfg, targets := codexAdoptionFixture(t, 2)
	credential := filepath.Join(t.TempDir(), "aigw")
	sol, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	sol.CredentialCommand = credential
	terraCfg := cfg.Clone()
	terraCfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "gpt-terra"), "")
	terra, err := terraCfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	terra.CredentialCommand = credential
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(targets[0])}, sol, sol, false); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(targets[1])}, terra, terra, false); err != nil {
		t.Fatal(err)
	}
	chooseCodexModel(t, targets[0], "gpt-terra")
	// The other file, which recorded terra, comes first: its record must not
	// stand in for the record of the file that chose the model.
	binding := cfg.Clients[ID]
	binding.Targets = []string{targets[1], targets[0]}
	cfg.Clients[ID] = binding
	if err := showsSelection(cfg, terra, targets[0]); err != nil {
		t.Fatalf("the file that chose the model was not shown against its own record: %v", err)
	}
}

// A record that cannot be read is reported, not treated as a file without a
// record.
func TestObserveSelectionReportsAnUnreadableRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("model = \"gpt-native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, ownershipTestRuntime(), ownershipTestRuntime(), false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(codexRecordPath(path), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := observeSelection(path); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Fatalf("unreadable record = %v", err)
	}
}

// A file that still holds its record awaits its record while another file
// chose the model the configuration follows, even when it comes first.
func TestAwaitsRecordFollowsAnotherTargetsChoice(t *testing.T) {
	cfg, targets := codexAdoptionFixture(t, 2)
	credential := filepath.Join(t.TempDir(), "aigw")
	sol, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	sol.CredentialCommand = credential
	terraCfg := cfg.Clone()
	terraCfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "gpt-terra"), "")
	terra, err := terraCfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	terra.CredentialCommand = credential
	for _, target := range targets {
		if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(target)}, sol, sol, false); err != nil {
			t.Fatal(err)
		}
	}
	chooseCodexModel(t, targets[1], "gpt-terra")
	if err := showsSelection(cfg, terra, targets[1]); err != nil {
		t.Fatalf("the file that chose the model was not shown against its own record: %v", err)
	}
	if !awaitsRecord(cfg, terra, targets[0]) {
		t.Fatal("the unchanged file did not await its record while another chose the model")
	}
	if awaitsRecord(cfg, terra, targets[1]) {
		t.Fatal("the file that chose the model was reported as awaiting its record")
	}
}
