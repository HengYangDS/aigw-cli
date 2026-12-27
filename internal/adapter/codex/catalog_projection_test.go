package codex

import (
	"aigw-cli/internal/adapter"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestReconcileConfigsProjectsAndWithdrawsTheModelCatalog is the end-to-end
// lifecycle: project, converge, validate, then withdraw without a trace.
func TestReconcileConfigsProjectsAndWithdrawsTheModelCatalog(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol", "gpt-5.5")
	path := writeCodexTestConfig(t, "model_provider = \"native\"\nuser_setting = true\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")

	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	catalogPath := codexCatalogPath(path)
	catalog, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("catalog was not written: %v", err)
	}
	projected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	quotedCatalogPath, err := codexTOMLString(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(projected), "model_catalog_json = "+quotedCatalogPath+" # managed by AIGW") {
		t.Fatalf("config does not reference the catalog:\n%s", projected)
	}
	// The wire id keeps its provider prefix: it is the routing identifier, and a
	// client-side metadata gap is not a reason to rewrite it.
	if !strings.Contains(string(projected), `model = "openai.gpt-5.6-sol" # managed by AIGW`) {
		t.Fatalf("config does not keep the prefixed model id:\n%s", projected)
	}
	if slugs := catalogSlugList(t, catalog); strings.Join(slugs, ",") != "gpt-5.6-sol,gpt-5.5,openai.gpt-5.6-sol" {
		t.Fatalf("catalog slugs = %v, want the table and the family's alias", slugs)
	}
	state := readCodexSidecar(t, path)
	if state.CatalogState != catalogStateProjected || state.CatalogHash != platform.SHA256(catalog) {
		t.Fatalf("sidecar catalog attribution = %+v", state)
	}
	if state.CatalogClientVersion != "1.0.0" || state.CatalogClientSHA256 != "aaaa" {
		t.Fatalf("sidecar client identity = %+v", state)
	}
	if err := ValidateConfig(path, runtimeConfig); err != nil {
		t.Fatalf("ValidateConfig() error = %v", err)
	}

	plans, err := planCodexReconciliationTransition(process.Runner{}, []TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Action != ProjectionActionAlreadyConverged {
		t.Fatalf("second projection is not converged: %+v", plans)
	}

	if _, err := ReconcileConfigs([]TargetRef{target}, nil, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(restored), "model_catalog_json") {
		t.Fatalf("restored config still references a catalog:\n%s", restored)
	}
	if !strings.Contains(string(restored), "user_setting = true") {
		t.Fatalf("restore lost a user setting:\n%s", restored)
	}
	if _, err := os.Stat(catalogPath); !os.IsNotExist(err) {
		t.Fatalf("catalog remains after restore: %v", err)
	}
}

func TestCodexCatalogReferenceAcceptsEquivalentTOMLButRejectsChangedTarget(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	path := writeCodexTestConfig(t, "model_provider = 'native'\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	projected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	quotedPath, err := codexTOMLString(codexCatalogPath(path))
	if err != nil {
		t.Fatal(err)
	}
	ownedLine := "model_catalog_json = " + quotedPath + " # managed by AIGW"
	equivalentLine := "model_catalog_json = '" + codexCatalogPath(path) + "' # managed by AIGW"
	equivalent := strings.Replace(string(projected), ownedLine, equivalentLine, 1)
	if equivalent == string(projected) {
		t.Fatal("fixture did not replace the managed catalog reference")
	}
	if err := os.WriteFile(path, []byte(equivalent), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(path, runtimeConfig); err != nil {
		t.Fatalf("equivalent catalog reference was rejected: %v", err)
	}
	if _, err := ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatalf("equivalent catalog reference was not converged: %v", err)
	}
	if current, err := os.ReadFile(path); err != nil || string(current) != equivalent {
		t.Fatalf("equivalent catalog spelling was rewritten: %v", err)
	}

	changed := strings.Replace(equivalent, equivalentLine, "model_catalog_json = '/foreign/catalog.json' # managed by AIGW", 1)
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err == nil || !strings.Contains(err.Error(), "model catalog selection") {
		t.Fatalf("changed catalog target was not rejected: %v", err)
	}
	if current, err := os.ReadFile(path); err != nil || string(current) != changed {
		t.Fatalf("conflicted catalog reference changed: %v", err)
	}
}

func TestUnknownModelPinsCompleteBundledCatalogWithoutInventingMetadata(t *testing.T) {
	for _, test := range []struct {
		name      string
		wireModel string
		family    string
	}{
		{name: "minimax-cc", wireModel: "cc-minimax-m3", family: "minimax-m3"},
		{name: "muse-spark-1.3", wireModel: "muse-spark-1.3", family: "muse-spark-1.3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}
			stubCodexBundledCatalog(t, client, "gpt-6.1-sol", "gpt-6-luna")
			bundled := projectionCatalog("gpt-6.1-sol", "gpt-6-luna")
			path := writeCodexTestConfig(t, "model_provider = \"native\"\n")
			target := HomeTarget(path)
			target.Executable = filepath.Join(filepath.Dir(path), "codex")
			runtimeConfig := catalogTestRuntime(test.wireModel)
			runtimeConfig.FamilyID = test.family

			if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
				t.Fatal(err)
			}
			projected, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(projected), "model_catalog_json = ") ||
				!strings.Contains(string(projected), "# managed by AIGW") {
				t.Fatalf("unknown model did not pin the native catalog: %s", projected)
			}
			data, err := os.ReadFile(codexCatalogPath(path))
			if err != nil || !sameCatalogEntries(data, bundled) {
				t.Fatalf("unknown model catalog = %q, want the complete native catalog: %v", data, err)
			}
			if strings.Contains(string(data), test.family) || strings.Contains(string(data), test.wireModel) {
				t.Fatalf("native catalog contains invented metadata for route %+v: %s", test, data)
			}
			if err := ValidateConfig(path, runtimeConfig); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestReconcileConfigsRebuildsTheCatalogAfterAClientUpgrade covers the upgrade
// path in both directions: a newer client rebuilds, and a newer client whose
// table cannot be read withdraws instead of reusing the old snapshot.
func TestReconcileConfigsRebuildsTheCatalogAfterAClientUpgrade(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	path := writeCodexTestConfig(t, "model_provider = \"native\"\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(codexCatalogPath(path))
	if err != nil {
		t.Fatal(err)
	}

	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "2.0.0", SHA256: "bbbb"}, "gpt-5.6-sol", "gpt-6")
	if _, err := ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(codexCatalogPath(path))
	if err != nil {
		t.Fatal(err)
	}
	if string(second) == string(first) {
		t.Fatal("catalog was not rebuilt for the upgraded client")
	}
	if !strings.Contains(string(second), `"gpt-6"`) {
		t.Fatalf("rebuilt catalog lacks the new model:\n%s", second)
	}
	if state := readCodexSidecar(t, path); state.CatalogClientVersion != "2.0.0" || state.CatalogHash != platform.SHA256(second) {
		t.Fatalf("sidecar was not rebound to the installed client: %+v", state)
	}

	// The upgraded client's table becomes unreadable. The old snapshot describes
	// a build that is gone and no other can be produced, so Codex stops: its
	// file, its record and the table stay as they were.
	original := codexBundledCatalog
	t.Cleanup(func() { codexBundledCatalog = original })
	codexBundledCatalog = func(process.VerificationRunner, string) (ExecutableIdentity, []byte, error) {
		return ExecutableIdentity{Version: "3.0.0", SHA256: "cccc"}, nil, fmt.Errorf("dump failed")
	}
	kept := [][]byte{}
	for _, file := range []string{path, codexRecordPath(path), codexCatalogPath(path)} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		kept = append(kept, data)
	}
	_, err = ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false)
	if stop, stopped := errors.AsType[*adapter.StopError](err); !stopped || stop.NextAction() != tableFix {
		t.Fatalf("ReconcileConfigs() = %v, want Codex stopped for its table", err)
	}
	for index, file := range []string{path, codexRecordPath(path), codexCatalogPath(path)} {
		if data, err := os.ReadFile(file); err != nil || string(data) != string(kept[index]) {
			t.Fatalf("a stopped Codex's %s changed: %v", file, err)
		}
	}
}

// TestReconcileConfigsKeepsUserAuthoredCatalogSelections is the disable-and-switch
// case for a target AIGW must not adopt.
func TestReconcileConfigsKeepsUserAuthoredCatalogSelections(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	own := "/home/user/own-catalog.json"
	path := writeCodexTestConfig(t, "model_provider = \"native\"\nmodel_catalog_json = \""+own+"\"\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	projected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(projected), "model_catalog_json = \""+own+"\"\n") {
		t.Fatalf("user catalog selection was rewritten:\n%s", projected)
	}
	if state := readCodexSidecar(t, path); state.CatalogHash != "" || state.CatalogState != "" {
		t.Fatalf("AIGW claimed ownership of the user catalog: %+v", state)
	}
	if _, err := os.Stat(codexCatalogPath(path)); !os.IsNotExist(err) {
		t.Fatalf("AIGW wrote a catalog beside a user-authored one: %v", err)
	}
	if _, err := ReconcileConfigs([]TargetRef{target}, nil, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(restored), "model_catalog_json = \""+own+"\"\n") {
		t.Fatalf("restore removed the user's catalog selection:\n%s", restored)
	}
}

// TestReconcileConfigsConvergesDriftedCatalogPermissions is the end-to-end guard
// for the mode contract. Writing the desired mode is not enough on its own: the
// ordinary atomic write inherits whatever mode the file on disk already has, so
// this pins that a widened owned catalog really is written back owner-only, and
// that `check` reports the drift while it lasts.
func TestReconcileConfigsConvergesDriftedCatalogPermissions(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	path := writeCodexTestConfig(t, "model_provider = \"native\"\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	catalogPath := codexCatalogPath(path)
	projected, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, drifted := range []os.FileMode{0o640, 0o644} {
		if err := os.Chmod(catalogPath, drifted); err != nil {
			t.Fatal(err)
		}
		err := ValidateConfig(path, runtimeConfig)
		if err == nil || !strings.Contains(err.Error(), "owner-only") {
			t.Fatalf("ValidateConfig() at %v error = %v, want an owner-only report", drifted, err)
		}
		plans, err := planCodexReconciliationTransition(process.Runner{}, []TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(plans) != 1 || plans[0].Action == ProjectionActionAlreadyConverged {
			t.Fatalf("drift at %v reads as converged: %+v", drifted, plans)
		}
		if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(catalogPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("catalog stayed at %v after sync", info.Mode().Perm())
		}
		current, err := os.ReadFile(catalogPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(current, projected) {
			t.Fatalf("converging the mode changed the catalog contents")
		}
		if err := ValidateConfig(path, runtimeConfig); err != nil {
			t.Fatalf("ValidateConfig() after convergence error = %v", err)
		}
	}
}

// TestReconcileConfigsRefusesToAdoptAForeignCatalogFile pins the fail-closed
// direction: a file at the managed path that the sidecar cannot account for is
// somebody else's, and overwriting it would destroy content AIGW never wrote.
func TestReconcileConfigsRefusesToAdoptAForeignCatalogFile(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	original := "model_provider = \"native\"\nuser_setting = true\n"
	path := writeCodexTestConfig(t, original)
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	catalogPath := codexCatalogPath(path)
	foreign := []byte(`{"models":[{"slug":"not-ours"}]}`)
	if err := os.WriteFile(catalogPath, foreign, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(catalogPath, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ReconcileConfigs(nil, []TargetRef{target}, catalogTestRuntime("openai.gpt-5.6-sol"), catalogTestRuntime("openai.gpt-5.6-sol"), false)
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("ReconcileConfigs() error = %v, want a catalog ownership conflict", err)
	}
	current, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(current, foreign) {
		t.Fatalf("the foreign catalog was overwritten:\n%s", current)
	}
	info, err := os.Lstat(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("the foreign catalog was re-permissioned to %v", info.Mode().Perm())
	}
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(config) != original {
		t.Fatalf("the configuration was projected against a refused catalog:\n%s", config)
	}
}

// TestCodexArtifactsFollowTheCatalogDependencyOrder pins the crash-safe order.
// A configuration naming a catalog that does not exist yet stops the client from
// starting at all, so the file is created first and deleted last.
func TestCodexArtifactsFollowTheCatalogDependencyOrder(t *testing.T) {
	target := HomeTarget(filepath.Join(t.TempDir(), "configuration.toml"))
	configBefore := platform.FileSnapshot{Exists: true, Data: []byte("old"), SHA256: platform.SHA256([]byte("old")), Mode: 0o600}
	catalogData := []byte("{}")

	created, err := codexArtifactsForDesiredState(
		target, configBefore, []byte("new"), platform.FileSnapshot{}, []byte("state"),
		platform.FileSnapshot{}, platform.NewFileSnapshot(catalogData, 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
	wantCreate := []string{codexCatalogPath(target.Path), target.Path, codexStatePath(target.Path)}
	for index, artifact := range created {
		if index >= len(wantCreate) || artifact.path != wantCreate[index] {
			t.Fatalf("create order = %v, want %v", artifactPaths(created), wantCreate)
		}
	}
	if len(created) != len(wantCreate) {
		t.Fatalf("create order = %v, want %v", artifactPaths(created), wantCreate)
	}

	catalogBefore := platform.NewFileSnapshot(catalogData, 0o600)
	removed, err := codexArtifactsForDesiredState(
		target, configBefore, []byte("new"), platform.FileSnapshot{Exists: true, Data: []byte("state"), SHA256: platform.SHA256([]byte("state")), Mode: 0o600}, nil,
		catalogBefore, platform.FileSnapshot{},
	)
	if err != nil {
		t.Fatal(err)
	}
	wantRemove := []string{target.Path, codexStatePath(target.Path), codexCatalogPath(target.Path)}
	if strings.Join(artifactPaths(removed), ",") != strings.Join(wantRemove, ",") {
		t.Fatalf("remove order = %v, want %v", artifactPaths(removed), wantRemove)
	}

	// An unchanged catalog is not an artifact at all, so a converged target
	// performs no writes.
	unchanged, err := codexArtifactsForDesiredState(
		target, configBefore, configBefore.Data, platform.FileSnapshot{Exists: true, Data: []byte("state"), SHA256: platform.SHA256([]byte("state")), Mode: 0o600}, []byte("state"),
		catalogBefore, catalogBefore,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged) != 0 {
		t.Fatalf("converged target produced artifacts %v", artifactPaths(unchanged))
	}
}

func artifactPaths(artifacts []codexPreparedArtifact) []string {
	paths := make([]string, 0, len(artifacts))
	for _, artifact := range artifacts {
		paths = append(paths, artifact.path)
	}
	return paths
}

// TestReconcileConfigsRollsBackConfigStateAndCatalogTogether keeps the three
// artifacts one transaction: a partial projection would leave a configuration
// and a catalog that disagree about which models exist.
func TestReconcileConfigsRollsBackConfigStateAndCatalogTogether(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol")
	original := "model_provider = \"native\"\nuser_setting = true\n"
	path := writeCodexTestConfig(t, original)
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")

	originalWrite := writeFileAtomicIfUnchanged
	originalExactWrite := writeFileAtomicExactModeIfUnchanged
	t.Cleanup(func() {
		writeFileAtomicIfUnchanged = originalWrite
		writeFileAtomicExactModeIfUnchanged = originalExactWrite
	})
	var written []string
	writeFileAtomicIfUnchanged = func(target string, expected platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
		written = append(written, target)
		if strings.HasSuffix(target, ".aigw-state.json") {
			return platform.FileSnapshot{}, fmt.Errorf("injected sidecar failure")
		}
		return originalWrite(target, expected, data, mode)
	}
	// The catalog is the one artifact written mode-exactly, so both writers have
	// to be observed for the assertion below to see it join the transaction.
	writeFileAtomicExactModeIfUnchanged = func(target string, expected platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
		written = append(written, target)
		return originalExactWrite(target, expected, data, mode)
	}
	_, err := ReconcileConfigs(nil, []TargetRef{target}, catalogTestRuntime("openai.gpt-5.6-sol"), catalogTestRuntime("openai.gpt-5.6-sol"), false)
	if err == nil || !strings.Contains(err.Error(), "rolled back") {
		t.Fatalf("ReconcileConfigs() error = %v", err)
	}
	// The catalog has to have been written for its absence below to mean it was
	// rolled back. Without this, a projection that left the catalog out of the
	// transaction entirely would satisfy every assertion that follows.
	if !slices.Contains(written, codexCatalogPath(path)) {
		t.Fatalf("the catalog never joined the transaction; writes = %v", written)
	}
	current, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(current) != original {
		t.Fatalf("config was not restored:\n%s", current)
	}
	if _, statErr := os.Stat(codexCatalogPath(path)); !os.IsNotExist(statErr) {
		t.Fatalf("catalog survived the rollback: %v", statErr)
	}
	if _, statErr := os.Stat(codexStatePath(path)); !os.IsNotExist(statErr) {
		t.Fatalf("sidecar survived the rollback: %v", statErr)
	}
}

// A catalog and a state file that are symbolic links whose bytes and mode
// still match the recorded projection stay converged, and a reconcile keeps
// the link and its bytes.
func TestReconcileConfigsKeepsConvergedLinks(t *testing.T) {
	stubCodexBundledCatalog(t, ExecutableIdentity{Version: "1.0.0", SHA256: "aaaa"}, "gpt-5.6-sol", "gpt-5.5")
	path := writeCodexTestConfig(t, "model_provider = \"native\"\nuser_setting = true\n")
	target := HomeTarget(path)
	target.Executable = filepath.Join(filepath.Dir(path), "codex")
	runtimeConfig := catalogTestRuntime("openai.gpt-5.6-sol")
	if _, err := ReconcileConfigs(nil, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
		t.Fatal(err)
	}
	dotfiles := filepath.Join(t.TempDir(), "dotfiles")
	if err := os.Mkdir(dotfiles, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"catalog", "state"} {
		t.Run(name, func(t *testing.T) {
			managed := codexCatalogPath(path)
			if name == "state" {
				managed = codexStatePath(path)
			}
			moved := filepath.Join(dotfiles, name)
			if err := os.Rename(managed, moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, managed); err != nil {
				t.Skipf("this platform does not allow symlinks here: %v", err)
			}
			t.Cleanup(func() {
				_ = os.Remove(managed)
				_ = os.Rename(moved, managed)
			})
			before, err := os.ReadFile(moved)
			if err != nil {
				t.Fatal(err)
			}
			plans, err := planCodexReconciliationTransition(process.Runner{}, []TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false)
			if err != nil {
				t.Fatal(err)
			}
			if len(plans) != 1 || plans[0].Action != ProjectionActionAlreadyConverged || len(plans[0].Effects) != 1 {
				t.Fatalf("linked %s is not converged: %+v", name, plans)
			}
			if _, err := ReconcileConfigs([]TargetRef{target}, []TargetRef{target}, runtimeConfig, runtimeConfig, false); err != nil {
				t.Fatal(err)
			}
			info, err := os.Lstat(managed)
			if err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("%s link after reconcile = %v, %v", name, info, err)
			}
			if after, err := os.ReadFile(moved); err != nil || !bytes.Equal(after, before) {
				t.Fatalf("linked %s after reconcile = %q, %v", name, after, err)
			}
		})
	}
}
