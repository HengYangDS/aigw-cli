package adapters

import (
	"fmt"
	"strings"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/domain"
)

func ClaudePlan(executable string, args, currentEnv []string, profile domain.Profile, token string) (ProcessPlan, error) {
	if executable == "" {
		return ProcessPlan{}, fmt.Errorf("Claude executable is not configured")
	}
	if token == "" {
		return ProcessPlan{}, fmt.Errorf("profile %q has no token", profile.ID)
	}
	endpoint, err := profile.EndpointFor(domain.ClientClaude)
	if err != nil {
		return ProcessPlan{}, err
	}
	env := removeEnvironment(currentEnv, "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "ANTHROPIC_MODEL", "AIGW_ACCOUNT", "AIGW_PROFILE")
	env = append(env,
		"ANTHROPIC_AUTH_TOKEN="+token,
		"ANTHROPIC_BASE_URL="+endpoint,
		"AIGW_ACCOUNT="+profile.Account,
		"AIGW_PROFILE="+profile.ID,
	)
	if model := profile.ModelFor(domain.ClientClaude); model != "" {
		env = append(env, "ANTHROPIC_MODEL="+model)
	}
	return ProcessPlan{Executable: executable, Args: append([]string(nil), args...), Env: env, Replace: true}, nil
}

func removeEnvironment(env []string, keys ...string) []string {
	remove := map[string]bool{}
	for _, key := range keys {
		remove[key] = true
	}
	out := make([]string, 0, len(env))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if !remove[key] {
			out = append(out, entry)
		}
	}
	return out
}
