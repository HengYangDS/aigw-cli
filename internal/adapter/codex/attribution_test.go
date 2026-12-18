package codex

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/platform"
)

func TestReconcileConfigsRejectsUnattributedSidecar(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configuration.toml")
	if err := os.WriteFile(path, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := HomeTarget(path)
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, atomicTestRuntime(), atomicTestRuntime(), false); err != nil {
		t.Fatal(err)
	}
	statePath := codexStatePath(path)
	state := readCodexSidecar(t, path)

	state.ProjectionMode = ""
	state.WriterID = ""
	state.TransactionID = ""
	writeCodexStateFixture(t, path, state)
	beforeConfig, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	beforeState, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ReconcileConfigs(nil, []TargetRef{target}, atomicTestRuntime(), atomicTestRuntime(), false)
	if err == nil || !strings.Contains(err.Error(), "attribution is incomplete") {
		t.Fatalf("ReconcileConfigs() error = %v, want incomplete attribution", err)
	}
	afterConfig, readErr := os.ReadFile(path)
	if readErr != nil || !bytes.Equal(afterConfig, beforeConfig) {
		t.Fatalf("config changed after unattributed sidecar rejection: %q, %v", afterConfig, readErr)
	}
	afterState, readErr := os.ReadFile(statePath)
	if readErr != nil || !bytes.Equal(afterState, beforeState) {
		t.Fatalf("sidecar changed after unattributed sidecar rejection: %q, %v", afterState, readErr)
	}

	for _, mutate := range []func(*codexState){
		func(state *codexState) { state.TransactionID = "" },
		func(state *codexState) { state.WriterID = "foreign-projector" },
	} {
		beforeConfig, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		beforeState, err := os.ReadFile(statePath)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(beforeState, &state); err != nil {
			t.Fatal(err)
		}
		mutate(&state)
		writeCodexStateFixture(t, path, state)
		currentState, err := os.ReadFile(statePath)
		if err != nil {
			t.Fatal(err)
		}
		_, err = ReconcileConfigs(nil, []TargetRef{target}, atomicTestRuntime(), atomicTestRuntime(), false)
		if err == nil {
			t.Fatal("ReconcileConfigs() succeeded for invalid attribution")
		}
		afterConfig, readErr := os.ReadFile(path)
		if readErr != nil || !bytes.Equal(afterConfig, beforeConfig) {
			t.Fatalf("config changed after attribution rejection: %q, %v", afterConfig, readErr)
		}
		afterState, readErr := os.ReadFile(statePath)
		if readErr != nil || !bytes.Equal(afterState, currentState) {
			t.Fatalf("state changed after attribution rejection: %q, %v", afterState, readErr)
		}
	}
}

func TestReconcileConfigsRejectsUnattributedSidecarBesideSymlinkTarget(t *testing.T) {
	dir := t.TempDir()
	realDir := filepath.Join(dir, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	realPath := filepath.Join(realDir, "configuration.toml")
	aliasPath := filepath.Join(dir, "alias.toml")
	original := "model_provider = \"native\"\nmodel = \"gpt-native\"\n"
	if err := os.WriteFile(realPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realPath, aliasPath); err != nil {
		t.Fatal(err)
	}
	runtime := atomicTestRuntime()
	block := codexManagedBlock(runtime, runtime.Endpoint)
	projection, err := projectCodex(original, block, runtime.UpstreamModel, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(realPath, []byte(projection), 0o600); err != nil {
		t.Fatal(err)
	}
	unattributed := codexState{
		OriginalProvider: `model_provider = "native"`,
		OriginalModel:    `model = "gpt-native"`,
		ManagedBlockHash: platform.SHA256([]byte(block)),
	}
	unattributedData, err := json.Marshal(unattributed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(codexStatePath(aliasPath), append(unattributedData, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err = ReconcileConfigs(nil, []TargetRef{HomeTarget(aliasPath)}, runtime, runtime, false)
	if err == nil || !strings.Contains(err.Error(), "attribution is incomplete") {
		t.Fatalf("ReconcileConfigs() error = %v, want incomplete attribution", err)
	}
	data, err := os.ReadFile(realPath)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(data), "[model_providers.aigw]"); count != 1 {
		t.Fatalf("managed provider tables changed after rejection: %d:\n%s", count, data)
	}
	if _, err := os.Stat(codexStatePath(realPath)); !os.IsNotExist(err) {
		t.Fatalf("unexpected canonical sidecar created beside real target: %v", err)
	}
	stateData, err := os.ReadFile(codexStatePath(aliasPath))
	if err != nil {
		t.Fatal(err)
	}
	var state codexState
	if err := json.Unmarshal(stateData, &state); err != nil {
		t.Fatal(err)
	}
	if state.WriterID != "" || state.ProjectionMode != "" || state.TransactionID != "" {
		t.Fatalf("unattributed symlink sidecar changed: %#v", state)
	}
}

func TestValidateConfigRejectsForeignSidecarAttribution(t *testing.T) {
	path := filepath.Join(t.TempDir(), "configuration.toml")
	if err := os.WriteFile(path, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := atomicTestRuntime()
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(path)}, runtime, runtime, false); err != nil {
		t.Fatal(err)
	}
	stateData, err := os.ReadFile(codexStatePath(path))
	if err != nil {
		t.Fatal(err)
	}
	var state codexState
	if err := json.Unmarshal(stateData, &state); err != nil {
		t.Fatal(err)
	}
	state.WriterID = "foreign-projector"
	mutated, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(codexStatePath(path), append(mutated, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	err = ValidateConfig(path, runtime)
	if err == nil || !strings.Contains(err.Error(), "foreign writer") {
		t.Fatalf("ValidateConfig() error = %v, want foreign writer", err)
	}
}

func TestValidateDesiredCodexTargetRejectsUnknownSurface(t *testing.T) {
	err := validateDesiredCodexTarget(TargetRef{SurfaceID: "invalid"})
	if err == nil {
		t.Error("expected error for invalid surface")
	}
}

func TestTargetCodexStatePathPrefersExplicitPath(t *testing.T) {
	ref := TargetRef{Path: "p"}
	if got := targetCodexStatePath(ref); got != "p.aigw-state.json" {
		t.Errorf("got %q", got)
	}
	ref.statePath = "s"
	if got := targetCodexStatePath(ref); got != "s" {
		t.Errorf("got %q", got)
	}
}

func TestCodexRecordChoiceKeepsOneRecordAndRefusesConflicts(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "alias.toml")
	canonical := filepath.Join(root, "configuration.toml")
	want := codexStatePath(canonical)
	if got, err := codexRecordChoice(source, canonical); err != nil || got != want {
		t.Fatalf("unowned alias state path = %q, %v; want %q", got, err, want)
	}
	aliasState := codexStatePath(source)
	if err := os.WriteFile(aliasState, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := codexRecordChoice(source, canonical); err != nil || got != aliasState {
		t.Fatalf("retained alias state path = %q, %v; want %q", got, err, aliasState)
	}
	if err := os.WriteFile(want, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := codexRecordChoice(source, canonical); err == nil || !strings.Contains(err.Error(), "Codex sidecar conflict") {
		t.Fatalf("two records = %q, %v; want a conflict", got, err)
	}
	dirRoot := t.TempDir()
	dirSource := filepath.Join(dirRoot, "alias.toml")
	dirCanonical := filepath.Join(dirRoot, "configuration.toml")
	if err := os.Mkdir(codexStatePath(dirSource), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := codexRecordChoice(dirSource, dirCanonical); err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("record directory = %q, %v; want a refusal", got, err)
	}
}

// A symlinked configuration with a record beside the resolved file and one
// that an earlier release left beside the link is refused before a withdrawal
// removes either.
func TestReconcileConfigsRefusesConflictingRecordsBesideSymlink(t *testing.T) {
	dir := t.TempDir()
	realDir := filepath.Join(dir, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	realPath := filepath.Join(realDir, "configuration.toml")
	aliasPath := filepath.Join(dir, "alias.toml")
	if err := os.WriteFile(realPath, []byte("model_provider = \"native\"\nmodel = \"gpt-native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realPath, aliasPath); err != nil {
		t.Fatal(err)
	}
	runtime := ownershipTestRuntime()
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(realPath)}, runtime, runtime, false); err != nil {
		t.Fatal(err)
	}
	configBefore, err := os.ReadFile(realPath)
	if err != nil {
		t.Fatal(err)
	}
	canonicalState := codexStatePath(realPath)
	canonicalData, err := os.ReadFile(canonicalState)
	if err != nil {
		t.Fatal(err)
	}
	aliasState := codexStatePath(aliasPath)
	if err := os.WriteFile(aliasState, canonicalData, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = ReconcileConfigs([]TargetRef{HomeTarget(aliasPath)}, nil, runtime, runtime, false)
	if err == nil || !strings.Contains(err.Error(), "Codex sidecar conflict") {
		t.Fatalf("ReconcileConfigs() error = %v, want a sidecar conflict", err)
	}
	if after, err := os.ReadFile(realPath); err != nil || !bytes.Equal(after, configBefore) {
		t.Fatal("a conflicting record changed the configuration")
	}
	for _, statePath := range []string{canonicalState, aliasState} {
		if _, err := os.Stat(statePath); err != nil {
			t.Fatalf("the refusal removed the record %s: %v", statePath, err)
		}
	}
}

// A directory at the link's record path is an unexpected artifact, not an
// absent record: sync refuses it and writes nothing.
func TestReconcileConfigsRefusesADirectoryAtTheLegacyRecordPath(t *testing.T) {
	dir := t.TempDir()
	realDir := filepath.Join(dir, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	realPath := filepath.Join(realDir, "configuration.toml")
	aliasPath := filepath.Join(dir, "alias.toml")
	original := "model_provider = \"native\"\nmodel = \"gpt-native\"\n"
	if err := os.WriteFile(realPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realPath, aliasPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(codexStatePath(aliasPath), 0o700); err != nil {
		t.Fatal(err)
	}
	runtime := ownershipTestRuntime()
	_, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(aliasPath)}, runtime, runtime, false)
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("ReconcileConfigs() error = %v, want the record directory refused", err)
	}
	if after, err := os.ReadFile(realPath); err != nil || string(after) != original {
		t.Fatal("a record directory changed the configuration")
	}
	if _, err := os.Stat(codexStatePath(realPath)); !os.IsNotExist(err) {
		t.Fatalf("a canonical record was created beside the configuration: %v", err)
	}
}

// Changing the configured link for one Codex file keeps neither of two
// distinct legacy records: the change is refused in either alias order.
func TestReconcileConfigsRefusesTwoAliasesWithDistinctRecords(t *testing.T) {
	for _, item := range []struct {
		name          string
		before, after []string
	}{
		{name: "a then b", before: []string{"a", "b"}, after: []string{"b"}},
		{name: "b then a", before: []string{"b"}, after: []string{"a"}},
		{name: "both dropped", before: []string{"a", "b"}},
	} {
		t.Run(item.name, func(t *testing.T) {
			dir := t.TempDir()
			realDir := filepath.Join(dir, "real")
			if err := os.MkdirAll(realDir, 0o700); err != nil {
				t.Fatal(err)
			}
			realPath := filepath.Join(realDir, "configuration.toml")
			original := "model_provider = \"native\"\nmodel = \"gpt-native\"\n"
			if err := os.WriteFile(realPath, []byte(original), 0o600); err != nil {
				t.Fatal(err)
			}
			aliases := map[string]string{}
			for _, name := range []string{"a", "b"} {
				aliases[name] = filepath.Join(dir, name+".toml")
				if err := os.Symlink(realPath, aliases[name]); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(codexStatePath(aliases[name]), []byte("{}\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			refs := func(names []string) []TargetRef {
				targets := make([]TargetRef, 0, len(names))
				for _, name := range names {
					targets = append(targets, HomeTarget(aliases[name]))
				}
				return targets
			}
			runtime := ownershipTestRuntime()
			_, err := ReconcileConfigs(refs(item.before), refs(item.after), runtime, runtime, false)
			if err == nil || !strings.Contains(err.Error(), "Codex sidecar conflict") {
				t.Fatalf("ReconcileConfigs() error = %v, want a sidecar conflict", err)
			}
			if after, err := os.ReadFile(realPath); err != nil || string(after) != original {
				t.Fatal("the alias conflict changed the configuration")
			}
			for _, name := range []string{"a", "b"} {
				if _, err := os.Stat(codexStatePath(aliases[name])); err != nil {
					t.Fatalf("the refusal removed the legacy record for %s: %v", name, err)
				}
			}
		})
	}
}

func TestValidateCodexStateAttributionRejectsIncompleteOrForeignState(t *testing.T) {
	cases := []struct {
		state codexState
		mode  string
	}{
		{codexState{ProjectionMode: "m"}, ""}, // incomplete
		{codexState{ProjectionMode: "invalid", WriterID: "w", TransactionID: "t"}, ""},
		{codexState{ProjectionMode: ProjectionFullSelection, WriterID: "other", TransactionID: "t"}, ""},
	}
	for _, c := range cases {
		err := validateCodexStateAttribution(c.state)
		if err == nil {
			t.Errorf("expected error for state %+v, mode %q", c.state, c.mode)
		}
	}
}

func TestNormalizeCodexTargetsRejectsIncompleteAndDuplicateTargets(t *testing.T) {
	_, err := normalizeCodexTargets([]TargetRef{{Path: "p"}}, true)
	if err == nil {
		t.Error("expected error for missing fields")
	}

	target := TargetRef{Path: "p", SurfaceID: "s"}
	_, err = normalizeCodexTargets([]TargetRef{target, target}, true)
	if err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Errorf("expected duplicate error, got %v", err)
	}
}
