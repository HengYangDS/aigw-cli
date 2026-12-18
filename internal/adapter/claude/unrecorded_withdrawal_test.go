package claude

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/terminal"
)

// Settings that still hold AIGW's credential helper without AIGW's record
// cannot be withdrawn: the record alone holds what AIGW replaced. The
// withdrawal refuses, says what stays, names the record to restore, and
// leaves the file as it was. Settings that AIGW never touched stay restored.
func TestAWithdrawalWithoutTheRecordRefusesAndSaysWhatStays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"dark","model":"user-model"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := domain.Runtime{Model: domain.NewModelRef("gateway", "team-model"), ProviderID: "gateway", Endpoint: "https://gateway.test", UpstreamModel: "team-model"}
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path + adapter.StateSuffix); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ReconcileSettings(path, true, domain.Runtime{}, "", runtime.UpstreamModel)
	problem := terminal.ProblemFor(err)
	for _, want := range []string{"apiKeyHelper", "ANTHROPIC_BASE_URL", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_MODEL", "modelOverrides"} {
		if !strings.Contains(problem.Title, want) {
			t.Fatalf("the refusal %q does not name %s", problem.Title, want)
		}
	}
	if !strings.Contains(problem.Fix, "Restore settings.json.aigw-state.json") || !strings.Contains(problem.Fix, "ANTHROPIC_AUTH_TOKEN") {
		t.Fatalf("the fix = %q", problem.Fix)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, before) {
		t.Fatal("the refusal changed the settings")
	}
	untouched := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(untouched, []byte(`{"apiKeyHelper":"my-own-helper"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if receipt, err := ReconcileSettings(untouched, true, domain.Runtime{}, "", ""); err != nil || receipt.Action != SettingsActionAlreadyRestored {
		t.Fatalf("settings that AIGW never touched = %#v, %v", receipt, err)
	}
}

// Without the first record a withdrawal restores no value from an empty
// record: it removes only the entries that AIGW's record of owned settings
// names, and the user's own environment keys and model stay.
func TestAWithdrawalWithoutTheFirstRecordKeepsTheUsersOwnEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark"}`)
	if _, err := ReconcileSettings(path, false, auxiliaryRuntime(), testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path + adapter.StateSuffix); err != nil {
		t.Fatal(err)
	}
	document := readSettingsFile(t, path)
	delete(document, "apiKeyHelper")
	document["model"] = adapter.RawJSON("user-model")
	environment, err := decodeEnvironment(document)
	if err != nil {
		t.Fatal(err)
	}
	environment["ANTHROPIC_AUTH_TOKEN"] = adapter.RawJSON("user-token")
	environment["ANTHROPIC_API_KEY"] = adapter.RawJSON("user-key")
	environment["ANTHROPIC_MODEL"] = adapter.RawJSON("user-model")
	document["env"], err = json.Marshal(environment)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, settingsJSON(t, document), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err != nil {
		t.Fatal(err)
	}
	got := readSettingsFile(t, path)
	if string(got["theme"]) != `"dark"` || string(got["model"]) != `"user-model"` {
		t.Fatalf("the withdrawal without the first record changed the user's settings: %s", settingsJSON(t, got))
	}
	left, err := decodeEnvironment(got)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"ANTHROPIC_AUTH_TOKEN": "user-token", "ANTHROPIC_API_KEY": "user-key", "ANTHROPIC_MODEL": "user-model"} {
		if string(left[key]) != `"`+want+`"` {
			t.Fatalf("the withdrawal removed or changed the user's %s: %s", key, settingsJSON(t, got))
		}
	}
	if _, present := left[auxiliaryModelVariable]; present {
		t.Fatalf("the withdrawal kept the owned %s: %s", auxiliaryModelVariable, settingsJSON(t, got))
	}
}

// A withdrawal with an incomplete origin snapshot in Claude Code's state
// record refuses before it changes a file: the user's model, helper and
// ANTHROPIC_* variables stay as the file holds them.
func TestWithdrawalRefusesAnIncompleteClaudeSettingsState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark","model":"user-model","env":{"ANTHROPIC_BASE_URL":"https://user.test","ANTHROPIC_MODEL":"user-model"}}`)
	runtime := domain.Runtime{Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://gateway.test", UpstreamModel: "team"}
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	statePath := path + adapter.StateSuffix
	var record settingsDocument
	if err := json.Unmarshal(readFileBytes(t, statePath), &record); err != nil {
		t.Fatal(err)
	}
	var original map[string]json.RawMessage
	if err := json.Unmarshal(record["original"], &original); err != nil {
		t.Fatal(err)
	}
	delete(original, "model")
	record["original"], _ = json.Marshal(original)
	writeSettings(t, statePath, string(settingsJSON(t, record)))
	// The user's own settings, as if restored by hand, stay untouched.
	userSettings := `{"model":"user-model","apiKeyHelper":"user-helper","env":{"ANTHROPIC_BASE_URL":"https://user.test","ANTHROPIC_AUTH_TOKEN":"user-token","ANTHROPIC_API_KEY":"user-key","ANTHROPIC_MODEL":"user-model"}}`
	writeSettings(t, path, userSettings)
	_, err := ReconcileSettings(path, true, domain.Runtime{}, "", runtime.UpstreamModel)
	if err == nil || !strings.Contains(err.Error(), "incomplete original snapshot: model") {
		t.Fatalf("withdrawal = %v, want a refusal naming the missing field", err)
	}
	if got := readFileBytes(t, path); string(got) != userSettings {
		t.Fatalf("the refusal changed the settings to %s", got)
	}
}
