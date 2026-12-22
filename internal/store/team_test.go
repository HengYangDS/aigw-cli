package store

import (
	"aigw-cli/internal/domain"
	"bytes"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func loadTeamManifest(t *testing.T) ([]byte, domain.Config) {
	t.Helper()
	manifestDirectory := filepath.Join("..", "..", "manifests")
	files, err := filepath.Glob(filepath.Join(manifestDirectory, "*.toml"))
	if err != nil {
		t.Fatal(err)
	}
	// The directory holds the product team file and the two inputs the build
	// derives it from; any other TOML there is an unowned parallel manifest.
	var names []string
	for _, file := range files {
		names = append(names, filepath.Base(file))
	}
	slices.Sort(names)
	if want := []string{"curation.toml", "team-observation.toml", "team.toml"}; !slices.Equal(names, want) {
		t.Fatalf("product manifests = %v, want %v", names, want)
	}

	data, err := os.ReadFile(filepath.Join(manifestDirectory, "team.toml"))
	if err != nil {
		t.Fatal(err)
	}
	parsedManifest, err := ParseTeamFile(data, testAdmission())
	if err != nil {
		t.Fatal(err)
	}
	return data, parsedManifest
}

// teamRoutesWhere returns the sorted `provider/model` routes of the team file
// whose model keep accepts.
func teamRoutesWhere(manifest domain.Config, keep func(domain.ModelRef, domain.Model) bool) []string {
	var routes []string
	for ref, route := range manifest.Models {
		if keep(ref, route) {
			routes = append(routes, ref.Provider()+"/"+ref.ID())
		}
	}
	slices.Sort(routes)
	return routes
}

// teamModel returns the team file's model that name, `provider/model`, names.
func teamModel(t *testing.T, file domain.Config, name string) (domain.Model, bool) {
	t.Helper()
	ref, err := domain.ParseModelRef(name)
	if err != nil {
		t.Fatal(err)
	}
	model, ok := file.Models[ref]
	return model, ok
}

// The shipped file is version 9, every provider it names holds a model, and
// the parsed providers keep the file's order; which providers and how many
// models it holds is the file's to say, not this test's.
func TestTeamFileIsReviewedVersionNine(t *testing.T) {
	data, parsedManifest := loadTeamManifest(t)
	if parsedManifest.Version != 9 || len(parsedManifest.Providers) == 0 || len(parsedManifest.Families) == 0 {
		t.Fatalf("team file = version %d, %d providers, %d families", parsedManifest.Version, len(parsedManifest.Providers), len(parsedManifest.Families))
	}
	var declared []string
	for _, match := range regexp.MustCompile(`(?m)^\[\[providers\]\]\nid = '([^']+)'$`).FindAllSubmatch(data, -1) {
		declared = append(declared, string(match[1]))
	}
	if got := parsedManifest.ProviderIDs(); !slices.Equal(got, declared) {
		t.Fatalf("team providers in file order = %v, the file declares %v", got, declared)
	}
	for _, provider := range declared {
		if len(parsedManifest.ProviderModelRefs(provider)) == 0 {
			t.Errorf("provider %s holds no model", provider)
		}
	}
	recommendations := map[string]struct {
		model          string
		storedProtocol domain.EndpointProtocol
	}{
		ClientClaude:        {model: "claude-opus-5-6"},
		ClientClaudeDesktop: {model: "claude-opus-5-6"},
		ClientCodex:         {model: "gpt-6.3-astra"},
		ClientHermes:        {model: "gpt-6.3-astra", storedProtocol: domain.ProtocolResponses},
	}
	if len(parsedManifest.Recommendations) != len(recommendations) {
		t.Fatalf("team manifest recommended routes = %#v", parsedManifest.Recommendations)
	}
	for client, want := range recommendations {
		recommendation := parsedManifest.Recommendations[client].Primary
		route := parsedManifest.Models[recommendation.Model]
		if route.Family != want.model || recommendation.Protocol != want.storedProtocol {
			t.Fatalf("recommended %s Route = %#v with stored protocol %q, want Model %q with stored protocol %q", client, route, recommendation.Protocol, want.model, want.storedProtocol)
		}
	}
}

func TestTeamManifestSelectsOnlyDeclaredRecommendationsForConnectedProvider(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	protocols := map[string]domain.EndpointProtocol{
		ClientClaude: domain.ProtocolAnthropic, ClientClaudeDesktop: domain.ProtocolAnthropic,
		ClientCodex: domain.ProtocolResponses, ClientHermes: domain.ProtocolResponses,
	}
	for accountID := range manifest.Providers {
		cfg, _, err := domain.MergeTeamFile(domain.NewConfig(testAdmission()), manifest, true)
		if err != nil {
			t.Fatal(err)
		}
		selected, err := cfg.SelectModelsForConnectedProviders([]string{accountID})
		if err != nil {
			t.Fatal(err)
		}
		for client, recommendation := range manifest.Recommendations {
			var wantRoute domain.ModelRef
			for _, option := range recommendation.Selections() {
				if manifest.Models[option.Model].Provider == accountID {
					wantRoute = option.Model
					break
				}
			}
			routeID := selected.SelectedModel(client)
			if routeID != wantRoute {
				t.Errorf("%s with Account %q selected %q, want declared recommendation %q", client, accountID, routeID, wantRoute)
				continue
			}
			if wantRoute.IsZero() {
				continue
			}
			runtime, err := selected.ResolveRuntime(client, domain.ModelRef{})
			if err != nil {
				t.Fatalf("resolve %s Route %q: %v", client, routeID, err)
			}
			if runtime.ProviderID != accountID ||
				selected.Models[routeID].Family != manifest.Models[wantRoute].Family ||
				runtime.Protocol != protocols[client] {
				t.Errorf("%s Route %q resolves to Account %q Model %q protocol %q",
					client, routeID, runtime.ProviderID, selected.Models[routeID].Family, runtime.Protocol)
			}
		}
	}
}

func TestTeamRecommendationsPermitSparseProvidersAndPreserveExplicitBindings(t *testing.T) {
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["aihubmix"] = domain.Provider{Label: "AIHubMix", Endpoints: domain.Endpoints{Anthropic: "https://hub.test"}}
	cfg.Providers["ucloud"] = domain.Provider{Label: "UCloud", Endpoints: domain.Endpoints{Responses: "https://cloud.test/v1"}}
	cfg.Families["fable"] = domain.Family{Label: "Fable"}
	cfg.Families["sol"] = domain.Family{Label: "Sol"}
	cfg.Models[domain.NewModelRef("aihubmix", "fable")] = domain.Model{Provider: "aihubmix", Family: "fable", ID: "fable", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {domain.CapabilityText}}}
	cfg.Models[domain.NewModelRef("ucloud", "sol")] = domain.Model{Provider: "ucloud", Family: "sol", ID: "sol", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {domain.CapabilityText}}}
	cfg.Recommendations[ClientClaude] = domain.ClientRecommendation{Primary: domain.ClientSelection{Model: domain.NewModelRef("aihubmix", "fable")}}
	cfg.Recommendations[ClientCodex] = domain.ClientRecommendation{Primary: domain.ClientSelection{Model: domain.NewModelRef("ucloud", "sol")}}

	cloud, err := cfg.SelectModelsForConnectedProviders([]string{"ucloud"})
	if err != nil || !cloud.SelectedModel(ClientClaude).IsZero() || cloud.SelectedModel(ClientCodex) != domain.NewModelRef("ucloud", "sol") {
		t.Fatalf("sparse UCloud activation = %+v, %v", cloud.Clients, err)
	}
	hub, err := cfg.SelectModelsForConnectedProviders([]string{"aihubmix"})
	if err != nil || hub.SelectedModel(ClientClaude) != domain.NewModelRef("aihubmix", "fable") || !hub.SelectedModel(ClientCodex).IsZero() {
		t.Fatalf("sparse AIHubMix activation = %+v, %v", hub.Clients, err)
	}
	cfg.SetSelectedModel(ClientCodex, domain.NewModelRef("ucloud", "sol"), "")
	hub, err = cfg.SelectModelsForConnectedProviders([]string{"aihubmix"})
	if err != nil || hub.SelectedModel(ClientCodex) != domain.NewModelRef("ucloud", "sol") || hub.SelectedModel(ClientClaude) != domain.NewModelRef("aihubmix", "fable") {
		t.Fatalf("explicit Codex binding was replaced: %+v, %v", hub.Clients, err)
	}
}

func TestTeamManifestUsesRequestedFamilies(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	want := []string{
		"amazon.ergo-1.0", "claude-fable-5-2", "claude-haiku-5-5", "claude-opus-5-5", "claude-opus-5-6",
		"claude-sonnet-5-5", "claude-sonnet-5-6", "cohere-command-a", "daisyrose-27b",
		"deepseek-v4.1-flash-1214", "doubao-seed-2-1-pro-260915", "ernie-5.1", "gemini-4-carbon",
		"gemini-4-neon", "gemini-helium", "glm-5.2", "glm-5.4", "gpt-6-luna", "gpt-6.1-terra",
		"gpt-6.2-sol", "gpt-6.3-astra", "grok-4.7", "hy4", "kimi-k3.1-pro", "ling-3.2-flash",
		"longcat-2.5", "mimo-v2.6-pro", "minimax-m2.5", "minimax-m4", "mistral-large-3", "muse-spark-1.3",
		"nemotron-3-ultra-550b-a55b", "qwen4-max", "solar-pro4", "step-5",
	}
	if got := slices.Sorted(maps.Keys(manifest.Families)); !slices.Equal(got, want) {
		t.Fatalf("team logical Models = %v, want %v", got, want)
	}
	order := manifest.FamilyIDs()
	if !slices.Equal(order[:9], []string{"claude-fable-5-2", "claude-opus-5-6", "claude-opus-5-5", "claude-sonnet-5-6", "claude-sonnet-5-5", "claude-haiku-5-5", "gpt-6.3-astra", "gpt-6.2-sol", "gpt-6.1-terra"}) {
		t.Errorf("team families in file order = %v", order)
	}
	if manifest.Families["claude-opus-5-5"].Label != "Claude Opus 5.5" || manifest.Families["claude-opus-5-6"].Label != "Claude Opus 5.6" {
		t.Errorf("Opus identity = %#v", manifest.Families["claude-opus-5-5"])
	}
	// Claude Opus and Sonnet 5.6 succeeded 5.5 on 2026-12-21 on the providers that list them; UCloud lists no 5.6
	// and keeps 5.5.
	claudeLines := map[string][]string{
		"aihubmix": {"claude-opus-5-6", "claude-sonnet-5-6"},
		"dmxapi":   {"claude-opus-5-6", "claude-sonnet-5-6"},
		"suheai":   {"claude-opus-5-6", "claude-sonnet-5-6"},
		"ucloud":   {"claude-opus-5-5", "claude-sonnet-5-5"},
	}
	for _, account := range []string{"aihubmix", "dmxapi", "suheai", "ucloud"} {
		for _, model := range claudeLines[account] {
			id := account + "/" + model
			route, ok := teamModel(t, manifest, id)
			if !ok || route.Provider != account || route.Family != model || route.ID != model {
				t.Errorf("verified Route %q = %+v, want exact Account, Model, and wire identity", id, route)
			}
		}
	}
	for _, account := range []string{"aihubmix", "dmxapi", "ucloud"} {
		// Doubao keeps one family, Volcengine's recommended 260915 build, which DMXAPI and UCloud serve.
		// DeepSeek V4.1 Flash: the dated 1214 build is held on all four providers; Suhe.AI's hold moved there
		// on 2026-12-20 and the undated ID left the file.
		models := []string{"deepseek-v4.1-flash-1214"}
		if account != "aihubmix" {
			models = append(models, "doubao-seed-2-1-pro-260915")
		}
		for _, model := range models {
			id := account + "/" + model
			route, ok := teamModel(t, manifest, id)
			if !ok || route.Provider != account || route.Family != model || route.ID != model {
				t.Errorf("qualified general Route %q = %+v", id, route)
			}
		}
	}
	doubao := teamRoutesWhere(manifest, func(_ domain.ModelRef, route domain.Model) bool {
		return strings.HasPrefix(route.Family, "doubao")
	})
	if want := []string{"dmxapi/doubao-seed-2-1-pro-260915", "ucloud/doubao-seed-2-1-pro-260915"}; !slices.Equal(doubao, want) {
		t.Errorf("Doubao routes = %v, want %v", doubao, want)
	}
	// Suhe.AI listed GPT-6.3 Astra on 2026-12-17, so its GPT-6.2 Astra hold moved to the successor.
	for _, id := range []string{"suheai/gpt-6.3-astra", "suheai/codex-gpt-6.3-astra"} {
		if route, ok := teamModel(t, manifest, id); !ok || route.Family != "gpt-6.3-astra" {
			t.Errorf("%s should be admitted: %+v", id, route)
		}
	}
	suheaiGPT := teamRoutesWhere(manifest, func(ref domain.ModelRef, route domain.Model) bool {
		return ref.Provider() == "suheai" && strings.HasPrefix(route.Family, "gpt")
	})
	if want := []string{
		"suheai/codex-gpt-6-luna", "suheai/codex-gpt-6.1-terra", "suheai/codex-gpt-6.2-sol", "suheai/codex-gpt-6.3-astra",
		"suheai/gpt-6-luna", "suheai/gpt-6.1-terra", "suheai/gpt-6.2-sol", "suheai/gpt-6.3-astra",
	}; !slices.Equal(suheaiGPT, want) {
		t.Errorf("Suhe.AI GPT routes = %v, want %v", suheaiGPT, want)
	}
}

func TestTeamManifestMovesSuheAIDeepSeekTo1214(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	if route, ok := teamModel(t, manifest, "suheai/deepseek-v4.1-flash-1214"); !ok || route.Family != "deepseek-v4.1-flash-1214" ||
		!slices.Equal(route.AdmittedProtocols(), []domain.EndpointProtocol{domain.ProtocolChat}) {
		t.Errorf("suheai/deepseek-v4.1-flash-1214 should be admitted on Chat Completions: %+v", route)
	}
	suheaiDeepSeek := teamRoutesWhere(manifest, func(ref domain.ModelRef, route domain.Model) bool {
		return ref.Provider() == "suheai" && strings.HasPrefix(route.Family, "deepseek")
	})
	if want := []string{"suheai/deepseek-v4.1-flash-1214"}; !slices.Equal(suheaiDeepSeek, want) {
		t.Errorf("Suhe.AI DeepSeek routes = %v, want %v", suheaiDeepSeek, want)
	}
}

func TestTeamManifestGrokUpgradeKeepsAllThreeProviders(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	var families []string
	for family := range manifest.Families {
		if strings.HasPrefix(family, "grok") {
			families = append(families, family)
		}
	}
	slices.Sort(families)
	if want := []string{"grok-4.7"}; !slices.Equal(families, want) {
		t.Errorf("Grok families = %v, want %v", families, want)
	}
	routes := teamRoutesWhere(manifest, func(_ domain.ModelRef, route domain.Model) bool {
		return strings.HasPrefix(route.Family, "grok")
	})
	if want := []string{"aihubmix/grok-4.7", "dmxapi/grok-4.7", "ucloud/grok-4.7"}; !slices.Equal(routes, want) {
		t.Errorf("Grok routes = %v, want %v", routes, want)
	}
	for _, account := range []string{"aihubmix", "dmxapi", "ucloud"} {
		id := account + "/grok-4.7"
		route, ok := teamModel(t, manifest, id)
		if !ok || route.Provider != account || route.Family != "grok-4.7" || route.ID != "grok-4.7" ||
			!slices.Equal(route.AdmittedProtocols(), []domain.EndpointProtocol{domain.ProtocolResponses}) {
			t.Errorf("qualified Grok Route %q = %+v", id, route)
		}
	}
}

func TestTeamManifestKeepsOnlyQualifiedMiMoModels(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	route, ok := teamModel(t, manifest, "ucloud/mimo-v2.6-pro")
	if !ok || route.Provider != "ucloud" || route.Family != "mimo-v2.6-pro" || route.ID != "mimo-v2.6-pro" ||
		!slices.Contains(route.AdmittedProtocols(), domain.ProtocolResponses) {
		t.Errorf("qualified UCloud MiMo Route = %+v", route)
	}
	routes := teamRoutesWhere(manifest, func(_ domain.ModelRef, route domain.Model) bool {
		return route.Family == "mimo-v2.6-pro"
	})
	if want := []string{"ucloud/mimo-v2.6-pro"}; !slices.Equal(routes, want) {
		t.Errorf("MiMo routes = %v, want %v", routes, want)
	}
}

func TestTeamManifestUsesQualifiedChatProtocolForUCloudGLM(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	route, ok := teamModel(t, manifest, "ucloud/glm-5.4")
	if !ok || !slices.Equal(route.AdmittedProtocols(), []domain.EndpointProtocol{domain.ProtocolChat}) {
		t.Fatalf("UCloud GLM 5.4 protocols = %v, want Chat Completions", route.AdmittedProtocols())
	}
}

func TestTeamManifestKeepsQualifiedAdditionalVendorModels(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	if manifest.Providers["aihubmix"].Endpoints.Chat != "https://api.inferera.com/v1" {
		t.Errorf("AIHubMix Chat Completions endpoint = %q", manifest.Providers["aihubmix"].Endpoints.Chat)
	}
	want := map[string]struct {
		model    string
		wire     string
		protocol domain.EndpointProtocol
	}{
		"aihubmix/cohere-command-a":                {"cohere-command-a", "cohere-command-a", domain.ProtocolChat},
		"aihubmix/ernie-5.1":                       {"ernie-5.1", "ernie-5.1", domain.ProtocolResponses},
		"aihubmix/mistral-large-3":                 {"mistral-large-3", "mistral-large-3", domain.ProtocolChat},
		"aihubmix/nemotron-3-ultra-550b-a55b-free": {"nemotron-3-ultra-550b-a55b", "nemotron-3-ultra-550b-a55b-free", domain.ProtocolChat},
	}
	for id, expected := range want {
		route, ok := teamModel(t, manifest, id)
		if !ok || route.Provider != "aihubmix" || route.Family != expected.model || route.ID != expected.wire ||
			!slices.Equal(route.AdmittedProtocols(), []domain.EndpointProtocol{expected.protocol}) {
			t.Errorf("qualified vendor Route %q = %+v, want %+v", id, route, expected)
		}
	}
}

func TestTeamManifestRefreshPreservesExplicitSupersededModels(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	for _, selected := range []struct{ model, label, route, wire string }{
		{"command-a-03-2025", "Cohere Command A", "aihubmix/command-a-03-2025", "command-a-03-2025"},
		{"nemotron-3-super-120b-a12b", "NVIDIA Nemotron 3 Super", "aihubmix/nemotron-3-super-120b-a12b-free", "nemotron-3-super-120b-a12b-free"},
	} {
		t.Run(selected.model, func(t *testing.T) {
			cfg := domain.NewConfig(testAdmission())
			cfg.Providers["aihubmix"] = manifest.Providers["aihubmix"]
			cfg.Families[selected.model] = domain.Family{Label: selected.label}
			ref := domain.NewModelRef("aihubmix", selected.wire)
			// The superseded model keeps the label it was selected under, which
			// the team file's model of the same name no longer derives.
			cfg.Models[ref] = domain.Model{Provider: "aihubmix", Family: selected.model, ID: selected.wire, Label: "AIHubMix · " + selected.wire,
				Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolChat: {}}}
			cfg.SetSelectedModel(ClientHermes, ref, "")
			merged, _, err := domain.MergeTeamFile(cfg, manifest, true)
			if err != nil {
				t.Fatal(err)
			}
			runtime, err := merged.ResolveRuntime(ClientHermes, domain.ModelRef{})
			if err != nil || merged.SelectedModel(ClientHermes) != ref || runtime.UpstreamModel != selected.wire {
				t.Fatalf("team refresh replaced explicit Route %q: %+v, %v", selected.route, runtime, err)
			}
		})
	}
}

func TestTeamManifestModelsUseCanonicalIDsAndExactProviderWireIDs(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	cfg, _, err := domain.MergeTeamFile(domain.NewConfig(testAdmission()), manifest, true)
	if err != nil {
		t.Fatal(err)
	}
	for routeID, route := range manifest.Models {
		if route.Family != strings.ToLower(route.Family) {
			t.Errorf("model %s's family %q is not lower-case", routeID, route.Family)
		}
		if _, ok := manifest.Providers[route.Provider]; !ok {
			t.Errorf("Route %q references unknown Account %q", routeID, route.Provider)
		}
		if _, ok := manifest.Families[route.Family]; !ok {
			t.Errorf("Route %q references unknown Model %q", routeID, route.Family)
		}
		compatible, compatibilityErr := cfg.ProtocolClientIDs(routeID)
		if route.ID == "" || len(route.AdmittedProtocols()) == 0 || compatibilityErr != nil || len(compatible) == 0 {
			t.Errorf("Route %q has no exact wire ID or compatible client/protocol: %v", routeID, compatibilityErr)
		}
	}
	wireIdentities := map[string]struct{ model, wire string }{
		"aihubmix/claude-haiku-5-5":     {"claude-haiku-5-5", "claude-haiku-5-5"},
		"dmxapi/claude-haiku-5-5":       {"claude-haiku-5-5", "claude-haiku-5-5"},
		"dmxapi/claude-haiku-5-5-cc":    {"claude-haiku-5-5", "claude-haiku-5-5-cc"},
		"ucloud/claude-haiku-5-5":       {"claude-haiku-5-5", "claude-haiku-5-5"},
		"dmxapi/claude-fable-5-2-cc":    {"claude-fable-5-2", "claude-fable-5-2-cc"},
		"dmxapi/claude-opus-5-6-cc":     {"claude-opus-5-6", "claude-opus-5-6-cc"},
		"dmxapi/claude-sonnet-5-6":      {"claude-sonnet-5-6", "claude-sonnet-5-6"},
		"dmxapi/claude-sonnet-5-6-cc":   {"claude-sonnet-5-6", "claude-sonnet-5-6-cc"},
		"suheai/claude-code-opus-5-6":   {"claude-opus-5-6", "claude-code-opus-5-6"},
		"suheai/claude-code-sonnet-5-6": {"claude-sonnet-5-6", "claude-code-sonnet-5-6"},
		"ucloud/claude-opus-5-5":        {"claude-opus-5-5", "claude-opus-5-5"},
		"ucloud/claude-sonnet-5-5":      {"claude-sonnet-5-5", "claude-sonnet-5-5"},
		"dmxapi/gpt-6.2-sol-cdx":        {"gpt-6.2-sol", "gpt-6.2-sol-cdx"},
		"dmxapi/gpt-6.3-astra-cdx":      {"gpt-6.3-astra", "gpt-6.3-astra-cdx"},
		"dmxapi/gpt-6.1-terra":          {"gpt-6.1-terra", "gpt-6.1-terra"},
		"dmxapi/gpt-6.1-terra-cdx":      {"gpt-6.1-terra", "gpt-6.1-terra-cdx"},
		"dmxapi/gpt-6.1-terra-ssvip":    {"gpt-6.1-terra", "gpt-6.1-terra-ssvip"},
		"dmxapi/gemini-helium-ant":      {"gemini-helium", "gemini-helium-ant"},
	}
	for routeID, want := range wireIdentities {
		route, ok := teamModel(t, manifest, routeID)
		if !ok || route.Family != want.model || route.ID != want.wire {
			t.Errorf("channel Route %q = %+v, want canonical Model %q and wire %q", routeID, route, want.model, want.wire)
		}
	}
}

func TestTeamManifestRecommendationsRespectQualifiedModels(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	cfg, _, err := domain.MergeTeamFile(domain.NewConfig(testAdmission()), manifest, true)
	if err != nil {
		t.Fatal(err)
	}
	// Each client's choices are models of the file that the client can use,
	// and a later choice never replaces an explicit selection of another: a
	// client that selects its last choice keeps it when only the first choice's
	// provider has a Token.
	for client, recommendation := range manifest.Recommendations {
		choices := recommendation.Selections()
		for _, choice := range choices {
			if _, err := manifest.ResolveSelection(client, choice); err != nil {
				t.Errorf("%s recommends %s, which it cannot use: %v", client, choice.Model, err)
			}
		}
		last := choices[len(choices)-1]
		explicit := cfg.Clone()
		explicit.SetSelectedModel(client, last.Model, last.Protocol)
		selected, err := explicit.SelectModelsForConnectedProviders([]string{choices[0].Model.Provider()})
		if err != nil {
			t.Fatal(err)
		}
		if selected.SelectedModel(client) != last.Model {
			t.Errorf("a recommendation replaced %s's explicit selection of %s: %+v", client, last.Model, selected.Clients[client])
		}
	}
}

func TestTeamProviderEndpointsHaveHosts(t *testing.T) {
	_, parsedManifest := loadTeamManifest(t)
	hosts := map[string]string{
		"aihubmix": "api.inferera.com", "dmxapi": "www.dmxapi.cn", "suheai": "suheai.cn", "ucloud": "api.modelverse.cn",
	}
	for accountID, account := range parsedManifest.Providers {
		for _, endpoint := range []string{account.Endpoints.Responses, account.Endpoints.Chat, account.Endpoints.Anthropic} {
			if endpoint == "" {
				continue
			}
			parsed, parseErr := url.Parse(endpoint)
			if parseErr != nil || parsed.Hostname() != hosts[accountID] {
				t.Fatalf("team Account %q contains an unreviewed endpoint %q", accountID, endpoint)
			}
		}
	}
}

func TestTeamManifestDerivesPlainModelLabelsAndKeepsChannelOverrides(t *testing.T) {
	_, manifest := loadTeamManifest(t)
	cfg, _, err := domain.MergeTeamFile(domain.NewConfig(testAdmission()), manifest, true)
	if err != nil {
		t.Fatal(err)
	}
	channel := regexp.MustCompile(`^[A-Z][A-Z0-9]*$`)
	for routeID, route := range manifest.Models {
		base := manifest.Providers[route.Provider].Label + " · " + manifest.Families[route.Family].Label
		if route.Label == "" {
			// A variant of its family, such as UCloud's muse-wonder-1.0,
			// adds the rest of its ID.
			want := base
			if rest, variant := strings.CutPrefix(route.ID, route.Family+"-"); variant {
				want += " · " + rest
			}
			if got := cfg.ModelLabel(routeID); got != want {
				t.Errorf("plain Route %q label = %q, want %q", routeID, got, want)
			}
			continue
		}
		parts := strings.Split(route.Label, " · ")
		if len(parts) != 3 || parts[0]+" · "+parts[1] != base || !channel.MatchString(parts[2]) {
			t.Errorf("Route %q must omit a plain label or distinguish an uppercase channel: %q", routeID, route.Label)
			continue
		}
		if got := cfg.ModelLabel(routeID); got != route.Label {
			t.Errorf("channel Route %q label = %q, want %q", routeID, got, route.Label)
		}
	}
}

func TestModelLabelDerivesDisplayWithoutChangingExactWireModel(t *testing.T) {
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["ucloud"] = domain.Provider{
		Label: "UCloud", Endpoints: domain.Endpoints{Responses: "https://ucloud.test/v1"},
	}
	cfg.Families["minimax-m3"] = domain.Family{Label: "MiniMax M3"}
	cfg.Models[domain.NewModelRef("ucloud", "MiniMax-M3")] = domain.Model{
		Provider: "ucloud", Family: "minimax-m3", ID: "MiniMax-M3",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {domain.CapabilityText}},
	}
	if got := cfg.ModelLabel(domain.NewModelRef("ucloud", "MiniMax-M3")); got != "UCloud · MiniMax M3" {
		t.Fatalf("derived Route label = %q", got)
	}
	runtime, err := cfg.ResolveRuntime(ClientCodex, domain.NewModelRef("ucloud", "MiniMax-M3"))
	if err != nil || runtime.ModelLabel != "UCloud · MiniMax M3" || runtime.UpstreamModel != "MiniMax-M3" {
		t.Fatalf("resolved label and exact wire model = %+v, %v", runtime, err)
	}
	route := cfg.Models[domain.NewModelRef("ucloud", "MiniMax-M3")]
	route.Label = "UCloud · MiniMax M3 · Channel"
	cfg.Models[domain.NewModelRef("ucloud", "MiniMax-M3")] = route
	if got := cfg.ModelLabel(domain.NewModelRef("ucloud", "MiniMax-M3")); got != route.Label {
		t.Fatalf("explicit Route label = %q, want %q", got, route.Label)
	}
}

func TestTeamManifestUsesNativeExportLayout(t *testing.T) {
	data, manifest := loadTeamManifest(t)
	cfg, _, err := domain.MergeTeamFile(domain.NewConfig(testAdmission()), manifest, true)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := ExportTeamFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, canonical) {
		t.Errorf("team manifest must use the native canonical export order and layout:\nwant:\n%s\ngot:\n%s", canonical, data)
	}
}
