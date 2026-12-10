package domain

import (
	"slices"
	"testing"
)

// auxiliaryConfig is a provider whose Opus family names Haiku as its auxiliary
// family: Haiku is served first under its own ID and then as a channel on
// Anthropic, and Sonnet declares no auxiliary family.
func auxiliaryConfig(t *testing.T, haikuProtocol EndpointProtocol) Config {
	t.Helper()
	return auxiliaryConfigWithHaiku(t, haikuProtocol, "claude-haiku-5-5", "claude-haiku-5-5-cc")
}

// auxiliaryConfigWithHaiku is auxiliaryConfig whose Haiku family is declared in
// the given order, so a test can put a channel of the family before its own
// model.
func auxiliaryConfigWithHaiku(t *testing.T, haikuProtocol EndpointProtocol, haikuIDs ...string) Config {
	t.Helper()
	cfg := NewConfig(testAdmission())
	if err := cfg.AppendProvider("dmxapi", Provider{Label: "DMXAPI", Endpoints: Endpoints{Anthropic: "https://dmxapi.test", Responses: "https://dmxapi.test/v1"}}); err != nil {
		t.Fatal(err)
	}
	models := []Model{
		{Provider: "dmxapi", ID: "claude-opus-5-5-cc", Family: "claude-opus-5-5"},
		{Provider: "dmxapi", ID: "claude-sonnet-5-5", Family: "claude-sonnet-5-5"},
	}
	for _, id := range haikuIDs {
		models = append(models, Model{Provider: "dmxapi", ID: id, Family: "claude-haiku-5-5", Protocols: map[EndpointProtocol][]Capability{haikuProtocol: {}}})
	}
	for _, model := range models {
		if model.Protocols == nil {
			model.Protocols = map[EndpointProtocol][]Capability{ProtocolAnthropic: {}}
		}
		if err := cfg.AppendModel(model); err != nil {
			t.Fatal(err)
		}
	}
	for id, family := range map[string]Family{
		"claude-opus-5-5":   {Label: "Claude Opus 5.5", Auxiliary: "claude-haiku-5-5"},
		"claude-sonnet-5-5": {Label: "Claude Sonnet 5.5"},
		"claude-haiku-5-5":  {Label: "Claude Haiku 5.5"},
	} {
		if err := cfg.AppendFamily(id, family); err != nil {
			t.Fatal(err)
		}
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func auxiliaryOf(t *testing.T, cfg Config, selected string) AuxiliaryModel {
	t.Helper()
	cfg.SetSelectedModel(ClientClaude, NewModelRef("dmxapi", selected), ProtocolAnthropic)
	runtime, err := cfg.ResolveRuntime(ClientClaude, ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	return runtime.Auxiliary
}

// The auxiliary model is the auxiliary family's first model on the selected
// provider and protocol, in configuration order, with its ID and window.
func TestTheAuxiliaryModelIsTheFirstListedModelOfItsFamily(t *testing.T) {
	got := auxiliaryOf(t, auxiliaryConfig(t, ProtocolAnthropic), "claude-opus-5-5-cc")
	want := AuxiliaryModel{Family: "claude-haiku-5-5", Model: NewModelRef("dmxapi", "claude-haiku-5-5"), ID: "claude-haiku-5-5", Window: DefaultContextWindow}
	if got != want || !got.Present() {
		t.Fatalf("auxiliary model = %+v, want %+v", got, want)
	}
}

// A provider that does not serve the auxiliary family on the selected
// protocol gives no auxiliary model, and the declared family stays known
// for the report.
func TestNoAuxiliaryModelWhereTheProviderDoesNotServeTheFamily(t *testing.T) {
	got := auxiliaryOf(t, auxiliaryConfig(t, ProtocolResponses), "claude-opus-5-5-cc")
	if got.Present() || got.Family != "claude-haiku-5-5" || got.ID != "" {
		t.Fatalf("auxiliary model = %+v, want none of family claude-haiku-5-5", got)
	}
}

// A selected family that declares no auxiliary family has no auxiliary model.
func TestNoAuxiliaryModelWithoutADeclaredFamily(t *testing.T) {
	if got := auxiliaryOf(t, auxiliaryConfig(t, ProtocolAnthropic), "claude-sonnet-5-5"); got != (AuxiliaryModel{}) {
		t.Fatalf("auxiliary model = %+v, want none", got)
	}
}

// A team file that no longer files the auxiliary family, and whose models do
// not use it, still leaves it while a remaining family names it, so the merge
// is not refused for a family that it removed itself.
func TestMergeTeamFileKeepsAFamilyThatARemainingFamilyNames(t *testing.T) {
	cfg := localTeamConfig(t)
	cfg.Families["sonnet"] = Family{Label: "Sonnet", Auxiliary: "small"}
	cfg.Families["small"] = Family{Label: "Small"}
	cfg.SetSelectedModel(ClientHermes, NewModelRef("team", "sonnet"), ProtocolAnthropic)
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	merged, report := mergeTeam(t, cfg, teamFile(t), false)
	if _, kept := merged.Families["small"]; !kept || slices.Contains(report.PrunedFamilies, "small") {
		t.Fatalf("the merge pruned small, which sonnet names; pruned %v", report.PrunedFamilies)
	}
	if !slices.Equal(report.PrunedFamilies, []string{"unused"}) {
		t.Fatalf("pruned families %v, want only unused", report.PrunedFamilies)
	}
}

// A client that AIGW gives no auxiliary model carries none, so a change of the
// auxiliary family is no change of its route.
func TestOnlyAClientThatTakesAnAuxiliaryModelCarriesOne(t *testing.T) {
	cfg := auxiliaryConfig(t, ProtocolAnthropic)
	cfg.SetSelectedModel(ClientClaudeDesktop, NewModelRef("dmxapi", "claude-opus-5-5-cc"), ProtocolAnthropic)
	runtime, err := cfg.ResolveRuntime(ClientClaudeDesktop, ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	if runtime.Auxiliary != (AuxiliaryModel{}) {
		t.Fatalf("Claude Desktop's runtime carries the auxiliary model %+v", runtime.Auxiliary)
	}
}

// A provider that lists a channel of the auxiliary family before the family's
// own model still gives the family's own model: the family's ID decides, not
// the order a person reads.
func TestTheAuxiliaryModelOfTheFamilyWinsOverItsFirstChannel(t *testing.T) {
	got := auxiliaryOf(t, auxiliaryConfigWithHaiku(t, ProtocolAnthropic, "claude-haiku-5-5-cc", "claude-haiku-5-5"), "claude-opus-5-5-cc")
	want := AuxiliaryModel{Family: "claude-haiku-5-5", Model: NewModelRef("dmxapi", "claude-haiku-5-5"), ID: "claude-haiku-5-5", Window: DefaultContextWindow}
	if got != want {
		t.Fatalf("auxiliary model = %+v, want %+v", got, want)
	}
}

// Where the provider lists only channels of the auxiliary family, the first in
// configuration order is its auxiliary model.
func TestTheAuxiliaryModelFallsBackToTheFirstChannel(t *testing.T) {
	got := auxiliaryOf(t, auxiliaryConfigWithHaiku(t, ProtocolAnthropic, "claude-haiku-5-5-cc", "claude-haiku-5-5-ssvip"), "claude-opus-5-5-cc")
	want := AuxiliaryModel{Family: "claude-haiku-5-5", Model: NewModelRef("dmxapi", "claude-haiku-5-5-cc"), ID: "claude-haiku-5-5-cc", Window: DefaultContextWindow}
	if got != want {
		t.Fatalf("auxiliary model = %+v, want %+v", got, want)
	}
}
