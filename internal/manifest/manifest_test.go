package manifest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/domain"
	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/manifest"
)

func TestRepositoryTeamManifestMatchesCurrentProfileMatrix(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "team", "team-profiles.toml"))
	if err != nil {
		t.Fatal(err)
	}
	team, err := manifest.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if team.Version != 3 {
		t.Fatalf("team manifest version = %d, want 3", team.Version)
	}
	if team.RecommendedDefault != "dmxapi-gpt-5.6-terra" {
		t.Fatalf("recommended default = %q", team.RecommendedDefault)
	}
	if len(team.RecommendedRoutes) != 1 || team.RecommendedRoutes[domain.ClientClaude] != "dmxapi-claude-opus-5" {
		t.Fatalf("recommended routes = %#v", team.RecommendedRoutes)
	}
	if len(team.Accounts) != 3 || len(team.Profiles) != 27 {
		t.Fatalf("example matrix has %d Accounts and %d profiles, want 3 and 27", len(team.Accounts), len(team.Profiles))
	}
	if got := team.Accounts["aihubmix"].Endpoints; got.OpenAIResponses != "http://127.0.0.1:8791/aihubmix/v1" || got.Anthropic != "https://aihubmix.com" {
		t.Fatalf("AIHubMix endpoints = %#v", got)
	}
	dmxapi := team.Accounts["dmxapi"]
	if dmxapi.Endpoints.OpenAIResponses != "http://127.0.0.1:8791/dmxapi/v1" || dmxapi.Endpoints.Anthropic != "https://www.dmxapi.cn" {
		t.Fatalf("DMXAPI endpoints = %#v", dmxapi.Endpoints)
	}
	if dmxapi.AccountProbe == nil || dmxapi.AccountProbe.Kind != "dmxapi" || dmxapi.AccountProbe.BaseURL != "https://www.dmxapi.cn" {
		t.Fatalf("DMXAPI account probe = %#v", dmxapi.AccountProbe)
	}
	ucloud, ok := team.Accounts["ucloud"]
	if !ok {
		t.Fatal("team manifest lacks UCloud account")
	}
	if ucloud.Label != "UCloud" || ucloud.Endpoints.OpenAIResponses != "http://127.0.0.1:8791/ucloud/v1" || ucloud.Endpoints.Anthropic != "https://api.modelverse.cn" {
		t.Fatalf("UCloud account = %#v", ucloud)
	}
	if ucloud.CodexResponsesStorage != domain.CodexResponsesStorageRequired {
		t.Fatalf("UCloud Codex Responses storage = %q, want %q", ucloud.CodexResponsesStorage, domain.CodexResponsesStorageRequired)
	}

	want := map[string]struct{ client, model string }{
		"aihubmix-claude-fable-5":      {domain.ClientClaude, "claude-fable-5"},
		"aihubmix-claude-opus-5":       {domain.ClientClaude, "claude-opus-5"},
		"aihubmix-claude-sonnet-5":     {domain.ClientClaude, "claude-sonnet-5"},
		"aihubmix-gpt-5.6-luna":        {domain.ClientCodex, "gpt-5.6-luna"},
		"aihubmix-gpt-5.6-sol":         {domain.ClientCodex, "gpt-5.6-sol"},
		"aihubmix-gpt-5.6-terra":       {domain.ClientCodex, "gpt-5.6-terra"},
		"dmxapi-claude-fable-5":        {domain.ClientClaude, "claude-fable-5"},
		"dmxapi-claude-fable-5-cc":     {domain.ClientClaude, "claude-fable-5-cc"},
		"dmxapi-claude-fable-5-ssvip":  {domain.ClientClaude, "claude-fable-5-ssvip"},
		"dmxapi-claude-opus-5":         {domain.ClientClaude, "claude-opus-5"},
		"dmxapi-claude-opus-5-cc":      {domain.ClientClaude, "claude-opus-5-cc"},
		"dmxapi-claude-opus-5-ssvip":   {domain.ClientClaude, "claude-opus-5-ssvip"},
		"dmxapi-claude-sonnet-5":       {domain.ClientClaude, "claude-sonnet-5"},
		"dmxapi-claude-sonnet-5-cc":    {domain.ClientClaude, "claude-sonnet-5-cc"},
		"dmxapi-claude-sonnet-5-ssvip": {domain.ClientClaude, "claude-sonnet-5-ssvip"},
		"dmxapi-gpt-5.6-luna":          {domain.ClientCodex, "gpt-5.6-luna"},
		"dmxapi-gpt-5.6-luna-ssvip":    {domain.ClientCodex, "gpt-5.6-luna-ssvip"},
		"dmxapi-gpt-5.6-sol":           {domain.ClientCodex, "gpt-5.6-sol"},
		"dmxapi-gpt-5.6-sol-ssvip":     {domain.ClientCodex, "gpt-5.6-sol-ssvip"},
		"dmxapi-gpt-5.6-terra":         {domain.ClientCodex, "gpt-5.6-terra"},
		"dmxapi-gpt-5.6-terra-ssvip":   {domain.ClientCodex, "gpt-5.6-terra-ssvip"},
		"ucloud-claude-fable-5":        {domain.ClientClaude, "claude-fable-5"},
		"ucloud-claude-opus-5":         {domain.ClientClaude, "claude-opus-5"},
		"ucloud-claude-sonnet-5":       {domain.ClientClaude, "claude-sonnet-5"},
		"ucloud-gpt-5.6-luna":          {domain.ClientCodex, "gpt-5.6-luna"},
		"ucloud-gpt-5.6-sol":           {domain.ClientCodex, "gpt-5.6-sol"},
		"ucloud-gpt-5.6-terra":         {domain.ClientCodex, "gpt-5.6-terra"},
	}
	for name, expected := range want {
		profile, ok := team.Profiles[name]
		if !ok {
			t.Errorf("missing profile %q", name)
			continue
		}
		if profile.Client != expected.client || profile.Models[expected.client] != expected.model {
			t.Errorf("profile %q = client %q model %q, want %q and %q", name, profile.Client, profile.Models[expected.client], expected.client, expected.model)
		}
	}
	for name, profile := range team.Profiles {
		if strings.HasSuffix(name, "-cdx") {
			t.Errorf("retired Codex alias remains in deployment manifest: %q", name)
		}
		if strings.HasSuffix(profile.Models[domain.ClientCodex], "-cdx") {
			t.Errorf("retired Codex model alias remains in deployment manifest profile %q", name)
		}
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected profile %q", name)
		}
	}
	ucloudLabels := map[string]string{
		"ucloud-claude-fable-5":  "UCloud · Claude Fable 5",
		"ucloud-claude-opus-5":   "UCloud · Claude Opus 5",
		"ucloud-claude-sonnet-5": "UCloud · Claude Sonnet 5",
		"ucloud-gpt-5.6-luna":    "UCloud · GPT-5.6 Luna",
		"ucloud-gpt-5.6-sol":     "UCloud · GPT-5.6 Sol",
		"ucloud-gpt-5.6-terra":   "UCloud · GPT-5.6 Terra",
	}
	for name, label := range ucloudLabels {
		profile := team.Profiles[name]
		if profile.Account != "ucloud" || profile.Label != label {
			t.Errorf("UCloud profile %q = account %q label %q", name, profile.Account, profile.Label)
		}
	}
}

func TestExampleTeamManifestIsProviderNeutralVersionThree(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "team-profiles.toml"))
	if err != nil {
		t.Fatal(err)
	}
	team, err := manifest.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if team.Version != 3 || len(team.Accounts) != 1 || len(team.Profiles) != 4 {
		t.Fatalf("neutral example = version %d, %d Accounts, %d profiles", team.Version, len(team.Accounts), len(team.Profiles))
	}
	if _, ok := team.Profiles["claude-opus-5"]; !ok {
		t.Fatal("neutral example lacks Claude Opus 5")
	}
	for name := range team.Profiles {
		if strings.Contains(name, "4-8") {
			t.Fatalf("neutral example retains obsolete profile %q", name)
		}
	}
}

func TestCodexResponsesStorageRequirementRoundTripsThroughTeamManifest(t *testing.T) {
	raw := []byte(`version = 3
recommended_default = "team-codex"

[accounts.team]
label = "Team"
codex_responses_storage = "required"

[accounts.team.endpoints]
openai_responses = "https://team.test/v1"

[profiles.team-codex]
label = "Team Codex"
account = "team"
client = "codex"

[profiles.team-codex.models]
codex = "gpt-test"
`)
	team, err := manifest.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := manifest.Merge(domain.NewConfig(), team)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := manifest.Export(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(exported), `codex_responses_storage = 'required'`) {
		t.Fatalf("exported manifest lost Codex Responses storage requirement:\n%s", exported)
	}
}

func TestRecommendedRoutesAreValidatedExportedAndDoNotOverridePersonalChoices(t *testing.T) {
	raw := []byte(`version = 3
recommended_default = "team-codex"
[recommended_routes]
claude = "team-claude"
codex = "team-codex"

[accounts.team]
label = "Team"
[accounts.team.endpoints]
openai_responses = "https://team.test/v1"
anthropic = "https://team.test"

[profiles.team-claude]
label = "Team Claude"
account = "team"
client = "claude"
[profiles.team-claude.models]
claude = "claude-test"

[profiles.team-codex]
label = "Team Codex"
account = "team"
client = "codex"
[profiles.team-codex.models]
codex = "gpt-test"
`)
	team, err := manifest.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := manifest.Merge(domain.NewConfig(), team)
	if err != nil {
		t.Fatal(err)
	}
	if got.Routes.Overrides[domain.ClientClaude] != "team-claude" || got.Routes.Overrides[domain.ClientCodex] != "team-codex" {
		t.Fatalf("recommended routes not applied: %#v", got.Routes)
	}

	got.Accounts["personal"] = domain.Account{Label: "Personal", Endpoints: domain.Endpoints{Anthropic: "https://personal.test"}}
	got.Profiles["personal-claude"] = domain.Profile{Label: "Personal Claude", Account: "personal", Client: domain.ClientClaude, Models: domain.Models{domain.ClientClaude: "personal-model"}}
	got.Routes.Overrides[domain.ClientClaude] = "personal-claude"
	merged, err := manifest.Merge(got, team)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Routes.Overrides[domain.ClientClaude] != "personal-claude" || merged.Routes.Overrides[domain.ClientCodex] != "team-codex" {
		t.Fatalf("merge replaced a personal route: %#v", merged.Routes)
	}

	exported, err := manifest.Export(merged)
	if err != nil {
		t.Fatal(err)
	}
	exportedTeam, err := manifest.Parse(exported)
	if err != nil {
		t.Fatal(err)
	}
	if exportedTeam.RecommendedRoutes[domain.ClientClaude] != "personal-claude" || exportedTeam.RecommendedRoutes[domain.ClientCodex] != "team-codex" {
		t.Fatalf("exported routes = %#v", exportedTeam.RecommendedRoutes)
	}
}

func TestParseRejectsIncompatibleRecommendedRoute(t *testing.T) {
	raw := []byte(`version = 3
recommended_default = "codex"
[recommended_routes]
claude = "codex"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
openai_responses = "https://team.test/v1"
[profiles.codex]
label = "Codex"
account = "team"
client = "codex"
[profiles.codex.models]
codex = "gpt-test"
`)
	if _, err := manifest.Parse(raw); err == nil {
		t.Fatal("incompatible recommended route was accepted")
	}
}

func TestVersionTwoRejectsRecommendedRoutesButRemainsSupportedWithoutThem(t *testing.T) {
	legacy := `version = 2
recommended_default = "claude"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
[profiles.claude]
label = "Claude"
account = "team"
client = "claude"
[profiles.claude.models]
claude = "claude-test"
`
	if _, err := manifest.Parse([]byte(legacy)); err != nil {
		t.Fatalf("legacy v2 manifest was rejected: %v", err)
	}
	withRoutes := strings.Replace(legacy, "[accounts.team]", "[recommended_routes]\nclaude = \"claude\"\n[accounts.team]", 1)
	if _, err := manifest.Parse([]byte(withRoutes)); err == nil || !strings.Contains(err.Error(), "version 3") {
		t.Fatalf("v2 recommended_routes error = %v", err)
	}
	withEmptyRoutes := strings.Replace(legacy, "[accounts.team]", "[recommended_routes]\n[accounts.team]", 1)
	if _, err := manifest.Parse([]byte(withEmptyRoutes)); err == nil || !strings.Contains(err.Error(), "version 3") {
		t.Fatalf("v2 empty recommended_routes error = %v", err)
	}
}

func TestExportRejectsRouteThatCannotBeParsedBack(t *testing.T) {
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Team", Endpoints: domain.Endpoints{OpenAIResponses: "https://team.test/v1", Anthropic: "https://team.test"}}
	cfg.Profiles["codex"] = domain.Profile{Label: "Codex", Account: "team", Client: domain.ClientCodex, Models: domain.Models{domain.ClientCodex: "gpt-test"}}
	cfg.Routes.Default = "codex"
	cfg.Routes.Overrides[domain.ClientClaude] = "codex"

	if _, err := manifest.Export(cfg); err == nil {
		t.Fatal("export accepted a client-incompatible route")
	}
}

func TestParseTeamManifestAndMergePreservesPersonalState(t *testing.T) {
	raw := []byte(`version = 2
recommended_default = "team"

[accounts.team]
label = "Team Gateway"

[accounts.team.endpoints]
openai_responses = "https://gateway.test/v1"
anthropic = "https://gateway.test"

[profiles.team]
label = "Team Gateway"
account = "team"
`)
	m, err := manifest.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Adapters[domain.ClientClaude] = domain.AdapterConfig{Enabled: true, Executable: "/personal/claude"}
	cfg.Routes.Overrides[domain.ClientClaude] = "personal"
	cfg.Accounts["personal"] = domain.Account{Label: "Personal", Endpoints: domain.Endpoints{Anthropic: "https://personal.test"}}
	cfg.Profiles["personal"] = domain.Profile{Label: "Personal", Account: "personal"}
	cfg.Routes.Default = "personal"
	got, err := manifest.Merge(cfg, m)
	if err != nil {
		t.Fatal(err)
	}
	if got.Routes.Default != "personal" || got.Routes.Overrides[domain.ClientClaude] != "personal" {
		t.Fatalf("personal routes changed: %#v", got.Routes)
	}
	if got.Adapters[domain.ClientClaude].Executable != "/personal/claude" {
		t.Fatalf("personal adapter changed: %#v", got.Adapters)
	}
	if got.Profiles["team"].Label != "Team Gateway" {
		t.Fatalf("team profile missing: %#v", got.Profiles)
	}
}

func TestMergeRejectsConflictingExistingAccountWithoutMutatingLocalConfig(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "team-profile"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
anthropic = "https://team.example.test"

[profiles.team-profile]
label = "Team Profile"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Personal Gateway", Endpoints: domain.Endpoints{Anthropic: "https://personal.example.test"}}
	cfg.Profiles["local"] = domain.Profile{Label: "Local", Account: "team"}
	cfg.Routes.Default = "local"

	_, err = manifest.Merge(cfg, team)
	if err == nil || !strings.Contains(err.Error(), `account "team" conflicts`) {
		t.Fatalf("merge error = %v", err)
	}
	if got := cfg.Accounts["team"].Endpoints.Anthropic; got != "https://personal.example.test" {
		t.Fatalf("conflicting merge mutated existing endpoint: %q", got)
	}
	if _, exists := cfg.Profiles["team-profile"]; exists {
		t.Fatalf("conflicting merge partially imported profile: %#v", cfg.Profiles)
	}
}

func TestMergeRejectsConflictingExistingProfileWithoutMutatingLocalConfig(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "shared"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
openai_responses = "https://team.example.test/v1"

[profiles.shared]
label = "Team Model"
account = "team"
client = "codex"
[profiles.shared.models]
codex = "team-model"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Team Gateway", Endpoints: domain.Endpoints{OpenAIResponses: "https://team.example.test/v1"}}
	cfg.Profiles["shared"] = domain.Profile{Label: "Personal Model", Account: "team", Client: domain.ClientCodex, Models: domain.Models{domain.ClientCodex: "personal-model"}}
	cfg.Routes.Default = "shared"

	_, err = manifest.Merge(cfg, team)
	if err == nil || !strings.Contains(err.Error(), `profile "shared" conflicts`) {
		t.Fatalf("merge error = %v", err)
	}
	if got := cfg.Profiles["shared"].Models[domain.ClientCodex]; got != "personal-model" {
		t.Fatalf("conflicting merge mutated active profile model: %q", got)
	}
}

func TestMergeAcceptsEquivalentExistingIdentityWithoutReplacingLocalState(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "shared"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
anthropic = "https://team.example.test"

[profiles.shared]
label = "Team Profile"
purpose = "Default agent"
account = "team"
client = "claude"
[profiles.shared.models]
claude = "claude-team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Team Gateway", Endpoints: domain.Endpoints{Anthropic: "https://team.example.test/"}}
	cfg.Profiles["shared"] = domain.Profile{Label: "Team Profile", Purpose: "Default agent", Account: "team", Client: domain.ClientClaude, Models: domain.Models{domain.ClientClaude: "claude-team"}}
	cfg.Routes.Default = "shared"

	got, err := manifest.Merge(cfg, team)
	if err != nil {
		t.Fatal(err)
	}
	if got.Routes.Default != "shared" || got.Profiles["shared"].Models[domain.ClientClaude] != "claude-team" {
		t.Fatalf("equivalent merge = %#v", got)
	}
	if got.Accounts["team"].Endpoints.Anthropic != "https://team.example.test/" {
		t.Fatalf("idempotent import should preserve local canonical representation: %#v", got.Accounts["team"])
	}
}

func TestMergeWithOptionsReplacesOnlyExplicitConflictingIdentity(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "shared"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
openai_responses = "https://team.example.test/v1"

[profiles.shared]
label = "Team Model"
account = "team"
client = "codex"
[profiles.shared.models]
codex = "team-model"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Personal Gateway", Endpoints: domain.Endpoints{OpenAIResponses: "https://personal.example.test/v1"}}
	cfg.Profiles["shared"] = domain.Profile{Label: "Personal Model", Account: "team", Client: domain.ClientCodex, Models: domain.Models{domain.ClientCodex: "personal-model"}}
	cfg.Routes.Default = "shared"

	got, err := manifest.MergeWithOptions(cfg, team, manifest.MergeOptions{
		ReplaceAccounts: map[string]bool{"team": true},
		ReplaceProfiles: map[string]bool{"shared": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Accounts["team"].Endpoints.OpenAIResponses != "https://team.example.test/v1" {
		t.Fatalf("account replacement = %#v", got.Accounts["team"])
	}
	if got.Profiles["shared"].Models[domain.ClientCodex] != "team-model" {
		t.Fatalf("profile replacement = %#v", got.Profiles["shared"])
	}
}

func TestMergeWithOptionsRejectsUnusedReplacementSelectors(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "team-profile"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
anthropic = "https://team.example.test"

[profiles.team-profile]
label = "Team Profile"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["local"] = domain.Account{Label: "Local", Endpoints: domain.Endpoints{Anthropic: "https://local.example.test"}}
	cfg.Profiles["local"] = domain.Profile{Label: "Local", Account: "local"}
	cfg.Routes.Default = "local"

	_, err = manifest.MergeWithOptions(cfg, team, manifest.MergeOptions{ReplaceAccounts: map[string]bool{"missing": true}})
	if err == nil || !strings.Contains(err.Error(), `--replace-account "missing"`) {
		t.Fatalf("unused account replacement error = %v", err)
	}
	_, err = manifest.MergeWithOptions(cfg, team, manifest.MergeOptions{ReplaceProfiles: map[string]bool{"missing": true}})
	if err == nil || !strings.Contains(err.Error(), `--replace-profile "missing"`) {
		t.Fatalf("unused profile replacement error = %v", err)
	}
}

func TestMergeWithOptionsDoesNotNormalizeOrMutateRejectedInput(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "team"

[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
anthropic = "https://team.example.test"

[profiles.team]
label = "Team"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.Config{
		Version: domain.ConfigVersion,
		Accounts: map[string]domain.Account{
			"team": {Label: "Personal Gateway", Endpoints: domain.Endpoints{Anthropic: "https://personal.example.test"}},
		},
		Profiles: map[string]domain.Profile{
			"local": {Label: "Local", Account: "team"},
		},
		Routes: domain.Routes{Default: "local"},
	}

	_, err = manifest.MergeWithOptions(cfg, team, manifest.MergeOptions{})
	if err == nil {
		t.Fatal("expected conflict")
	}
	if cfg.Routes.Overrides != nil || cfg.Adapters != nil {
		t.Fatalf("rejected merge normalized caller-owned config: %#v", cfg)
	}
}

func TestParseRejectsCredentialShapedFields(t *testing.T) {
	for _, key := range []string{"token", "api_key", "password", "auth_header", "client_secret"} {
		raw := []byte("version = 2\nrecommended_default = \"team\"\n" + key + " = \"must-not-exist\"\n")
		_, err := manifest.Parse(raw)
		if err == nil || !strings.Contains(err.Error(), "credential") {
			t.Errorf("key %s: error = %v", key, err)
		}
	}
}

func TestParseRejectsNonCanonicalSchemaVersion(t *testing.T) {
	oldSchema := []byte(`version = 1
recommended_default = "team"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://gateway.test"
[profiles.team]
label = "Team"
purpose = "Default agent"
account = "team"
`)
	if _, err := manifest.Parse(oldSchema); err == nil || !strings.Contains(err.Error(), "unsupported team manifest version 1") {
		t.Fatalf("version 1 parse error = %v", err)
	}
	current := []byte(strings.Replace(string(oldSchema), "version = 1", "version = 2", 1))
	parsed, err := manifest.Parse(current)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Version != domain.ConfigVersion || parsed.Profiles["team"].Purpose != "Default agent" {
		t.Fatalf("parsed manifest = %#v", parsed)
	}
}

func TestMergeRejectsNonCanonicalLocalSchemaVersion(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "team"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://gateway.test"
[profiles.team]
label = "Team"
purpose = "Default agent"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Version = 1
	cfg.Accounts["local"] = domain.Account{Label: "Local", Endpoints: domain.Endpoints{Anthropic: "https://local.test"}}
	cfg.Profiles["local"] = domain.Profile{Label: "Local", Account: "local"}
	cfg.Routes.Default = "local"
	if _, err := manifest.Merge(cfg, team); err == nil || !strings.Contains(err.Error(), "unsupported config version 1") {
		t.Fatalf("merge error = %v", err)
	}
}

func TestParseRejectsProfileOwnedEndpointResidue(t *testing.T) {
	raw := []byte(`version = 2
recommended_default = "team"

[profiles.team]
label = "Team Gateway"
account = "team"

[profiles.team.endpoints]
openai_responses = "https://gateway.test/v1"
`)
	if _, err := manifest.Parse(raw); err == nil {
		t.Fatalf("legacy Profile endpoint error = %v", err)
	}
}

func TestParseRejectsMalformedTOML(t *testing.T) {
	if _, err := manifest.Parse([]byte("version = [1, 2\n")); err == nil || !strings.Contains(err.Error(), "parse team manifest") {
		t.Fatalf("malformed TOML error = %v", err)
	}
}

func TestParseRejectsManifestWithoutAnyProfile(t *testing.T) {
	raw := []byte(`version = 3
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "at least one profile") {
		t.Fatalf("no-profile error = %v", err)
	}
}

func TestParseRejectsUnknownRecommendedDefault(t *testing.T) {
	raw := []byte(`version = 3
recommended_default = "missing"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
[profiles.team]
label = "Team"
account = "team"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "recommended default references unknown profile") {
		t.Fatalf("unknown recommended default error = %v", err)
	}
}

func TestParseInitializesMissingAccountsAndDefaultsToFirstProfile(t *testing.T) {
	raw := []byte(`version = 3
[profiles.solo]
label = "Solo"
account = "missing"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "invalid team manifest") {
		t.Fatalf("account-less manifest error = %v", err)
	}
}

func TestParseRejectsRecommendedRouteWithUnsupportedClient(t *testing.T) {
	raw := []byte(`version = 3
[recommended_routes]
gemini = "team"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
[profiles.team]
label = "Team"
account = "team"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "unsupported client") {
		t.Fatalf("unsupported recommended route client error = %v", err)
	}
}

func TestParseRejectsRecommendedRouteReferencingUnknownProfile(t *testing.T) {
	raw := []byte(`version = 3
[recommended_routes]
claude = "missing"
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
[profiles.team]
label = "Team"
account = "team"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "references unknown profile") {
		t.Fatalf("unknown recommended route profile error = %v", err)
	}
}

func TestParseRejectsDeeplyNestedCredentialShapedFields(t *testing.T) {
	raw := []byte(`version = 3
[wrapper]
password = "leak"
[[entries]]
token = "leak"
`)
	if _, err := manifest.Parse(raw); err == nil || !strings.Contains(err.Error(), "credential") {
		t.Fatalf("nested credential field error = %v", err)
	}
}

func TestMergeWithOptionsRejectsNonCanonicalTeamManifestVersion(t *testing.T) {
	team := manifest.Manifest{Version: 99, Profiles: map[string]domain.Profile{"team": {Label: "Team", Account: "team"}}}
	if _, err := manifest.MergeWithOptions(domain.NewConfig(), team, manifest.MergeOptions{}); err == nil || !strings.Contains(err.Error(), "unsupported team manifest version 99") {
		t.Fatalf("unsupported manifest version error = %v", err)
	}
}

func TestMergeDefaultsToFirstTeamProfileWhenNeitherSideChoosesADefault(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 3
[accounts.team]
label = "Team"
[accounts.team.endpoints]
anthropic = "https://team.test"
[profiles.solo]
label = "Solo"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := manifest.Merge(domain.NewConfig(), team)
	if err != nil {
		t.Fatal(err)
	}
	if got.Routes.Default != "solo" {
		t.Fatalf("merged default = %q, want the only team profile", got.Routes.Default)
	}
}

func TestMergeRejectsConflictingModelOverrideWithOtherwiseIdenticalProfile(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "shared"
[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
openai_responses = "https://team.example.test/v1"
[profiles.shared]
label = "Team Profile"
account = "team"
client = "codex"
[profiles.shared.models]
codex = "team-model"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Team Gateway", Endpoints: domain.Endpoints{OpenAIResponses: "https://team.example.test/v1"}}
	cfg.Profiles["shared"] = domain.Profile{Label: "Team Profile", Account: "team", Client: domain.ClientCodex, Models: domain.Models{domain.ClientCodex: "personal-model"}}
	cfg.Routes.Default = "shared"

	if _, err := manifest.Merge(cfg, team); err == nil || !strings.Contains(err.Error(), `profile "shared" conflicts`) {
		t.Fatalf("model-only conflict error = %v", err)
	}
}

func TestMergeTreatsIdenticalAccountProbesAsEquivalent(t *testing.T) {
	team, err := manifest.Parse([]byte(`version = 2
recommended_default = "team"
[accounts.team]
label = "Team Gateway"
[accounts.team.endpoints]
anthropic = "https://team.example.test"
[accounts.team.account_probe]
kind = "dmxapi"
base_url = "https://team.example.test/probe"
[profiles.team]
label = "Team"
account = "team"
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{
		Label:        "Team Gateway",
		Endpoints:    domain.Endpoints{Anthropic: "https://team.example.test"},
		AccountProbe: &domain.AccountProbe{Kind: "dmxapi", BaseURL: "https://team.example.test/probe/"},
	}
	cfg.Profiles["local"] = domain.Profile{Label: "Local", Account: "team"}
	cfg.Routes.Default = "local"

	got, err := manifest.Merge(cfg, team)
	if err != nil {
		t.Fatalf("equivalent account probes must not conflict: %v", err)
	}
	if got.Accounts["team"].AccountProbe.Kind != "dmxapi" {
		t.Fatalf("merged account probe = %#v", got.Accounts["team"].AccountProbe)
	}
}

func TestExportRejectsInvalidConfiguration(t *testing.T) {
	if _, err := manifest.Export(domain.Config{}); err == nil {
		t.Fatal("export accepted an invalid configuration")
	}
}

func TestExportOmitsSecretsAndAdaptersAndPublishesRouteRecommendations(t *testing.T) {
	cfg := domain.NewConfig()
	cfg.Accounts["team"] = domain.Account{Label: "Team", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Profiles["team"] = domain.Profile{Label: "Team", Account: "team"}
	cfg.Routes.Default = "team"
	cfg.Routes.Overrides[domain.ClientClaude] = "team"
	cfg.Adapters[domain.ClientClaude] = domain.AdapterConfig{Enabled: true, Executable: "/personal/claude"}
	data, err := manifest.Export(cfg)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, forbidden := range []string{"adapters", "overrides", "/personal/claude", "token", "secret"} {
		if strings.Contains(strings.ToLower(text), forbidden) {
			t.Fatalf("export contains %q:\n%s", forbidden, text)
		}
	}
	if !strings.Contains(text, `recommended_default = 'team'`) && !strings.Contains(text, `recommended_default = "team"`) {
		t.Fatalf("export lacks recommended default:\n%s", text)
	}
	if !strings.Contains(text, "version = 3") || !strings.Contains(text, "recommended_routes") || !strings.Contains(text, "claude") {
		t.Fatalf("new config export must use manifest v3 with route recommendations:\n%s", text)
	}
}
