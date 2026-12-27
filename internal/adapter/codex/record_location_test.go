package codex

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
)

// A target through a symbolic link keeps AIGW's record beside the resolved
// file, so the projection and its inspection read one record, and a target
// named both ways shares it.
func TestASymlinkedTargetReadsTheRecordThatItsProjectionWrote(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "work", "codex.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	writeCodexFixture(t, file, "model = \"gpt-native\"\n")
	alias := filepath.Join(dir, "alias.toml")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := codexRecordPath(alias), codexStatePath(resolved); got != want {
		t.Fatalf("the record of the alias = %s, want %s", got, want)
	}
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(alias)}, atomicTestRuntime(), atomicTestRuntime(), false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(alias, atomicTestRuntime()); err != nil {
		t.Fatalf("inspecting the alias after its projection = %v", err)
	}
	if err := ValidateConfig(file, atomicTestRuntime()); err != nil {
		t.Fatalf("inspecting the file file after the alias's projection = %v", err)
	}
	if _, err := os.Lstat(codexStatePath(alias)); !os.IsNotExist(err) {
		t.Fatalf("a second record beside the link: %v", err)
	}
}

// A record that 0.6.1 kept beside a symbolic link is read in place, and the
// next write moves it beside the resolved file and removes the old one. A
// move whose removal fails restores both, so no record is lost.
func TestAWriteMovesARecordLeftBesideALink(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "work", "codex.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	writeCodexFixture(t, file, "model = \"gpt-native\"\n")
	alias := filepath.Join(dir, "alias.toml")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		t.Fatal(err)
	}
	runtime := atomicTestRuntime()
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(alias)}, runtime, runtime, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(codexStatePath(resolved), codexStatePath(alias)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(alias, runtime); err != nil {
		t.Fatalf("the record beside the link was not read: %v", err)
	}

	changed := runtime
	changed.UpstreamModel = "gpt-5.6-sol"
	original := removeFileIfUnchanged
	removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
		if path == codexStatePath(alias) {
			return platform.FileSnapshot{}, errors.New("removal failed")
		}
		return original(path, before)
	}
	if _, err := ReconcileConfigs([]TargetRef{HomeTarget(alias)}, []TargetRef{HomeTarget(alias)}, runtime, changed, true); err == nil {
		t.Fatal("a move whose removal failed passed")
	}
	removeFileIfUnchanged = original
	if _, err := os.Stat(codexStatePath(alias)); err != nil {
		t.Fatalf("a failed move lost the record beside the link: %v", err)
	}
	if _, err := os.Stat(codexStatePath(resolved)); !os.IsNotExist(err) {
		t.Fatalf("a failed move left a record beside the file: %v", err)
	}

	// The old record goes only once the new one is in place, so a crash
	// between the two steps leaves a record either way.
	removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
		if path == codexStatePath(alias) {
			if _, err := os.Stat(codexStatePath(resolved)); err != nil {
				t.Errorf("the record beside the link was removed before the new one existed: %v", err)
			}
		}
		return original(path, before)
	}
	t.Cleanup(func() { removeFileIfUnchanged = original })
	if _, err := ReconcileConfigs([]TargetRef{HomeTarget(alias)}, []TargetRef{HomeTarget(alias)}, runtime, changed, true); err != nil {
		t.Fatal(err)
	}
	removeFileIfUnchanged = original
	if _, err := os.Stat(codexStatePath(resolved)); err != nil {
		t.Fatalf("the write did not move the record beside the file: %v", err)
	}
	if _, err := os.Lstat(codexStatePath(alias)); !os.IsNotExist(err) {
		t.Fatalf("the write kept the record beside the link: %v", err)
	}
	if err := ValidateConfig(alias, changed); err != nil {
		t.Fatalf("inspection after the move = %v", err)
	}
}

// A configuration before sync converged one file's names keeps a legacy record
// that exists beside the link; the plan migrates it beside the resolved file
// and reports an update, because a pending migration is work even when the
// projection's contents already converged.
func TestAMergedTargetMigratesARecordLeftBesideTheLink(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "work", "codex.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	writeCodexFixture(t, file, "model = \"gpt-native\"\n")
	alias := filepath.Join(dir, "alias.toml")
	if err := os.Symlink(file, alias); err != nil {
		t.Skipf("symbolic links are unavailable: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		t.Fatal(err)
	}
	runtime := atomicTestRuntime()
	if _, err := ReconcileConfigs(nil, []TargetRef{HomeTarget(alias)}, runtime, runtime, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(codexStatePath(resolved), codexStatePath(alias)); err != nil {
		t.Fatal(err)
	}
	before := []TargetRef{HomeTarget(alias), HomeTarget(resolved)}
	after := []TargetRef{HomeTarget(resolved)}
	plans, err := planCodexReconciliationTransition(process.Runner{}, before, after, runtime, runtime, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Action != ProjectionActionUpdate {
		t.Fatalf("plan of a converged target with a legacy record = %#v, want one update", plans)
	}
	if _, err := ReconcileConfigs(before, after, runtime, runtime, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(codexStatePath(resolved)); err != nil {
		t.Fatalf("the plan did not move the record beside the resolved file: %v", err)
	}
	if _, err := os.Lstat(codexStatePath(alias)); !os.IsNotExist(err) {
		t.Fatalf("the legacy record beside the link was kept: %v", err)
	}
	if plans, err := planCodexReconciliationTransition(process.Runner{}, after, after, runtime, runtime, false); err != nil {
		t.Fatal(err)
	} else if len(plans) != 1 || plans[0].Action != ProjectionActionAlreadyConverged {
		t.Fatalf("plan after the migration = %#v, want already converged", plans)
	}
}

// A legacy record that cannot be read, or an unexpected record that appears
// beside the resolved file, refuses the transition instead of writing over it.
func TestAnUnreadableOrUnexpectedLegacyRecordIsAnError(t *testing.T) {
	legacy := func(t *testing.T) (alias, resolved string, runtime, changed domain.Runtime, refs []TargetRef) {
		t.Helper()
		dir := t.TempDir()
		file := filepath.Join(dir, "work", "codex.toml")
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		writeCodexFixture(t, file, "model = \"gpt-native\"\n")
		alias = filepath.Join(dir, "alias.toml")
		if err := os.Symlink(file, alias); err != nil {
			t.Skipf("symbolic links are unavailable: %v", err)
		}
		var err error
		if resolved, err = filepath.EvalSymlinks(file); err != nil {
			t.Fatal(err)
		}
		runtime = atomicTestRuntime()
		changed = runtime
		changed.UpstreamModel = "gpt-5.6-sol"
		refs = []TargetRef{HomeTarget(alias)}
		if _, err := ReconcileConfigs(nil, refs, runtime, runtime, false); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(codexStatePath(resolved), codexStatePath(alias)); err != nil {
			t.Fatal(err)
		}
		return alias, resolved, runtime, changed, refs
	}
	t.Run("unreadable legacy record", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads a file without its read permission")
		}
		alias, _, runtime, changed, refs := legacy(t)
		if err := os.Chmod(codexStatePath(alias), 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(codexStatePath(alias), 0o600) })
		if _, err := ReconcileConfigs(refs, refs, runtime, changed, false); err == nil {
			t.Fatal("a legacy record that cannot be read was treated as absent")
		}
	})
	t.Run("unexpected legacy record", func(t *testing.T) {
		alias, _, runtime, changed, refs := legacy(t)
		if err := os.WriteFile(codexStatePath(alias), []byte("not a record\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReconcileConfigs(refs, refs, runtime, changed, false); err == nil {
			t.Fatal("an unexpected legacy record was treated as absent")
		}
	})
	t.Run("record beside the resolved file too", func(t *testing.T) {
		alias, resolved, _, _, _ := legacy(t)
		if err := os.WriteFile(codexStatePath(resolved), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		stateBefore, err := platform.CaptureFileSnapshot(codexStatePath(alias))
		if err != nil {
			t.Fatal(err)
		}
		ref := TargetRef{SurfaceID: string(HomeDefault), Path: resolved, configured: alias}
		ref.statePath = codexStatePath(alias)
		desired := []byte("{\"projection_mode\":\"full-selection\"}\n")
		if _, err := codexArtifactsForDesiredState(ref, platform.FileSnapshot{}, nil, stateBefore, desired, platform.FileSnapshot{}, platform.FileSnapshot{}); err == nil {
			t.Fatal("a record beside the resolved file was overwritten by a legacy one")
		}
	})
}
