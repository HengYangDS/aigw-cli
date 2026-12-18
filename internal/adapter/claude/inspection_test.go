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
)

func TestInspectSettingsPreservesSidecarProvenNativeModelPreference(t *testing.T) {
	tests := []struct {
		name string
		edit func(settingsDocument)
	}{
		{
			name: "different native model",
			edit: func(document settingsDocument) {
				document["model"] = adapter.RawJSON("opus[1m]")
			},
		},
		{
			name: "native model removed",
			edit: func(document settingsDocument) {
				delete(document, "model")
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			selected := domain.Runtime{Model: domain.NewModelRef("ucloud", "claude-fable-5-1"), ProviderID: "ucloud", Endpoint: "https://ucloud.test", UpstreamModel: "claude-fable-5-1"}
			if _, err := ReconcileSettings(path, false, selected, testExecutable(), selected.UpstreamModel); err != nil {
				t.Fatal(err)
			}
			document := readSettingsFile(t, path)
			test.edit(document)
			if err := os.WriteFile(path, settingsJSON(t, document), 0o600); err != nil {
				t.Fatal(err)
			}
			beforeSettings, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			beforeSidecar, err := os.ReadFile(path + adapter.StateSuffix)
			if err != nil {
				t.Fatal(err)
			}

			inspection, err := InspectSettings(path, selected, testExecutable())
			if err != nil || !inspection.NativeModelOverride {
				t.Fatalf("inspection = %#v, %v", inspection, err)
			}
			if err := ValidateSettings(path, selected, testExecutable()); err != nil {
				t.Fatalf("model-only native preference became invalid: %v", err)
			}
			plan, err := PlanSettings(path, false, selected, testExecutable(), selected.UpstreamModel)
			if err != nil || plan.Action != SettingsActionAlreadyConverged {
				t.Fatalf("unchanged connection preview = %#v, %v", plan, err)
			}
			afterSettings, _ := os.ReadFile(path)
			afterSidecar, _ := os.ReadFile(path + adapter.StateSuffix)
			if !bytes.Equal(beforeSettings, afterSettings) || !bytes.Equal(beforeSidecar, afterSidecar) {
				t.Fatal("inspection or preview rewrote Claude settings or ownership state")
			}
		})
	}
}

func TestInspectSettingsRejectsConnectionEditsAlongsideModelPreference(t *testing.T) {
	tests := []struct {
		name string
		edit func(settingsDocument)
	}{
		{
			name: "foreign helper",
			edit: func(document settingsDocument) {
				document["apiKeyHelper"] = adapter.RawJSON("foreign-helper")
			},
		},
		{
			name: "foreign endpoint",
			edit: func(document settingsDocument) {
				var environment map[string]json.RawMessage
				if err := json.Unmarshal(document["env"], &environment); err != nil {
					panic(err)
				}
				environment["ANTHROPIC_BASE_URL"] = adapter.RawJSON("https://foreign.test")
				document["env"], _ = json.Marshal(environment)
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			selected := domain.Runtime{Model: domain.NewModelRef("ucloud", "claude-fable-5-1"), ProviderID: "ucloud", Endpoint: "https://ucloud.test", UpstreamModel: "claude-fable-5-1"}
			if _, err := ReconcileSettings(path, false, selected, testExecutable(), selected.UpstreamModel); err != nil {
				t.Fatal(err)
			}
			document := readSettingsFile(t, path)
			document["model"] = adapter.RawJSON("opus[1m]")
			test.edit(document)
			if err := os.WriteFile(path, settingsJSON(t, document), 0o600); err != nil {
				t.Fatal(err)
			}
			beforeSettings, _ := os.ReadFile(path)
			beforeSidecar, _ := os.ReadFile(path + adapter.StateSuffix)

			_, err := InspectSettings(path, selected, testExecutable())
			if err == nil || !strings.Contains(err.Error(), "not synchronized") {
				t.Fatalf("connection conflict error = %v", err)
			}
			afterSettings, _ := os.ReadFile(path)
			afterSidecar, _ := os.ReadFile(path + adapter.StateSuffix)
			if !bytes.Equal(beforeSettings, afterSettings) || !bytes.Equal(beforeSidecar, afterSidecar) {
				t.Fatal("inspection rewrote a conflicting client file")
			}
		})
	}
}

// A present model that is not a string is unreadable settings, not a model
// preference: inspection, synchronization and status all refuse it.
func TestInspectSettingsReportsANonStringModel(t *testing.T) {
	selected := domain.Runtime{Model: domain.NewModelRef("ucloud", "claude-fable-5-1"), ProviderID: "ucloud", Endpoint: "https://ucloud.test", UpstreamModel: "claude-fable-5-1"}
	for name, model := range map[string]json.RawMessage{"number": adapter.RawJSON(7), "null": json.RawMessage("null")} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if _, err := ReconcileSettings(path, false, selected, testExecutable(), selected.UpstreamModel); err != nil {
				t.Fatal(err)
			}
			document := readSettingsFile(t, path)
			document["model"] = model
			writeSettings(t, path, string(settingsJSON(t, document)))
			before := readFileBytes(t, path)
			if _, err := InspectSettings(path, selected, testExecutable()); err == nil || !strings.Contains(err.Error(), "must be a string") {
				t.Fatalf("inspection = %v, want unreadable settings", err)
			}
			if _, err := ReconcileSettings(path, false, selected, testExecutable(), selected.UpstreamModel); err == nil || !strings.Contains(err.Error(), "must be a string") {
				t.Fatalf("sync = %v, want unreadable settings", err)
			}
			status := unsynchronized("Claude settings are not synchronized with the selected model", path, t.TempDir(), selected)
			if !strings.Contains(status.Issue, "must be a string") || strings.Contains(status.RepairAction, "aigw sync") {
				t.Fatalf("status = %#v, want an unreadable settings conflict", status)
			}
			if got := readFileBytes(t, path); !bytes.Equal(got, before) {
				t.Fatal("a refused command wrote the settings")
			}
		})
	}
}

// A restored setting whose value differs from the original its record names
// is drift that synchronization repairs.
func TestInspectionReportsARestoredSettingThatDiffersFromItsOriginal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark"}`)
	if _, err := ReconcileSettings(path, false, overridesRuntime(), testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	before := readFileBytes(t, path)
	if _, err := InspectSettings(path, withoutMapRuntime(), testExecutable()); err == nil || !strings.Contains(err.Error(), "not synchronized") {
		t.Fatalf("inspection = %v, want drift", err)
	}
	if got := readFileBytes(t, path); !bytes.Equal(got, before) {
		t.Fatal("inspection wrote the settings")
	}
}

// An unreadable record of owned settings is reported as a conflict, and
// status names the record to restore.
func TestInspectionReportsAnUnreadableOwnedSettingsRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if _, err := ReconcileSettings(path, false, overridesRuntime(), testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(adapter.OwnedSettingsPath(path), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := readFileBytes(t, path)
	if _, err := InspectSettings(path, overridesRuntime(), testExecutable()); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Fatalf("inspection = %v, want an unreadable record", err)
	}
	if got := readFileBytes(t, path); !bytes.Equal(got, before) {
		t.Fatal("inspection wrote the settings")
	}
	status := unsynchronized("Claude settings are not synchronized with the selected model", path, t.TempDir(), overridesRuntime())
	if !strings.Contains(status.Issue, "cannot be read") || !strings.Contains(status.RepairAction, "Restore") {
		t.Fatalf("status = %#v, want the unreadable record", status)
	}
}
