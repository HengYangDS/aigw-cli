package claudedesktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/store"
)

func TestClaudeDesktopToolSearchRequiresEveryExposedModel(t *testing.T) {
	fixture := newClaudeDesktopFixture(t)
	declareToolSearch(fixture.cfg, domain.NewModelRef("gateway", "claude-fable-5-1"), domain.NewModelRef("gateway", "claude-opus-5"))
	fixture.apply(t)
	if _, enabled := readClaudeDesktopProfile(t, fixture.paths.Profile)["toolSearchEnabled"]; enabled {
		t.Fatal("tool search was enabled while the exposed manual Route lacks it")
	}

	qualified := fixture.cfg.Clone()
	declareToolSearch(qualified, domain.NewModelRef("gateway", "manual-model"))
	if !fixture.clientAdapter.ProjectionChanged(fixture.cfg, qualified) {
		t.Fatal("qualifying the last exposed Route did not change the projection")
	}
	if _, err := fixture.clientAdapter.Apply(t.Context(), fixture.deps, fixture.cfg, qualified); err != nil {
		t.Fatal(err)
	}
	if readClaudeDesktopProfile(t, fixture.paths.Profile)["toolSearchEnabled"] != true {
		t.Fatal("tool search stayed disabled although every exposed Route declares it")
	}
	runtime, err := qualified.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	if status := fixture.clientAdapter.Inspect(t.Context(), fixture.deps, qualified, runtime); !status.Ready {
		t.Fatalf("inspection = %#v", status)
	}
	if !fixture.clientAdapter.ProjectionChanged(qualified, fixture.cfg) {
		t.Fatal("withdrawing a Route's qualification did not change the projection")
	}
}

func TestShippedTeamManifestWithholdsDesktopToolSearchUntilUCloudClaude56Qualifies(t *testing.T) {
	team, err := os.ReadFile(filepath.Join("..", "..", "..", "manifests", "team.toml"))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := store.ParseTeamFile(team, builtInAdmission())
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := domain.MergeTeamFile(domain.NewConfig(builtInAdmission()), manifest, true)
	if err != nil {
		t.Fatal(err)
	}
	// UCloud's Opus 5.6 and Sonnet 5.6 are held without tool_search until a native Claude Desktop
	// session qualifies them, and Desktop enables host tool search only when every exposed model
	// declares it.
	for routeID, want := range map[domain.ModelRef]bool{
		domain.NewModelRef("ucloud", "claude-fable-5-2"):  false,
		domain.NewModelRef("ucloud", "claude-haiku-5-5"):  false,
		domain.NewModelRef("ucloud", "claude-opus-5-6"):   false,
		domain.NewModelRef("ucloud", "claude-sonnet-5-6"): false,
		domain.NewModelRef("aihubmix", "claude-opus-5-6"): false,
		domain.NewModelRef("dmxapi", "claude-opus-5-6"):   false,
	} {
		cfg.SetSelectedModel(ID, routeID, "")
		runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
		if err != nil {
			t.Fatal(err)
		}
		if got := claudeDesktopToolSearch(cfg, runtime); got != want {
			t.Errorf("Desktop tool search with %s selected = %v, want %v", routeID, got, want)
		}
	}
}

// declareToolSearch qualifies tool search on the Anthropic interface of each Route.
func declareToolSearch(cfg domain.Config, routeIDs ...domain.ModelRef) {
	for _, routeID := range routeIDs {
		route := cfg.Models[routeID]
		route.Protocols = map[domain.EndpointProtocol][]domain.Capability{
			domain.ProtocolAnthropic: {domain.CapabilityTools, domain.Capability("tool_search")},
		}
		cfg.Models[routeID] = route
	}
}

func readClaudeDesktopProfile(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var profile map[string]any
	if err := json.Unmarshal(data, &profile); err != nil {
		t.Fatal(err)
	}
	return profile
}
