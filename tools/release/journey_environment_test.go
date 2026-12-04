package main

import (
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/secret"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func (j *journeyFixture) setEnvironment(key, value string) {
	j.testing.Helper()
	if strings.HasPrefix(key, "AIGW_TOKEN_") {
		j.sensitiveInputs = append(j.sensitiveInputs, value)
	}
	j.environment = append(environmentWithout(j.environment, key), key+"="+value)
}

func TestJourneyEnvironmentUpdatesPreserveOwnedCredentials(t *testing.T) {
	key := secret.EnvironmentKey("native-system-keyring-probe")
	initial := environmentWith([]string{"PATH=host", key + "=ambient"}, map[string]string{"PATH": "isolated"})
	if !slices.Equal(initial, []string{"PATH=isolated"}) {
		t.Fatalf("initial environment retained ambient credentials: %v", initial)
	}
	journey := &journeyFixture{testing: t, environment: initial}
	journey.setEnvironment(key, "synthetic")
	journey.setEnvironment("PATH", "native-tools")
	journey.setEnvironment("PATH", "native-tools")
	if !slices.Equal(journey.environment, []string{key + "=synthetic", "PATH=native-tools"}) {
		t.Fatalf("environment update changed owned credentials: %v", journey.environment)
	}
}

func TestNativeJourneyEnvironmentLeavesOutParentSessions(t *testing.T) {
	// One variable of each client's parent session, the first the marker that a
	// Claude Code desktop session passed on 2026-12-04, the caller's Hermes home
	// and competing credential, and a neutral variable.
	caller := []string{"CLAUDE_CODE_CHILD_SESSION=1", "CODEX_THREAD_ID=parent", "HERMES_PROFILE=parent",
		"HERMES_HOME=/caller/.hermes", "OPENAI_API_KEY=caller", "LANG=C.UTF-8"}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	environment := nativeJourneyEnvironment(slices.Clone(caller), root, home, filepath.Join(root, "bin"))
	rules := map[string]func([]string) []string{
		"claude": claude.WithoutParentSession, "codex": codex.WithoutParentSession, "hermes": hermes.WithoutParentSession,
	}
	for client, rule := range rules {
		kept := rule(slices.Clone(caller))
		if len(kept) == len(caller) {
			t.Fatalf("the %s rule removes none of %v, so this test no longer covers it", client, caller)
		}
		for _, entry := range caller {
			if !slices.Contains(kept, entry) && slices.Contains(environment, entry) {
				t.Errorf("the journey environment keeps %s, which the %s rule removes", entry, client)
			}
		}
	}
	if slices.ContainsFunc(environment, func(entry string) bool { return strings.HasPrefix(entry, "OPENAI_API_KEY=") }) {
		t.Errorf("the journey environment keeps the caller's OPENAI_API_KEY: %v", environment)
	}
	for _, entry := range []string{"HERMES_HOME=" + filepath.Join(home, ".hermes"), "LANG=C.UTF-8"} {
		if !slices.Contains(environment, entry) {
			t.Errorf("the journey environment lacks %s: %v", entry, environment)
		}
	}
}

func TestJourneyEnvironmentValuesAreAssignable(t *testing.T) {
	environment := []string{"AIGW_TEST_VALUE=a=b", "AIGW_TEST_EMPTY=", "unassigned"}
	values := environmentValues(environment)
	want := map[string]string{"AIGW_TEST_VALUE": "a=b", "AIGW_TEST_EMPTY": ""}
	if !maps.Equal(values, want) {
		t.Fatalf("assignable environment includes an unassigned entry: got=%v want=%v", values, want)
	}
	for key, value := range values {
		t.Setenv(key, value)
		if actual, present := os.LookupEnv(key); !present || actual != value {
			t.Fatalf("native environment replay changed %q", key)
		}
	}
}

func environmentValues(environment []string) map[string]string {
	values := make(map[string]string, len(environment))
	for _, entry := range environment {
		key, value, present := strings.Cut(entry, "=")
		if present {
			values[key] = value
		}
	}
	return values
}

// nativeJourneyEnvironment is the environment with which a native journey runs
// aigw and the clients: the caller's, without every parent session's variables
// (withoutParentSessions) and OPENAI_API_KEY, then the journey's own homes,
// PATH and credential backend, last because the Hermes rule removes
// HERMES_HOME. OPENAI_API_KEY is one of the variables that `aigw check`
// reports as competing with the Token that AIGW gives a client
// (conflictingVariables in internal/cli/check). Claude's rule removes the
// other two, and a repository tool imports no command package (the
// architecture policy's layer floor for tools), so this one is named here.
func nativeJourneyEnvironment(caller []string, root, home, clientBin string) []string {
	return environmentWith(environmentWithout(withoutParentSessions(caller), "OPENAI_API_KEY"), map[string]string{
		"HOME":                home,
		"XDG_CONFIG_HOME":     filepath.Join(root, "config"),
		"XDG_DATA_HOME":       filepath.Join(root, "data"),
		"CODEX_HOME":          filepath.Join(home, ".codex"),
		"CLAUDE_CONFIG_DIR":   filepath.Join(home, ".claude"),
		"HERMES_HOME":         filepath.Join(home, ".hermes"),
		"PATH":                clientBin,
		"AIGW_SECRET_BACKEND": "env",
		"NO_COLOR":            "1",
	})
}

// withoutParentSessions is env without the variables through which a parent
// Claude Code, Codex or Hermes session configures its own client, each by its
// adapter's rule, so that a journey started from inside an agent session
// starts its clients as the product's checks start them.
func withoutParentSessions(env []string) []string {
	return hermes.WithoutParentSession(codex.WithoutParentSession(claude.WithoutParentSession(env)))
}

// environmentWith returns current with replacements set, and without any
// AIGW_TOKEN_ variable of current, so that an environment built from the
// caller's own never carries an ambient Token into a journey. To add
// variables to a journey's environment, which holds its Token, remove them
// with environmentWithout and append them instead.
func environmentWith(current []string, replacements map[string]string) []string {
	result := make([]string, 0, len(current)+len(replacements))
	for _, item := range current {
		key, _, found := strings.Cut(item, "=")
		if _, replaced := replacements[key]; found && (replaced || strings.HasPrefix(key, "AIGW_TOKEN_")) {
			continue
		}
		result = append(result, item)
	}
	for key, value := range replacements {
		result = append(result, key+"="+value)
	}
	return result
}

func environmentWithout(current []string, removed ...string) []string {
	keys := make(map[string]struct{}, len(removed))
	for _, key := range removed {
		keys[key] = struct{}{}
	}
	result := make([]string, 0, len(current))
	for _, item := range current {
		key, _, found := strings.Cut(item, "=")
		if _, remove := keys[key]; found && remove {
			continue
		}
		result = append(result, item)
	}
	return result
}
