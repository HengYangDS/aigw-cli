package claudedesktop

import (
	"os"
	"path/filepath"
	"testing"
)

// A library file that is a symbolic link is written through the file that it
// names, and a rollback follows it as well.
func TestProjectionWritesAndRestoresThroughLinks(t *testing.T) {
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	target := filepath.Join(root, "dotfiles", "claude_desktop_config.json")
	writeJSON(t, target, map[string]any{"deploymentMode": "1p"})
	if err := os.MkdirAll(filepath.Dir(paths.StandardConfig), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, paths.StandardConfig); err != nil {
		t.Fatal(err)
	}
	desired := Desired{
		BaseURL:              "https://gateway.example.test/v1",
		CredentialExecutable: filepath.Join(root, "aigw"),
		CredentialArguments:  []string{"credential", "claude-desktop", "fingerprint"},
		Models:               []Model{{Name: "claude-fable-5-1", Label: "Fable 5.1"}},
	}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	requireJSONValues(t, paths.StandardConfig, map[string]any{"deploymentMode": "3p"})
	requireLink(t, paths.StandardConfig)

	if err := receipt.Rollback(); err != nil {
		t.Fatal(err)
	}
	requireJSONValues(t, paths.StandardConfig, map[string]any{"deploymentMode": "1p"})
	requireLink(t, paths.StandardConfig)
}

// requireLink fails unless path is still a symbolic link.
func requireLink(t *testing.T, path string) {
	t.Helper()
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s is not a link: %v, %v", path, info, err)
	}
}
