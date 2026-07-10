package adapters_test

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/adapters"
	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/domain"
)

func TestClaudePlanInjectsOnlyProcessLocalAnthropicVariables(t *testing.T) {
	profile := domain.Profile{ID: "dmx", Endpoints: domain.Endpoints{Anthropic: "https://example.test/"}}
	plan, err := adapters.ClaudePlan("/usr/local/bin/claude-real", []string{"--version"}, []string{
		"PATH=/usr/bin", "ANTHROPIC_API_KEY=stale", "ANTHROPIC_AUTH_TOKEN=stale", "ANTHROPIC_BASE_URL=stale",
	}, profile, "fresh-secret")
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
	profile := domain.Profile{ID: "claude-opus", Account: "dmx", Endpoints: domain.Endpoints{Anthropic: "https://example.test/"}, Models: domain.Models{Claude: "claude-opus"}}
	plan, err := adapters.ClaudePlan("/bin/claude", nil, []string{"ANTHROPIC_MODEL=old"}, profile, "token")
	if err != nil {
		t.Fatal(err)
	}
	env := envMap(plan.Env)
	if env["ANTHROPIC_MODEL"] != "claude-opus" || env["AIGW_ACCOUNT"] != "dmx" {
		t.Fatalf("env = %#v", env)
	}
}
