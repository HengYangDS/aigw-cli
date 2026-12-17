package program

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRollbackPathCallersRefuseAPathWithoutAFolder pins each caller that
// derives a rollback copy beside an operator-named program: a bare program
// name is refused rather than placing the copy in the working directory.
func TestRollbackPathCallersRefuseAPathWithoutAFolder(t *testing.T) {
	const bare = "aigw"
	if _, err := PlanUninstall(bare); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("PlanUninstall(%q) = %v", bare, err)
	}
	if err := Uninstall(bare); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("Uninstall(%q) = %v", bare, err)
	}
	if err := RefuseDirectories(bare); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("RefuseDirectories(%q) = %v", bare, err)
	}
	source := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(source, []byte("program"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := PlanInstall(source, bare); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("PlanInstall(%q) = %v", bare, err)
	}
	updater := Updater{Executable: bare}
	if _, err := updater.Rollback(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("Rollback(%q) = %v", bare, err)
	}
	if _, err := updater.replacePortableBinary(t.Context(), []byte("data")); err == nil || !strings.Contains(err.Error(), "has no folder") {
		t.Fatalf("replacePortableBinary(%q) = %v", bare, err)
	}
}

// TestRelativeTargetWithAFolderInstallsBesideItsOwnFolder keeps `--path
// ./aigw` working: the rollback copy is derived from the path as given, which
// names a folder, not from the cleaned name.
func TestRelativeTargetWithAFolderInstallsBesideItsOwnFolder(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.WriteFile(source, []byte("current"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	plan, err := PlanInstall(source, "./aigw")
	if err != nil || plan.Path != "aigw" || plan.Rollback != "" {
		t.Fatalf("PlanInstall(./aigw) = %+v, %v", plan, err)
	}
	if err := os.WriteFile(filepath.Join(root, "aigw"), []byte("previous"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Install(source, "./aigw"); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "aigw")); err != nil || string(data) != "current" {
		t.Fatalf("installed program = %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, ".aigw.previous")); err != nil || string(data) != "previous" {
		t.Fatalf("rollback copy = %q, %v", data, err)
	}
}

// TestInspectInstallationResolvesABareProgramNameBesideItsAbsoluteFolder
// keeps inspection of a relative program name working: it makes the path
// absolute before it derives the rollback copy.
func TestInspectInstallationResolvesABareProgramNameBesideItsAbsoluteFolder(t *testing.T) {
	root := t.TempDir()
	program := filepath.Join(root, "aigw")
	previous := mustRollbackPath(t, program)
	for path, content := range map[string]string{program: "current", previous: "previous"} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	installation, err := InspectInstallation("aigw", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(previous)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(installation.CommandPath) || installation.Rollback == nil || installation.Rollback.Path != resolved {
		t.Fatalf("inspection = %+v; want absolute command and rollback %s", installation, resolved)
	}
}
