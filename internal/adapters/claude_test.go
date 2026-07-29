package adapters_test

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/adapters"
	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/domain"
)

func TestClaudePlanInjectsOnlyProcessLocalAnthropicVariables(t *testing.T) {
	runtime := domain.Runtime{ProfileID: "dmx", AccountID: "dmx", Endpoint: "https://example.test"}
	plan, err := adapters.ClaudePlan("/usr/local/bin/claude-real", []string{"--version"}, []string{
		"PATH=/usr/bin", "ANTHROPIC_API_KEY=stale", "ANTHROPIC_AUTH_TOKEN=stale", "ANTHROPIC_BASE_URL=stale",
		"AIGW_TOKEN_AIHUBMIX=unrelated", "AIGW_TOKEN_DMXAPI=unrelated",
	}, runtime, "fresh-secret")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Executable != "/usr/local/bin/claude-real" || len(plan.Args) != 1 {
		t.Fatalf("plan = %#v", plan)
	}
	if !plan.Replace {
		t.Fatal("Claude launch must replace the AIGW process")
	}
	env := envMap(plan.Env)
	if env["ANTHROPIC_AUTH_TOKEN"] != "fresh-secret" || env["ANTHROPIC_BASE_URL"] != "https://example.test" {
		t.Fatalf("env = %#v", env)
	}
	if _, ok := env["ANTHROPIC_API_KEY"]; ok {
		t.Fatal("stale ANTHROPIC_API_KEY survived")
	}
	if _, ok := env["AIGW_TOKEN_AIHUBMIX"]; ok {
		t.Fatal("unrelated AIHubMix Token survived")
	}
	if _, ok := env["AIGW_TOKEN_DMXAPI"]; ok {
		t.Fatal("unrelated DMXAPI Token survived")
	}
	if env["AIGW_PROFILE"] != "dmx" {
		t.Fatalf("AIGW_PROFILE = %q", env["AIGW_PROFILE"])
	}
}

func envMap(values []string) map[string]string {
	out := map[string]string{}
	for _, value := range values {
		for i := 0; i < len(value); i++ {
			if value[i] == '=' {
				out[value[:i]] = value[i+1:]
				break
			}
		}
	}
	return out
}

func TestClaudePlanProjectsModelWhenConfigured(t *testing.T) {
	runtime := domain.Runtime{ProfileID: "claude-opus", AccountID: "dmx", Endpoint: "https://example.test", Model: "claude-opus"}
	plan, err := adapters.ClaudePlan("/bin/claude", nil, []string{"ANTHROPIC_MODEL=old"}, runtime, "token")
	if err != nil {
		t.Fatal(err)
	}
	env := envMap(plan.Env)
	if env["ANTHROPIC_MODEL"] != "claude-opus" || env["AIGW_ACCOUNT"] != "dmx" {
		t.Fatalf("env = %#v", env)
	}
}

func TestClaudePlanErrors(t *testing.T) {
	cases := []struct {
		name       string
		executable string
		runtime    domain.Runtime
		token      string
		wantErr    string
	}{
		{"missing executable", "", domain.Runtime{}, "tok", "Claude executable is not configured"},
		{"missing token", "bin", domain.Runtime{ProfileID: "p"}, "", "profile \"p\" has no token"},
		{"missing endpoint", "bin", domain.Runtime{ProfileID: "p"}, "tok", "profile \"p\" has no Claude endpoint"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := adapters.ClaudePlan(c.executable, nil, nil, c.runtime, c.token)
			if err == nil || err.Error() != c.wantErr {
				t.Fatalf("got err = %v, want %q", err, c.wantErr)
			}
		})
	}
}
