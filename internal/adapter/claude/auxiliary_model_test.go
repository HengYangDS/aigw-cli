package claude

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"
)

// auxiliaryRuntime is a selection whose family names an auxiliary family
// that the provider serves.
func auxiliaryRuntime() domain.Runtime {
	runtime := opusOnlyRuntime()
	runtime.Auxiliary = domain.AuxiliaryModel{Family: "claude-haiku-5-5", Model: domain.NewModelRef("suhe", "claude-haiku-5-5"), ID: "claude-haiku-5-5"}
	return runtime
}

// environmentOf is the settings' env, nil when the settings hold none.
func environmentOf(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, present := readSettingsFile(t, path)["env"]
	if !present {
		return nil
	}
	var environment map[string]string
	if err := json.Unmarshal(raw, &environment); err != nil {
		t.Fatal(err)
	}
	return environment
}

func writeSettings(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

// An auxiliary model is written as the Haiku variable, every other key of env
// keeps its value, no other background-model variable is written, and the
// settings inspect as synchronized.
func TestSettingsWriteTheAuxiliaryModelAsTheHaikuVariable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark","env":{"DISABLE_TELEMETRY":"1"}}`)
	runtime := auxiliaryRuntime()
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	environment := environmentOf(t, path)
	if got := environment[auxiliaryModelVariable]; got != "claude-haiku-5-5" {
		t.Fatalf("%s = %q, want claude-haiku-5-5", auxiliaryModelVariable, got)
	}
	if environment["DISABLE_TELEMETRY"] != "1" {
		t.Fatalf("another env key changed: %v", environment)
	}
	for _, variable := range []string{"CLAUDE_CODE_SUBAGENT_MODEL", "ANTHROPIC_SMALL_FAST_MODEL"} {
		if _, written := environment[variable]; written {
			t.Fatalf("AIGW wrote %s", variable)
		}
	}
	if _, recorded := readOwnedKeysFile(t, path)[ownedKeyAuxiliaryModel]; !recorded {
		t.Fatal("the record has no entry for the variable that AIGW wrote")
	}
	if _, err := InspectSettings(path, runtime, testExecutable()); err != nil {
		t.Fatalf("the projected settings inspect as %v, want synchronized", err)
	}
}

// A selection that loses its auxiliary model returns the variable to what
// the settings held before AIGW wrote it: absent, or the user's equal value.
func TestSettingsReturnTheHaikuVariableWhenTheAuxiliaryModelGoes(t *testing.T) {
	for name, before := range map[string]string{
		"absent":           `{"theme":"dark"}`,
		"the user's value": `{"env":{"ANTHROPIC_DEFAULT_HAIKU_MODEL":"claude-haiku-5-5"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			writeSettings(t, path, before)
			original := environmentOf(t, path)[auxiliaryModelVariable]
			runtime := auxiliaryRuntime()
			if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
				t.Fatal(err)
			}
			next := opusOnlyRuntime()
			if _, err := ReconcileSettings(path, false, next, testExecutable(), runtime.UpstreamModel); err != nil {
				t.Fatal(err)
			}
			if got := environmentOf(t, path)[auxiliaryModelVariable]; got != original {
				t.Fatalf("%s = %q, want %q", auxiliaryModelVariable, got, original)
			}
			if _, kept := readOwnedKeysFile(t, path)[ownedKeyAuxiliaryModel]; kept {
				t.Fatal("the record kept the entry of a variable that is back to its original")
			}
		})
	}
}

// A variable that the user set stays the user's: AIGW neither writes nor
// records it, and the settings still inspect as synchronized. A value that
// the user put over AIGW's becomes the user's, and its entry goes.
func TestSettingsLeaveTheUsersHaikuVariable(t *testing.T) {
	t.Run("set before AIGW", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "settings.json")
		writeSettings(t, path, `{"env":{"ANTHROPIC_DEFAULT_HAIKU_MODEL":"my-haiku"}}`)
		runtime := auxiliaryRuntime()
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
			t.Fatal(err)
		}
		if got := environmentOf(t, path)[auxiliaryModelVariable]; got != "my-haiku" {
			t.Fatalf("%s = %q, want the user's my-haiku", auxiliaryModelVariable, got)
		}
		if _, recorded := readOwnedKeysFile(t, path)[ownedKeyAuxiliaryModel]; recorded {
			t.Fatal("the record took the user's variable")
		}
		if _, err := InspectSettings(path, runtime, testExecutable()); err != nil {
			t.Fatalf("the user's variable inspects as %v, want synchronized", err)
		}
	})
	t.Run("changed after AIGW", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "settings.json")
		runtime := auxiliaryRuntime()
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
			t.Fatal(err)
		}
		document := readSettingsFile(t, path)
		environment := environmentOf(t, path)
		environment[auxiliaryModelVariable] = "my-haiku"
		document["env"] = adapter.RawJSON(environment)
		data, _ := adapter.EncodeJSON(document)
		writeSettings(t, path, string(data))
		inspection, err := InspectSettings(path, runtime, testExecutable())
		if err != nil || !slices.Equal(inspection.Auxiliary.UserSlots, []string{ownedKeyAuxiliaryModel}) || len(inspection.Auxiliary.Written) != 0 {
			t.Fatalf("the changed variable inspects as %+v, %v; want the user's", inspection.Auxiliary, err)
		}
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
			t.Fatal(err)
		}
		if got := environmentOf(t, path)[auxiliaryModelVariable]; got != "my-haiku" {
			t.Fatalf("%s = %q, want the user's my-haiku", auxiliaryModelVariable, got)
		}
		if _, kept := readOwnedKeysFile(t, path)[ownedKeyAuxiliaryModel]; kept {
			t.Fatal("the record kept the entry of a variable that the user changed")
		}
	})
}

// Withdrawal takes the variable back with the rest of AIGW's settings, and an
// env that holds nothing more goes.
func TestSettingsWithdrawalRemovesTheHaikuVariable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark"}`)
	if _, err := ReconcileSettings(path, false, auxiliaryRuntime(), testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := readSettingsFile(t, path); len(got) != 1 || string(got["theme"]) != `"dark"` {
		t.Fatalf("withdrawal left %v, want only the user's theme", got)
	}
	if _, err := os.Stat(adapter.OwnedSettingsPath(path)); !os.IsNotExist(err) {
		t.Fatalf("withdrawal left the record of owned settings: %v", err)
	}
}

// auxiliaryConfig is a configuration that selects Opus for Claude Code, run
// by executable, with the Opus family naming auxiliary as its auxiliary
// family, none when it is empty.
func auxiliaryConfig(t *testing.T, executable, auxiliary string) domain.Config {
	t.Helper()
	cfg := domain.NewConfig(testAdmission())
	if err := cfg.AppendProvider("gateway", domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}); err != nil {
		t.Fatal(err)
	}
	for _, model := range []domain.Model{qualifiedModel("", "gateway", "claude-opus-5-5", domain.ProtocolAnthropic), qualifiedModel("", "gateway", "claude-haiku-5-5", domain.ProtocolAnthropic)} {
		if err := cfg.AppendModel(model); err != nil {
			t.Fatal(err)
		}
	}
	for id, family := range map[string]domain.Family{"claude-opus-5-5": {Label: "Opus", Auxiliary: auxiliary}, "claude-haiku-5-5": {Label: "Haiku"}} {
		if err := cfg.AppendFamily(id, family); err != nil {
			t.Fatal(err)
		}
	}
	cfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "claude-opus-5-5"), domain.ProtocolAnthropic)
	cfg.SetClientActivation(ID, true, executable, nil)
	return cfg
}

// auxiliaryCheck verifies Claude Code for a selection whose family names the
// Haiku family, with the stream that each request returns, after edit, when
// given, has changed the synchronized settings, and reports the verification,
// the plans that it ran and its error.
func auxiliaryCheck(t *testing.T, edit func(path string), streams ...string) (adapter.Verification, []process.Plan, error) {
	t.Helper()
	root := t.TempDir()
	executable := filepath.Join(root, "claude")
	if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := auxiliaryConfig(t, executable, "claude-haiku-5-5")
	runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(root, ".claude", "settings.json")
	aigwExecutable := filepath.Join(root, "aigw")
	if _, err := ReconcileSettings(settings, false, runtime, aigwExecutable, runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(settings)
	}
	store := secret.NewMemoryStore()
	if err := store.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runner := &captureAdapterRunner{}
	for _, stream := range streams {
		runner.outputs = append(runner.outputs, []byte(stream))
	}
	verification, err := (claudeAdapter{}).Verify(t.Context(), adapter.Dependencies{Runner: runner, Secrets: store, Host: hostAt(root), AIGWExecutable: aigwExecutable}, cfg, runtime, "")
	return verification, runner.plans, err
}

func claudeStream(model string) string {
	return `{"type":"system","subtype":"init","model":"` + model + `","claude_code_version":"2.1.332"}` + "\n" +
		`{"type":"result","is_error":false,"result":"AIGW_OK"}` + "\n"
}

// The client check runs Claude Code a second time on its haiku alias and
// passes only when that session requested the auxiliary model; its result
// names the Claude Code version.
func TestClaudeCheckRunsTheAuxiliaryModelThroughTheHaikuAlias(t *testing.T) {
	verification, plans, err := auxiliaryCheck(t, nil, claudeStream("claude-opus-5-5"), claudeStream("claude-haiku-5-5"))
	if err != nil {
		t.Fatal(err)
	}
	if verification.Version != "2.1.332" {
		t.Fatalf("verification version = %q, want the Claude Code version 2.1.332", verification.Version)
	}
	if len(plans) != 2 || slices.Contains(plans[0].Args, "--model") {
		t.Fatalf("plans = %d, want the selected model first", len(plans))
	}
	args := plans[1].Args
	if at := slices.Index(args, "--model"); at < 0 || at+2 != len(args)-1 || args[at+1] != auxiliaryAlias {
		t.Fatalf("auxiliary plan args = %q, want --model haiku before the prompt", args)
	}
}

// A haiku alias that reaches another model fails the check and names the
// auxiliary model.
func TestClaudeCheckRefusesAnAliasThatMissesTheAuxiliaryModel(t *testing.T) {
	_, _, err := auxiliaryCheck(t, nil, claudeStream("claude-opus-5-5"), claudeStream("claude-haiku-4-5"))
	if err == nil || !strings.Contains(err.Error(), `"claude-haiku-5-5"`) || !strings.Contains(err.Error(), "haiku alias") {
		t.Fatalf("check = %v, want the refusal naming the auxiliary model", err)
	}
}

// A variable that holds an earlier auxiliary model of AIGW's trails the
// selection: the settings still inspect as synchronized, and the variable is
// pending until synchronization replaces or returns it.
func TestATrailingHaikuVariableIsPendingNotDrift(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark"}`)
	if _, err := ReconcileSettings(path, false, auxiliaryRuntime(), testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	other := auxiliaryRuntime()
	other.Auxiliary.ID, other.Auxiliary.Model = "claude-haiku-6", domain.NewModelRef("suhe", "claude-haiku-6")
	for name, test := range map[string]struct {
		runtime domain.Runtime
		written []string
	}{
		"another auxiliary model": {runtime: other, written: []string{ownedKeyAuxiliaryModel}},
		"no auxiliary model":      {runtime: opusOnlyRuntime()},
	} {
		t.Run(name, func(t *testing.T) {
			inspection, err := InspectSettings(path, test.runtime, testExecutable())
			if err != nil || !slices.Equal(inspection.Auxiliary.Pending, []string{ownedKeyAuxiliaryModel}) || !slices.Equal(inspection.Auxiliary.Written, test.written) {
				t.Fatalf("the trailing variable inspects as %+v, %v", inspection.Auxiliary, err)
			}
		})
	}
}

// setHaikuVariable sets the Haiku variable in the settings at path to value,
// or removes it when value is empty, keeping every other setting.
func setHaikuVariable(t *testing.T, path, value string) {
	t.Helper()
	document := readSettingsFile(t, path)
	environment := environmentOf(t, path)
	if value == "" {
		delete(environment, auxiliaryModelVariable)
	} else {
		environment[auxiliaryModelVariable] = value
	}
	document["env"] = adapter.RawJSON(environment)
	data, err := adapter.EncodeJSON(document)
	if err != nil {
		t.Fatal(err)
	}
	writeSettings(t, path, string(data))
}

// A variable that AIGW wrote and the user then removed holds nothing of
// AIGW's or the user's: it inspects as pending, one synchronization writes it
// again, a second changes nothing, and withdrawal leaves it absent.
func TestAnEmptiedHaikuVariableIsWrittenAgainInOneSynchronization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writeSettings(t, path, `{"theme":"dark"}`)
	runtime := auxiliaryRuntime()
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	setHaikuVariable(t, path, "")
	inspection, err := InspectSettings(path, runtime, testExecutable())
	if err != nil || !slices.Equal(inspection.Auxiliary.Pending, []string{ownedKeyAuxiliaryModel}) || inspection.Auxiliary.UserSlots != nil {
		t.Fatalf("the emptied variable inspects as %+v, %v; want it pending", inspection.Auxiliary, err)
	}
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	if got := environmentOf(t, path)[auxiliaryModelVariable]; got != runtime.Auxiliary.ID {
		t.Fatalf("%s = %q after one synchronization, want %q", auxiliaryModelVariable, got, runtime.Auxiliary.ID)
	}
	settings, record := readFileBytes(t, path), readFileBytes(t, adapter.OwnedSettingsPath(path))
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFileBytes(t, path), settings) || !bytes.Equal(readFileBytes(t, adapter.OwnedSettingsPath(path)), record) {
		t.Fatal("a second synchronization changed the settings or the record")
	}
	if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, present := environmentOf(t, path)[auxiliaryModelVariable]; present {
		t.Fatalf("withdrawal left %s", auxiliaryModelVariable)
	}
}

// A Haiku variable that names another model, the user's or an earlier one of
// AIGW's, is the inspection's to report (D4, D6): the client check passes
// without running the alias, and its scope says so.
func TestClaudeCheckLeavesAnotherHaikuVariableToTheInspection(t *testing.T) {
	for name, value := range map[string]string{"the user's": "my-haiku", "an earlier one of AIGW's": "claude-haiku-4-5"} {
		t.Run(name, func(t *testing.T) {
			verification, plans, err := auxiliaryCheck(t, func(path string) { setHaikuVariable(t, path, value) }, claudeStream("claude-opus-5-5"))
			if err != nil || len(plans) != 1 || !strings.Contains(verification.Scope, "haiku alias is not run") {
				t.Fatalf("check = %+v with %d runs, %v; want one run and the alias left out", verification, len(plans), err)
			}
		})
	}
}

// A change of the selected family's auxiliary family changes Claude Code's
// projection, as it changes Hermes's (D1).
func TestAnAuxiliaryFamilyChangeChangesClaudeCodesProjection(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "claude")
	without, with := auxiliaryConfig(t, executable, ""), auxiliaryConfig(t, executable, "claude-haiku-5-5")
	if !(claudeAdapter{}).ProjectionChanged(without, with) || !(claudeAdapter{}).ProjectionChanged(with, without) {
		t.Fatal("adding or removing the auxiliary family leaves Claude Code's projection unchanged")
	}
	if (claudeAdapter{}).ProjectionChanged(with, auxiliaryConfig(t, executable, "claude-haiku-5-5")) {
		t.Fatal("the same auxiliary family changes Claude Code's projection")
	}
}

// A metadata warning that names the auxiliary model fails the haiku alias
// check, while the primary route treats it as a notice about another model.
func TestClaudeCheckRefusesAMetadataWarningNamingTheAuxiliaryModel(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "claude")
	if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := auxiliaryConfig(t, executable, "claude-haiku-5-5")
	runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(root, ".claude", "settings.json")
	aigwExecutable := filepath.Join(root, "aigw")
	if _, err := ReconcileSettings(settings, false, runtime, aigwExecutable, runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	store := secret.NewMemoryStore()
	if err := store.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runner := &captureAdapterRunner{
		outputs: [][]byte{[]byte(claudeStream("claude-opus-5-5")), []byte(claudeStream("claude-haiku-5-5"))},
		stderr:  []byte("warning: Model metadata for claude-haiku-5-5 not found. Defaulting to fallback metadata\n"),
	}
	_, err = (claudeAdapter{}).Verify(t.Context(), adapter.Dependencies{Runner: runner, Secrets: store, Host: hostAt(root), AIGWExecutable: aigwExecutable}, cfg, runtime, "")
	for _, want := range []string{"model-metadata warning", "haiku alias", runtime.Auxiliary.ID} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("check = %v, want a metadata warning naming the auxiliary model on the alias", err)
		}
	}
}
