package hermes

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"

	"go.yaml.in/yaml/v4"
)

// prepare prepares one projection or its withdrawal from a file that matches
// AIGW's record: a transition that starts from no selection of the file's own.
func prepare(path string, desired *Desired) (Plan, error) {
	return PrepareTransition(path, desired, nil, false)
}

func testDesired() Desired {
	return Desired{
		SelectedProvider: "aigw",
		SelectedModel:    "model-test",
		Providers: []Provider{{
			ID: "aigw", Models: []Model{{ID: "model-test", ContextWindow: 256000}}, Endpoint: "https://provider.test/v1",
			Protocol: "responses", CredentialCommand: "aigw credential hermes projection-test",
		}},
	}
}

func readConfig(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestProjectionPreservesUnownedConfigurationAndWithdraws(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := []byte("# User preferences\nmodel:\n  provider: original\n  default: previous-model\n  base_url: https://previous.test\n  temperature: 0.3\nproviders:\n  personal:\n    base_url: https://personal.test\nterminal:\n  backend: local\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	untouched, _ := os.ReadFile(path)
	if !bytes.Equal(untouched, original) {
		t.Fatal("planning mutated the user's configuration")
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	got := readConfig(t, path)
	model := configMap(t, got, "model")
	if model["provider"] != "aigw" || model["default"] != desired.SelectedModel || model["temperature"] != 0.3 {
		t.Fatalf("model projection = %#v", model)
	}
	providers := configMap(t, got, "providers")
	projected := configMap(t, providers, "aigw")
	if projected["key_cmd"] != desired.Providers[0].CredentialCommand || projected["base_url"] != desired.Providers[0].Endpoint || projected["transport"] != "codex_responses" {
		t.Fatalf("provider projection = %#v", projected)
	}
	if _, ok := providers["personal"]; !ok || got["terminal"] == nil {
		t.Fatal("unrelated configuration was removed")
	}
	data, _ := os.ReadFile(path)
	if !bytes.Contains(data, []byte("# User preferences")) {
		t.Fatal("user comment was removed")
	}
	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	restored, _ := os.ReadFile(path)
	if !bytes.Equal(restored, original) {
		t.Fatal("compensation did not restore exact original bytes")
	}
	if _, err := os.Stat(path + ".aigw-state.json"); !os.IsNotExist(err) {
		t.Fatal("compensation left an ownership record")
	}
	plan, err = prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	plan, err = prepare(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	restoredConfig := readConfig(t, path)
	if configMap(t, restoredConfig, "model")["provider"] != "original" {
		t.Fatal("withdrawal lost the previous provider")
	}
	if _, exists := configMap(t, restoredConfig, "providers")["aigw"]; exists {
		t.Fatal("withdrawal left its provider")
	}
}

func TestProjectionReconcilesOrderOnlyChangesAndPreservesNativeExtras(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := []byte("# Native preferences\nproviders:\n  personal:\n    # Native endpoint\n    base_url: https://personal.test\nterminal:\n  backend: local\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	desired := testDesired()
	second := desired.Providers[0]
	second.ID = "other"
	desired.Providers = append(desired.Providers, second)
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	desired.Providers[0], desired.Providers[1] = desired.Providers[1], desired.Providers[0]
	plan, err = prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.ChangesState() {
		t.Fatal("order-only provider change was discarded as a no-op")
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if bytes.Index(after, []byte("  other:")) > bytes.Index(after, []byte("  aigw:")) || !bytes.Contains(after, []byte("# Native endpoint")) {
		t.Fatalf("owned order or native comment was lost: %s", after)
	}
	if configMap(t, readConfig(t, path), "terminal")["backend"] != "local" {
		t.Fatal("native settings changed")
	}
	plan, err = prepare(path, &desired)
	if err != nil || plan.ChangesState() {
		t.Fatalf("second pass = %s, %v", plan.Action, err)
	}
	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	restored, _ := os.ReadFile(path)
	if !bytes.Equal(restored, before) {
		t.Fatal("order-only rollback did not preserve exact bytes")
	}
}

func TestExplicitSelectionReconcilesOnlyProvedSelectionDrift(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	previous := testDesired()
	other := previous.Providers[0]
	other.ID, other.Endpoint = "other", "https://other.test/v1"
	previous.Providers = append(previous.Providers, other)
	plan, err := prepare(path, &previous)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	root, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	desired := previous
	desired.SelectedProvider = other.ID
	setString(field(root, "model"), "provider", other.ID)
	setString(field(root, "model"), "base_url", other.Endpoint)
	drifted, err := encode(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, drifted, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(path, &desired); err == nil {
		t.Fatal("ordinary synchronization authorized native selection drift")
	}
	stateBefore, err := os.ReadFile(path + adapter.StateSuffix)
	if err != nil {
		t.Fatal(err)
	}
	plan, err = PrepareTransition(path, &desired, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	synchronized, err := prepare(path, &desired)
	if err != nil || synchronized.Action != "unchanged" {
		t.Fatalf("authorized selection was not adopted: action=%s error=%v", synchronized.Action, err)
	}
	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	if restored, _ := os.ReadFile(path); !bytes.Equal(restored, drifted) {
		t.Fatal("authorized selection rollback changed the observed native preimage")
	}
	if restored, _ := os.ReadFile(path + adapter.StateSuffix); !bytes.Equal(restored, stateBefore) {
		t.Fatal("authorized selection rollback changed the observed ownership preimage")
	}
	setString(field(field(root, "providers"), other.ID), "key_cmd", "foreign-reader")
	tampered, _ := encode(root)
	if err := os.WriteFile(path, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareTransition(path, &desired, nil, true); err == nil {
		t.Fatal("explicit selection authorized an unproved provider change")
	}
}

func TestProjectionPublishesTheCuratedModelsForEachOwnedProvider(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	desired := Desired{
		SelectedProvider: "aigw-ucloud-anthropic",
		SelectedModel:    "claude-fable-5-1",
		Providers: []Provider{
			{ID: "aigw-ucloud-anthropic", Name: "UCloud · Anthropic Messages", Endpoint: "https://messages.test", Protocol: "anthropic", CredentialCommand: "aigw credential hermes messages", Models: []Model{{ID: "claude-fable-5-1", ContextWindow: 256000}, {ID: "claude-opus-5", ContextWindow: 256000}}},
			{ID: "aigw-ucloud-responses", Name: "UCloud · OpenAI Responses", Endpoint: "https://responses.test/v1", Protocol: "responses", CredentialCommand: "aigw credential hermes responses", Models: []Model{{ID: "gpt-6-astra", ContextWindow: 256000}, {ID: "grok-4.6", ContextWindow: 256000}}},
			{ID: "aigw-ucloud-chat", Name: "UCloud · OpenAI Chat Completions", Endpoint: "https://chat.test/v1", Protocol: "chat", CredentialCommand: "aigw credential hermes chat", Models: []Model{{ID: "gemini-3.8-flash", ContextWindow: 256000}}},
		},
	}
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	got := readConfig(t, path)
	model := configMap(t, got, "model")
	if model["provider"] != desired.SelectedProvider || model["default"] != desired.SelectedModel {
		t.Fatalf("selected model = %#v", model)
	}
	providers := configMap(t, got, "providers")
	for _, provider := range desired.Providers {
		projected := configMap(t, providers, provider.ID)
		models, ok := projected["models"].(map[string]any)
		if projected["name"] != provider.Name || projected["key_cmd"] != provider.CredentialCommand || projected["discover_models"] != false || !ok || len(models) != len(provider.Models) {
			t.Fatalf("provider %s projection = %#v", provider.ID, projected)
		}
	}
	if _, err := prepare(path, nil); err != nil {
		t.Fatal(err)
	}
}

func TestProjectionNoopPreservesBytesAndUnownedEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	data = append(data, []byte("# Independent edit\nterminal:\n  backend: docker\n")...)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err = prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Action != "unchanged" {
		t.Fatalf("action = %s", plan.Action)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(data, after) {
		t.Fatal("no-op rewrote user bytes")
	}
	plan, err = prepare(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	if configMap(t, readConfig(t, path), "terminal")["backend"] != "docker" {
		t.Fatal("withdrawal erased an independent edit")
	}
}

func TestProjectionProtectsForeignProviderAndManagedEdits(t *testing.T) {
	for _, data := range []string{
		"providers:\n  aigw:\n    base_url: https://foreign.test\n",
		"model: [invalid]\n",
		"model:\n  provider: one\n  provider: two\n",
		"model: {}\n---\nmodel: {}\n",
	} {
		t.Run(data, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
			desired := testDesired()
			if _, err := prepare(path, &desired); err == nil {
				t.Fatal("accepted ambiguous or foreign-owned configuration")
			}
		})
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	edited := bytes.ReplaceAll(data, []byte(desired.SelectedModel), []byte("user-model"))
	if err := os.WriteFile(path, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, desired := range []*Desired{&desired, nil} {
		if _, err := prepare(path, desired); err == nil {
			t.Fatal("managed user edit was not protected")
		}
	}
}

func TestPreparedProjectionAndRollbackProtectConcurrentEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("terminal: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err == nil {
		t.Fatal("prepared write overwrote concurrent edit")
	}
	plan, err = prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("terminal: {backend: ssh}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := receipt.Rollback(); err == nil {
		t.Fatal("rollback overwrote concurrent edit")
	}
}

// Hermes's configuration path may be a symbolic link, and the plan writes the
// file the link names. Its preimage has to be read at that file too, so a
// rollback puts the user's bytes back instead of refusing against the link.
func TestProjectionRestoresAConfigurationBehindALink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "dotfiles", "config.yaml")
	path := filepath.Join(root, "home", "config.yaml")
	for _, folder := range []string{filepath.Dir(target), filepath.Dir(path)} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	original := []byte("terminal: {backend: local}\n")
	if err := os.WriteFile(target, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	if current, err := os.ReadFile(target); err != nil || !bytes.Equal(current, original) {
		t.Fatalf("the rollback left %q, %v; want the user's bytes back", current, err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the rollback replaced the link: %v, %v", info, err)
	}
}

func TestProjectionCompensatesConfigWhenStateWriteConflicts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := []byte("# User preference\nterminal: {backend: local}\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	statePath := path + adapter.StateSuffix
	foreign := []byte("{\"foreign\":true}\n")
	if err := os.WriteFile(statePath, foreign, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err == nil || !strings.Contains(err.Error(), "preimage changed for "+statePath) {
		t.Fatalf("state conflict was not reported: %v", err)
	}
	if current, err := os.ReadFile(path); err != nil || !bytes.Equal(current, original) {
		t.Fatalf("config preimage was not restored: %q, %v", current, err)
	}
	if current, err := os.ReadFile(statePath); err != nil || !bytes.Equal(current, foreign) {
		t.Fatalf("foreign state was overwritten: %q, %v", current, err)
	}
}

func TestProjectionSupportsEveryHermesWireAndScalarModel(t *testing.T) {
	for protocol, native := range map[string]string{"responses": "codex_responses", "anthropic": "anthropic_messages", "chat": "chat_completions"} {
		t.Run(protocol, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte("model: previous-model\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			desired := testDesired()
			desired.Providers[0].Protocol = protocol
			plan, err := prepare(path, &desired)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := plan.Apply(); err != nil {
				t.Fatal(err)
			}
			model := configMap(t, readConfig(t, path), "model")
			if model["api_mode"] != native {
				t.Fatalf("native protocol = %#v", model)
			}
			plan, err = prepare(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := plan.Apply(); err != nil {
				t.Fatal(err)
			}
			if readConfig(t, path)["model"] != "previous-model" {
				t.Fatal("scalar model was not restored")
			}
		})
	}
	desired := testDesired()
	desired.Providers[0].Protocol = "unrecognized"
	if _, err := prepare(filepath.Join(t.TempDir(), "config.yaml"), &desired); err == nil || !strings.Contains(err.Error(), "protocol") {
		t.Fatalf("protocol validation = %v", err)
	}
}

func configMap(t *testing.T, document map[string]any, key string) map[string]any {
	t.Helper()
	value, ok := document[key].(map[string]any)
	if !ok {
		t.Fatalf("%s is not a mapping: %#v", key, document[key])
	}
	return value
}
