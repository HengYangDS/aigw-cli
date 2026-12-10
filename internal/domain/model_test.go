package domain

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestConfigQueriesOwnProviderAndModelSelectionSemantics(t *testing.T) {
	cfg := NewConfig(testAdmission())
	cfg.Providers["gateway"] = Provider{
		Label:     "Gateway",
		Endpoints: Endpoints{Anthropic: "https://gateway.test/anthropic"},
	}
	cfg.Models[NewModelRef("gateway", "claude-zeta")] = testModel("Zeta", "gateway", "claude-zeta", ProtocolAnthropic)
	cfg.Models[NewModelRef("gateway", "claude-test")] = testModel("Alpha", "gateway", "claude-test", ProtocolAnthropic)
	cfg.SetSelectedModel(ClientClaude, NewModelRef("gateway", "claude-test"), "")

	// Models added without a file come after the file's, in identity order.
	if got := cfg.ModelRefs(); !reflect.DeepEqual(got, []ModelRef{NewModelRef("gateway", "claude-test"), NewModelRef("gateway", "claude-zeta")}) {
		t.Fatalf("ModelRefs() = %#v", got)
	}
	if got := cfg.SelectedProviderIDs(); !reflect.DeepEqual(got, []string{"gateway"}) {
		t.Fatalf("SelectedAccountIDs() = %#v; want the selected Route's Account", got)
	}
}

func TestEnabledClientIDsFollowConfigurationNotSupportedCapabilities(t *testing.T) {
	cfg := NewConfig(testAdmission())
	if got := cfg.EnabledClientIDs(); len(got) != 0 {
		t.Fatalf("empty scope = %v", got)
	}
	cfg.SetClientActivation(ClientCodex, true, "", nil)
	cfg.SetClientActivation(ClientClaude, false, "", nil)
	if got := cfg.EnabledClientIDs(); !reflect.DeepEqual(got, []string{ClientCodex}) {
		t.Fatalf("single-client scope = %v", got)
	}
	cfg.SetClientActivation(ClientClaude, true, "", nil)
	if got := cfg.EnabledClientIDs(); !reflect.DeepEqual(got, []string{ClientClaude, ClientCodex}) {
		t.Fatalf("full scope = %v", got)
	}
}

func TestRequiredProviderTokensFollowEnabledModelsAndCredentialCommands(t *testing.T) {
	cfg := validConfig()
	cfg.Normalize()
	if got := cfg.RequiredProviderTokenIDs(); len(got) != 0 {
		t.Fatalf("disabled Routes require Tokens: %v", got)
	}
	binding := cfg.Clients[ClientCodex]
	binding.Enabled = true
	cfg.Clients[ClientCodex] = binding
	want := []string{cfg.Models[cfg.SelectedModel(ClientCodex)].Provider}
	if got := cfg.RequiredProviderTokenIDs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("enabled Token scope = %v, want %v", got, want)
	}
	binding.CredentialCommand = filepath.Join(t.TempDir(), "external-reader")
	cfg.Clients[ClientCodex] = binding
	if got := cfg.RequiredProviderTokenIDs(); len(got) != 0 {
		t.Fatalf("external credential ownership requires a duplicate Token: %v", got)
	}
	runtime, err := cfg.ResolveRuntime(ClientCodex, ModelRef{})
	if err != nil || runtime.UsesAIGWCredentialStore() || runtime.ProviderID != want[0] {
		t.Fatalf("external credential ownership changed the provider: %+v, %v", runtime, err)
	}
	cfg.Providers[want[0]] = cfg.Providers["dmx"]
	cfg.Models[NewModelRef("dmx", "claude-test")] = testModel("Shared", want[0], "claude-test", ProtocolAnthropic)
	claude := cfg.Clients[ClientClaude]
	claude.Enabled = true
	cfg.Clients[ClientClaude] = claude
	if got := cfg.RequiredProviderTokenIDs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("shared Account lost its AIGW-owned credential consumer: %v", got)
	}
	claude.CredentialCommand = binding.CredentialCommand
	cfg.Clients[ClientClaude] = claude
	if got := cfg.RequiredProviderTokenIDs(); len(got) != 0 {
		t.Fatalf("shared external credential consumers require a duplicate Token: %v", got)
	}
}

func validConfig() Config {
	return Config{
		Version: ConfigVersion,
		Providers: map[string]Provider{
			"dmx":    {Label: "DMXAPI", Endpoints: Endpoints{Responses: "https://example.test/v1", Anthropic: "https://example.test"}},
			"backup": {Label: "Backup", Endpoints: Endpoints{Responses: "https://backup.test/v1"}},
		},
		Models: map[ModelRef]Model{
			NewModelRef("dmx", "claude-test"): testModel("DMXAPI", "dmx", "claude-test", ProtocolAnthropic),
			NewModelRef("backup", "gpt-test"): testModel("Backup", "backup", "gpt-test", ProtocolResponses),
		},
		Recommendations: map[string]ClientRecommendation{},
		Clients: map[string]ClientBinding{
			ClientClaude: {Model: NewModelRef("dmx", "claude-test")},
			ClientCodex:  {Model: NewModelRef("backup", "gpt-test")},
		},
		admission: testAdmission(),
	}
}

func testModel(label, account, model string, protocols ...EndpointProtocol) Model {
	interfaces := make(map[EndpointProtocol][]Capability, len(protocols))
	for _, protocol := range protocols {
		interfaces[protocol] = []Capability{}
	}
	return Model{Label: label, Provider: account, ID: model, Family: model, Protocols: interfaces}
}

func TestConfigCloneDoesNotShareMutableState(t *testing.T) {
	original := validConfig()
	account := original.Providers["dmx"]
	account.BalanceProbe = &BalanceProbe{Kind: "dmxapi", BaseURL: "https://diagnostics.test"}
	original.Providers["dmx"] = account
	original.Clients = map[string]ClientBinding{}
	original.SetClientActivation(ClientCodex, true, "", []string{"one"})
	original.Recommendations[ClientClaude] = ClientRecommendation{Primary: ClientSelection{Model: NewModelRef("dmx", "claude-test")}}

	clone := original.Clone()
	clone.Providers["dmx"].BalanceProbe.BaseURL = "https://changed.test"
	if original.Providers["dmx"].BalanceProbe.BaseURL != "https://diagnostics.test" {
		t.Fatal("clone shares account diagnostics with original")
	}
	original.Providers["dmx"].BalanceProbe.Kind = "another"
	if clone.Providers["dmx"].BalanceProbe.Kind != "dmxapi" {
		t.Fatal("original shares account diagnostics with clone")
	}
	clone.Providers["dmx"] = Provider{Label: "Changed"}
	clone.Models[NewModelRef("dmx", "claude-test")] = Model{Label: "Changed"}
	clone.SetSelectedModel(ClientClaude, NewModelRef("dmx", "changed"), "")
	clone.Recommendations[ClientClaude] = ClientRecommendation{Primary: ClientSelection{Model: NewModelRef("dmx", "changed")}}
	adapter := clone.Clients[ClientCodex]
	adapter.Targets[0] = "changed"
	clone.Clients[ClientCodex] = adapter

	if original.Providers["dmx"].Label == "Changed" || original.Models[NewModelRef("dmx", "claude-test")].Label == "Changed" {
		t.Fatal("clone shares map state with original")
	}
	if original.SelectedModel(ClientClaude) == NewModelRef("dmx", "changed") || original.RecommendedModel(ClientClaude) == NewModelRef("dmx", "changed") {
		t.Fatal("clone shares selection overrides with original")
	}
	if original.Clients[ClientCodex].Targets[0] == "changed" {
		t.Fatal("clone shares adapter targets with original")
	}
}

func TestValidateRejectsUnsafeOrAmbiguousConfiguration(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Config)
		want string
	}{
		{"model stored under another reference", func(c *Config) { c.Models[NewModelRef("dmx", "other")] = c.Models[NewModelRef("dmx", "claude-test")] }, "is stored as dmx/other"},
		{"uppercase account name", func(c *Config) { c.Providers["Alpha"] = c.Providers["dmx"] }, "must be lowercase"},
		{"unknown selected model", func(c *Config) { c.SetSelectedModel(ClientClaude, NewModelRef("dmx", "missing"), "") }, "unknown model dmx/missing"},
		{"unknown client", func(c *Config) { c.Clients["chat"] = ClientBinding{Model: NewModelRef("dmx", "claude-test")} }, "unknown client"},
		{"unknown recommended model", func(c *Config) {
			c.Recommendations[ClientClaude] = ClientRecommendation{Primary: ClientSelection{Model: NewModelRef("dmx", "missing")}}
		}, "unknown model dmx/missing"},
		{"unknown recommended client", func(c *Config) {
			c.Recommendations["chat"] = ClientRecommendation{Primary: ClientSelection{Model: NewModelRef("dmx", "claude-test")}}
		}, "unknown client recommendation"},
		{"incompatible recommendation", func(c *Config) {
			c.Recommendations[ClientCodex] = ClientRecommendation{Primary: ClientSelection{Model: NewModelRef("dmx", "claude-test"), Protocol: ProtocolAnthropic}}
		}, "does not support"},
		{"url user info", func(c *Config) {
			a := c.Providers["dmx"]
			a.Endpoints.Anthropic = "https://user:secret@example.test"
			c.Providers["dmx"] = a
		}, "userinfo"},
		{"url secret query", func(c *Config) {
			a := c.Providers["dmx"]
			a.Endpoints.Anthropic = "https://example.test?api_key=secret"
			c.Providers["dmx"] = a
		}, "credential-like"},
		{"remote plain http", func(c *Config) {
			a := c.Providers["dmx"]
			a.Endpoints.Anthropic = "http://example.test"
			c.Providers["dmx"] = a
		}, "loopback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.edit(&cfg)
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestValidationReportsStableFirstProblemWithoutChangingConfiguration(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*Config)
		want string
	}{
		{"accounts", func(c *Config) {
			c.Providers = map[string]Provider{"alpha": {}, "zeta": {}}
		}, `provider "alpha" has an empty label`},
		{"models", func(c *Config) {
			c.Models = map[ModelRef]Model{NewModelRef("zeta", "z"): {Provider: "zeta", ID: "z"}, NewModelRef("alpha", "a"): {Provider: "alpha", ID: "a"}}
		}, `model alpha/a names the unknown provider "alpha"`},
		{"recommendations", func(c *Config) {
			c.Recommendations = map[string]ClientRecommendation{
				ClientClaude: {Primary: ClientSelection{Model: NewModelRef("dmx", "missing")}},
				ClientCodex:  {Primary: ClientSelection{Model: NewModelRef("dmx", "missing")}},
			}
		}, `client recommendation "claude" choice 1: names the unknown model dmx/missing`},
		{"client bindings", func(c *Config) {
			c.Clients = map[string]ClientBinding{"alpha": {}, "zeta": {}}
		}, `unknown client "alpha"`},
		{"protocol endpoints", func(c *Config) {
			c.Providers = map[string]Provider{"alpha": {Label: "Alpha", Endpoints: Endpoints{
				Responses: "invalid", Anthropic: "invalid",
			}}}
		}, `provider "alpha" endpoint anthropic: URL must use http or https and include a host`},
		{"credential query parameters", func(c *Config) {
			c.Providers = map[string]Provider{"alpha": {Label: "Alpha", Endpoints: Endpoints{
				Anthropic: "https://example.test?token=value&api_key=value",
			}}}
		}, `provider "alpha" endpoint anthropic: credential-like query parameter "api_key" is forbidden`},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := validConfig()
			test.edit(&cfg)
			before := validConfig()
			test.edit(&before)
			for range 64 {
				err := cfg.Validate()
				if err == nil || err.Error() != test.want {
					t.Fatalf("Validate() = %v; want %s", err, test.want)
				}
			}
			if !reflect.DeepEqual(cfg, before) {
				t.Fatal("validation changed configuration")
			}
		})
	}
}

func TestValidateAllowsProviderNeutralExplicitDiagnostics(t *testing.T) {
	cfg := validConfig()
	account := cfg.Providers["dmx"]
	account.BalanceProbe = &BalanceProbe{Kind: "future-provider", BaseURL: "https://diagnostics.example.test"}
	cfg.Providers["dmx"] = account
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit provider diagnostics must remain configuration-valid even when this build has no driver: %v", err)
	}
}

func TestValidateRejectsRuntimeModelReferencingUnknownProviderOrInvalidClientOptions(t *testing.T) {
	cfg := NewConfig(testAdmission())
	cfg.Providers["dmx"] = Provider{Label: "DMXAPI", Endpoints: Endpoints{Responses: "https://dmx.test/v1", Anthropic: "https://dmx.test"}}
	cfg.Models[NewModelRef("missing", "gpt-5.6")] = testModel("Codex", "missing", "gpt-5.6", ProtocolResponses)
	cfg.SetSelectedModel(ClientCodex, NewModelRef("missing", "gpt-5.6"), "")
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), `unknown provider "missing"`) {
		t.Fatalf("error = %v", err)
	}
	delete(cfg.Models, NewModelRef("missing", "gpt-5.6"))
	delete(cfg.Clients, ClientCodex)
	cfg.Models[NewModelRef("dmx", "claude-opus")] = testModel("Codex", "dmx", "claude-opus", ProtocolAnthropic)
	cfg.Clients[ClientClaude] = ClientBinding{Model: NewModelRef("dmx", "claude-opus"), RetryPolicy: &RetryPolicy{RequestMaxRetries: new(uint64)}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "no admitted native retry-budget capability") {
		t.Fatalf("error = %v", err)
	}
}

func TestValidateRequiresEachSelectedBindingsClientProtocol(t *testing.T) {
	for _, client := range testClientSpecs() {
		t.Run(client.ID, func(t *testing.T) {
			cfg := validConfig()
			cfg.Normalize()
			cfg.Families["model"] = Family{Label: "Model"}
			cfg.Models = map[ModelRef]Model{NewModelRef("dmx", "selected"): {
				Label: "Selected Model", Provider: "dmx", ID: "selected", Family: "model",
				Protocols: map[EndpointProtocol][]Capability{client.EndpointProtocols[0]: {}},
			}}
			cfg.Clients = map[string]ClientBinding{client.ID: {Model: NewModelRef("dmx", "selected"), Protocol: client.EndpointProtocols[0]}}
			if err := cfg.Validate(); err != nil {
				t.Fatalf("compatible route: %v", err)
			}
			account := cfg.Providers["dmx"]
			switch client.EndpointProtocols[0] {
			case ProtocolAnthropic:
				account.Endpoints.Anthropic = ""
			case ProtocolResponses:
				account.Endpoints.Responses = ""
			case ProtocolChat:
				account.Endpoints.Chat = ""
			}
			cfg.Providers["dmx"] = account
			before := cfg.Clone()
			err := cfg.Validate()
			var missing *RuntimeMissingEndpointError
			if !errors.As(err, &missing) || missing.ProviderID != "dmx" || missing.Protocol != client.EndpointProtocols[0] {
				t.Fatalf("incompatible route error = %v; want Account dmx protocol %s", err, client.EndpointProtocols[0])
			}
			if !strings.Contains(err.Error(), "dmx/selected") {
				t.Fatalf("validation error omits the model: %v", err)
			}
			if !reflect.DeepEqual(cfg, before) {
				t.Fatal("validation changed configuration")
			}
		})
	}
}

func TestValidateRequiresAValidFamily(t *testing.T) {
	for _, testCase := range []struct {
		name string
		edit func(*Model)
		want string
	}{
		{name: "invalid family", edit: func(route *Model) { route.Family = " " }, want: `names the invalid family " "`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := validConfig()
			route := cfg.Models[NewModelRef("dmx", "claude-test")]
			testCase.edit(&route)
			cfg.Models[NewModelRef("dmx", "claude-test")] = route
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error = %v, want substring %q", err, testCase.want)
			}
		})
	}
}

func TestValidateTreatsModelIDAsTransparentConfiguration(t *testing.T) {
	cfg := validConfig()
	cfg.Normalize()
	cfg.Families["upstream-model"] = Family{Label: "Upstream Model"}
	for _, id := range []string{"gpt-5.6-terra-cdx", "openai/gpt-oss", "MiniMax-M3.1 Flash"} {
		ref := NewModelRef("dmx", id)
		cfg.Models[ref] = Model{Provider: "dmx", ID: id, Family: "upstream-model", Label: "DMXAPI · " + id, Protocols: map[EndpointProtocol][]Capability{ProtocolResponses: {}}}
		cfg.SetSelectedModel(ClientCodex, ref, "")
		if err := cfg.Validate(); err != nil {
			t.Fatalf("model ID %q must not be rejected by product-specific naming policy: %v", id, err)
		}
	}
	cfg.Models[NewModelRef("dmx", " ")] = Model{Provider: "dmx", ID: " "}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "empty ID") {
		t.Fatalf("a blank model ID = %v", err)
	}
}

// TestDeprecatedModelKeepsSelectionsAndRefusesRecommendations keeps a client
// that selects a deprecated model valid, and refuses a recommendation of one.
func TestDeprecatedModelKeepsSelectionsAndRefusesRecommendations(t *testing.T) {
	cfg := validConfig()
	ref := NewModelRef("backup", "gpt-test")
	model := cfg.Models[ref]
	model.Deprecated = true
	cfg.Models[ref] = model
	if err := cfg.Validate(); err != nil {
		t.Fatalf("a selection of a deprecated model must stay valid: %v", err)
	}
	cfg.Recommendations[ClientCodex] = ClientRecommendation{Primary: ClientSelection{Model: ref}}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "names the deprecated model backup/gpt-test") {
		t.Fatalf("a recommendation of a deprecated model = %v", err)
	}
}

func TestNormalizeFillsEveryNilCollection(t *testing.T) {
	cfg := Config{}
	cfg.Normalize()
	if cfg.Providers == nil || cfg.Models == nil || cfg.Recommendations == nil || cfg.Clients == nil {
		t.Fatalf("normalized config still has nil collections: %#v", cfg)
	}
}

func TestValidateAdmitsClientAdapterTargets(t *testing.T) {
	cfg := validConfig()
	cfg.Clients = map[string]ClientBinding{
		ClientCodex: {Model: NewModelRef("backup", "gpt-test"), Enabled: true, Targets: []string{"a", "b"}},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("adapters keyed by admitted client must validate: %v", err)
	}
}

// TestValidateAcceptsAConfigurationWithoutModels shows that providers without
// models, and a configuration without anything, are valid, while a model
// still needs its provider.
func TestValidateAcceptsAConfigurationWithoutModels(t *testing.T) {
	cfg := validConfig()
	cfg.Models = map[ModelRef]Model{}
	cfg.Clients = map[string]ClientBinding{}
	cfg.Recommendations = map[string]ClientRecommendation{}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("providers without models: %v", err)
	}
	empty := NewConfig(testAdmission())
	if err := empty.Validate(); err != nil {
		t.Fatalf("an empty configuration: %v", err)
	}
	cfg = validConfig()
	cfg.Providers = map[string]Provider{}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), `names the unknown provider "backup"`) {
		t.Fatalf("models without their provider: %v", err)
	}
}

func TestValidateRejectsEmptyLabelsAndUnnamedOrUnendpointedProviders(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Config)
		want string
	}{
		{"empty model label", func(c *Config) {
			c.Families = map[string]Family{"claude-test": {Label: "  "}}
		}, "empty label"},
		{"invalid account name", func(c *Config) {
			c.Providers["bad name"] = c.Providers["dmx"]
		}, "invalid provider ID"},
		{"empty account label", func(c *Config) {
			a := c.Providers["dmx"]
			a.Label = " "
			c.Providers["dmx"] = a
		}, "empty label"},
		{"account without endpoint", func(c *Config) {
			c.Providers["dmx"] = Provider{Label: "DMXAPI"}
		}, "must define at least one endpoint"},
		{"account probe invalid kind", func(c *Config) {
			a := c.Providers["dmx"]
			a.BalanceProbe = &BalanceProbe{Kind: "bad kind", BaseURL: "https://diagnostics.example.test"}
			c.Providers["dmx"] = a
		}, "invalid balance probe kind"},
		{"account probe invalid endpoint", func(c *Config) {
			a := c.Providers["dmx"]
			a.BalanceProbe = &BalanceProbe{Kind: "future", BaseURL: "not-a-url"}
			c.Providers["dmx"] = a
		}, "balance probe"},
		{"model of no provider", func(c *Config) {
			p := c.Models[NewModelRef("dmx", "claude-test")]
			p.Provider = "absent"
			delete(c.Models, NewModelRef("dmx", "claude-test"))
			c.Models[NewModelRef("absent", "claude-test")] = p
		}, `names the unknown provider "absent"`},
		{"binding names unknown model", func(c *Config) {
			c.SetSelectedModel(ClientClaude, NewModelRef("dmx", "missing"), "")
		}, "names the unknown model dmx/missing"},
		{"unknown client", func(c *Config) {
			c.Clients = map[string]ClientBinding{"gemini": {Enabled: true}}
		}, "unknown client"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.edit(&cfg)
			err := cfg.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

// fullRoute is a route with every field set, so that a field added to Runtime
// reaches TestEveryRuntimeFieldHasADecisionInEqual with a value to change.
func fullRoute() Runtime {
	return Runtime{
		Model: NewModelRef("dmxapi", "gpt-6.1-sol"), ModelLabel: "DMXAPI · GPT-6.1 Sol", ProviderID: "dmxapi",
		ProviderLabel: "DMXAPI", Client: "codex", Endpoint: "https://dmxapi.test/v1",
		UpstreamEndpoint: "https://dmxapi.test/v1", Protocol: ProtocolResponses, UpstreamModel: "gpt-6.1-sol",
		FamilyID: "gpt-6.1-sol", CredentialCommand: "aigw credential codex fp", ContextWindow: 200_000,
		FamilyVariants: map[string]string{"gpt-6.1-sol": "gpt-6.1-sol-cdx"},
		Listed:         []ListedModel{{ID: "gpt-6.1-sol-cdx", Family: "gpt-6.1-sol", Name: "GPT-6.1 Sol", Window: 200_000}},
		Auxiliary:      AuxiliaryModel{Family: "gpt-6-luna", Model: NewModelRef("dmxapi", "gpt-6-luna"), ID: "gpt-6-luna", Window: 200_000},
		RetryPolicy:    &RetryPolicy{},
	}
}

// Equal compares the fields that the route owns, named one by one; the listed
// models are no part of it, and an absent variant map equals an empty one.
func TestEqualComparesTheRouteFields(t *testing.T) {
	route := fullRoute()
	same := route
	if !route.Equal(same) {
		t.Fatal("a route does not equal itself")
	}
	listed := route
	listed.Listed = []ListedModel{{ID: "another-model"}}
	if !route.Equal(listed) {
		t.Fatal("the listed models are no part of the route, but they changed the comparison")
	}
	variantless := route
	variantless.FamilyVariants = nil
	emptyVariants := variantless
	emptyVariants.FamilyVariants = map[string]string{}
	if !variantless.Equal(emptyVariants) {
		t.Fatal("an absent variant map and an empty one are the same route")
	}
	for name, change := range map[string]func(*Runtime){
		"endpoint":     func(changed *Runtime) { changed.Endpoint = "https://other.test/v1" },
		"protocol":     func(changed *Runtime) { changed.Protocol = ProtocolChat },
		"model":        func(changed *Runtime) { changed.Model = NewModelRef("dmxapi", "gpt-6.2-sol") },
		"family":       func(changed *Runtime) { changed.FamilyID = "gpt-6.2-sol" },
		"window":       func(changed *Runtime) { changed.ContextWindow = 0 },
		"auxiliary":    func(changed *Runtime) { changed.Auxiliary = AuxiliaryModel{} },
		"variants":     func(changed *Runtime) { changed.FamilyVariants = map[string]string{"gpt-6.1-sol": "gpt-6.1-sol-ssvip"} },
		"retry policy": func(changed *Runtime) { changed.RetryPolicy = nil },
	} {
		changed := route
		change(&changed)
		if route.Equal(changed) {
			t.Fatalf("a changed %s left the route equal", name)
		}
	}
}

// Every field of Runtime is either compared by Equal or named here as no part
// of the route. A field added to the type reaches this test with the value that
// fullRoute gives it; the test then fails until it is given a decision.
func TestEveryRuntimeFieldHasADecisionInEqual(t *testing.T) {
	route := fullRoute()
	notRoute := map[string]bool{"Listed": true}
	value := reflect.ValueOf(route)
	for index := range value.NumField() {
		field := value.Type().Field(index)
		if !field.IsExported() {
			continue
		}
		if value.Field(index).IsZero() {
			t.Fatalf("fullRoute leaves %s zero, so Equal's decision about it is untested", field.Name)
		}
		zeroed := route
		reflect.ValueOf(&zeroed).Elem().Field(index).Set(reflect.Zero(field.Type))
		if route.Equal(zeroed) != notRoute[field.Name] {
			t.Fatalf("Equal and this test disagree about whether %s is part of the route", field.Name)
		}
	}
}
