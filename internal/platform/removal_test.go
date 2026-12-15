package platform

import (
	"os"
	"path/filepath"
	"testing"
)

// linkedFile makes target hold data and path a symbolic link to it, the
// dotfiles shape: the file lives in another folder and the configured path
// names it through a link.
func linkedFile(t *testing.T, data string) (path, target string) {
	t.Helper()
	root := t.TempDir()
	target = filepath.Join(root, "dotfiles", "settings.json")
	path = filepath.Join(root, "home", "settings.json")
	for _, folder := range []string{filepath.Dir(target), filepath.Dir(path)} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(target, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	return path, target
}

// A removal through a link removes the file the link names and then the link,
// so AIGW's content does not survive a withdrawal and no dangling link refuses
// the next write.
func TestRemoveFollowingRemovesTheFileAndItsLink(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveFileFollowingIfUnchanged(path, before); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{path, target} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s survived the removal: %v", gone, err)
		}
	}
}

// The credential store's removal is the stricter one: it removes the path as
// given and never the file that a link there names.
func TestRemoveIfUnchangedRemovesALinkAsGiven(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveFileIfUnchanged(path, before); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the link survived: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "{}\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// A rollback that restores absence removes the file a link names and the link,
// as a withdrawal does.
func TestRestoreToAbsenceBehindALinkLeavesNoLink(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	postimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, FileSnapshot{}, postimage).Err; err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{path, target} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s survived the rollback: %v", gone, err)
		}
	}
}

// A rollback that restores content writes through the link, which stays.
func TestRestoreThroughALinkKeepsTheLink(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("after\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	postimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v, %v", info, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "before\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}
