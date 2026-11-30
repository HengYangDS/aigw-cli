package hermes

// The tests in this file follow an auxiliary family from the configuration
// through the adapter: the plan names the record of owned settings among its
// effects, and inspection reports the slots, a slot that AIGW would write and
// the file lacks as drift that `aigw sync` repairs, and a slot that the user
// changed as the user's, with no outside edit.

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"

	"go.yaml.in/yaml/v4"
)

// auxiliaryConfig is a configuration in which an enabled Hermes at target
// selects main-model of a provider whose family main declares the auxiliary
// family fast, which fast-model serves on the same protocol.
func auxiliaryConfig(t *testing.T, target string) domain.Config {
	t.Helper()
	cfg := domain.NewConfig(testAdmission())
	if err := cfg.AppendProvider("gateway", domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}); err != nil {
		t.Fatal(err)
	}
	for _, model := range []domain.Model{{ID: "main-model", Family: "main"}, {ID: "fast-model", Family: "fast"}} {
		model.Provider = "gateway"
		model.Protocols = map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}
		if err := cfg.AppendModel(model); err != nil {
			t.Fatal(err)
		}
	}
	for _, family := range []struct {
		id string
		domain.Family
	}{{"main", domain.Family{Label: "Main", Auxiliary: "fast"}}, {"fast", domain.Family{Label: "Fast"}}} {
		if err := cfg.AppendFamily(family.id, family.Family); err != nil {
			t.Fatal(err)
		}
	}
	cfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "main-model"), domain.ProtocolAnthropic)
	cfg.SetClientActivation(ID, true, "/opt/hermes", []string{target})
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// inspectHermes inspects Hermes under cfg.
func inspectHermes(t *testing.T, deps adapter.Dependencies, cfg domain.Config) adapter.Status {
	t.Helper()
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	return (hermesAdapter{}).Inspect(t.Context(), deps, cfg, selected)
}

func TestHermesProjectsAndReportsTheAuxiliaryModelOfTheSelection(t *testing.T) {
	target := filepath.Join(t.TempDir(), "config.yaml")
	cfg, deps := auxiliaryConfig(t, target), windowDependencies(t)
	empty := domain.NewConfig(testAdmission())
	plans, err := (hermesAdapter{}).Plan(deps, empty, cfg)
	if err != nil || len(plans) != 1 {
		t.Fatalf("Hermes plans = %+v, %v", plans, err)
	}
	if !slices.Contains(plans[0].Effects, adapter.OwnedSettingsPath(target)) {
		t.Fatalf("the plan's effects %v leave out the record of owned settings", plans[0].Effects)
	}
	projectHermes(t, deps, empty, cfg)
	entry := hermesProviderID("gateway", domain.ProtocolAnthropic)
	root := projectedFile(t, target)
	for _, task := range auxiliaryTasks {
		requireRoute(t, root, task, Selection{Provider: entry, Model: "fast-model"})
	}
	if listed := modelIDs(field(field(field(root, "providers"), entry), "models")); !slices.Contains(listed, "fast-model") {
		t.Fatalf("the entry that the slots name lists %v", listed)
	}
	status := inspectHermes(t, deps, cfg)
	if !status.Ready || !slices.Equal(status.Auxiliary.Written, slotKeys(false, auxiliaryTasks...)) {
		t.Fatalf("Hermes status = %+v", status)
	}

	// A slot that AIGW writes and the file lacks trails the selection: Hermes
	// stays ready, the slot is pending, and sync writes it.
	editRoot(t, target, func(root *yaml.Node) { setField(field(root, auxiliarySection), "approval", nil) })
	if status := inspectHermes(t, deps, cfg); !status.Ready || !slices.Equal(status.Auxiliary.Pending, slotKeys(false, "approval")) || !slices.Contains(status.Auxiliary.Written, auxiliarySlotKey("approval")) {
		t.Fatalf("a missing slot gives status %+v", status)
	}
	projectHermes(t, deps, cfg, cfg)
	requireRoute(t, projectedFile(t, target), "approval", Selection{Provider: entry, Model: "fast-model"})

	// A selection that no longer has an auxiliary model leaves AIGW's slots
	// pending until sync returns them; Hermes stays ready meanwhile.
	plain := cfg.Clone()
	main := plain.Families["main"]
	main.Auxiliary = ""
	plain.Families["main"] = main
	if status := inspectHermes(t, deps, plain); !status.Ready || !slices.Equal(status.Auxiliary.Pending, slotKeys(false, auxiliaryTasks...)) {
		t.Fatalf("slots that trail a selection without an auxiliary model give status %+v", status)
	}

	// A slot that the user changed is the user's: no drift, no outside edit.
	editRoot(t, target, func(root *yaml.Node) { setString(slotBlock(root, "approval"), "model", "own-model") })
	status = inspectHermes(t, deps, cfg)
	if !status.Ready || !slices.Equal(status.Auxiliary.UserSlots, slotKeys(false, "approval")) || strings.Contains(status.Issue, "outside") {
		t.Fatalf("a slot that the user changed gives status %+v", status)
	}
	if action := plannedAction(t, deps, cfg, cfg); action != "write" {
		t.Fatalf("a sync over the user's slot plans %s, want a write of the record alone", action)
	}
	projectHermes(t, deps, cfg, cfg)
	if model := scalar(field(slotBlock(projectedFile(t, target), "approval"), "model")); model != "own-model" {
		t.Fatalf("sync replaced the user's model with %q", model)
	}
	if action := plannedAction(t, deps, cfg, cfg); action != "unchanged" {
		t.Fatalf("a second sync plans %s", action)
	}
}
