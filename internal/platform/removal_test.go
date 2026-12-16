package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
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

// A file removed outside AIGW leaves its link leading nowhere. A removal takes
// the link and reports absence, so the commit that invalidates a checkpoint
// still succeeds when the checkpoint's target was cleaned away.
func TestRemoveFollowingClearsALinkThatAlreadyLeadsNowhere(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	snapshot, err := RemoveFileFollowingIfUnchanged(path, before)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Exists {
		t.Fatalf("the removal reported a file that is gone: %+v", snapshot)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the link survived: %v", err)
	}
}

// A rollback to absence clears a link whose target is already gone, so the path
// is clear for the next write.
func TestRestoreToAbsenceClearsALinkThatAlreadyLeadsNowhere(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, FileSnapshot{}, FileSnapshot{}).Err; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("the link survived: %v", err)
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

// A removal through a link takes both, so the rollback of that removal puts
// both back: the link as it was, and the file it named with its bytes.
func TestRestoreAfterRemovalThroughALinkPutsBothBack(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if preimage.LinkTarget != target || !preimage.Exists {
		t.Fatalf("the preimage = %+v, want the link to %s and its file", preimage, target)
	}
	if resolved, err := CaptureFileSnapshot(target); err != nil || resolved.LinkTarget != "" {
		t.Fatalf("a capture at the resolved path recorded a link: %+v, %v", resolved, err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the rollback left no link at %s: %v, %v", path, info, err)
	}
	if named, err := os.Readlink(path); err != nil || named != target {
		t.Fatalf("the restored link names %q, %v; want %s", named, err, target)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "before\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// A preimage whose link led nowhere is restored as that link, and the rollback
// creates no file at what it names.
func TestRestoreOfALinkThatLedNowhereLeavesTheLinkWithoutAFile(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	preimage, err := CaptureFileSnapshot(path)
	if err != nil || preimage.Exists || preimage.LinkTarget != target {
		t.Fatalf("the preimage = %+v, %v; want the link that leads nowhere", preimage, err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the rollback left no link at %s: %v, %v", path, info, err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("the rollback created a file at %s: %v", target, err)
	}
}

// The links between the path and the file may form a chain, and a removal
// takes the file at its end and the link at the path, which leaves the middle
// link leading nowhere. The rollback still writes the recorded bytes, at the
// file the capture resolved.
func TestRestoreAfterRemovalThroughAChainOfLinksPutsBothBack(t *testing.T) {
	root := t.TempDir()
	middle := filepath.Join(root, "dotfiles", "linked.json")
	final := filepath.Join(root, "dotfiles", "settings.json")
	path := filepath.Join(root, "home", "settings.json")
	for _, folder := range []string{filepath.Dir(final), filepath.Dir(path)} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(final, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(final, middle); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(middle, path); err != nil {
		t.Fatal(err)
	}
	canonical, err := CanonicalPath(final)
	if err != nil {
		t.Fatal(err)
	}
	preimage, err := CaptureFileSnapshot(path)
	if err != nil || preimage.LinkTarget != middle || preimage.LinkFile != canonical {
		t.Fatalf("the preimage = %+v, %v; want the chain to %s", preimage, err, canonical)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	if named, err := os.Readlink(path); err != nil || named != middle {
		t.Fatalf("the restored link names %q, %v; want %s", named, err, middle)
	}
	if data, err := os.ReadFile(final); err != nil || string(data) != "before\n" {
		t.Fatalf("the end of the chain = %q, %v", data, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "before\n" {
		t.Fatalf("the path reads %q, %v", data, err)
	}
}

// A relative link, as a dotfiles manager writes it, is restored with its own
// text, so the link still means the same file wherever the folder stood.
func TestRestoreKeepsARelativeLinkRelative(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "dotfiles", "settings.json")
	path := filepath.Join(root, "home", "settings.json")
	for _, folder := range []string{filepath.Dir(target), filepath.Dir(path)} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(target, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../dotfiles/settings.json", path); err != nil {
		t.Fatal(err)
	}
	preimage, err := CaptureFileSnapshot(path)
	if err != nil || preimage.LinkTarget != "../dotfiles/settings.json" {
		t.Fatalf("the preimage = %+v, %v; want the relative link", preimage, err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	if named, err := os.Readlink(path); err != nil || named != "../dotfiles/settings.json" {
		t.Fatalf("the restored link names %q, %v; want the relative link unchanged", named, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "before\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// Someone wrote the file after the removal. The rollback keeps those bytes and
// reports the refusal, rather than overwrite state that the transaction never
// read.
func TestRestoreRefusesAFileWrittenAfterTheRemoval(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("newer\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, preimage, postimage).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "changed after the removal") {
		t.Fatalf("restore = %v, want a refusal to overwrite newer state", err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "newer\n" {
		t.Fatalf("the rollback overwrote the newer file: %q, %v", data, err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("a rollback that refused still changed the path: %v", err)
	}
}

// Someone put a regular file where the preimage recorded a link. The rollback
// refuses it, as it refuses any path that no longer holds the removal's
// postimage, and writes nothing at what the link used to name.
func TestRestoreRefusesAFilePutAtThePath(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("theirs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, preimage, postimage).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed {
		t.Fatalf("restore = %v, want a refusal of the file at the path", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "theirs\n" {
		t.Fatalf("the rollback overwrote the file at the path: %q, %v", data, err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("the rollback wrote the link's file: %v", err)
	}
}

// A preimage without the resolved file, as one recorded before the snapshot
// kept it, still restores a link one step deep by resolving its own text.
func TestRestoreResolvesTheLinkWhenTheSnapshotHasNoFile(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	preimage.LinkFile = ""
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(path, preimage, postimage).Err; err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "before\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
	if named, err := os.Readlink(path); err != nil || named != target {
		t.Fatalf("the restored link names %q, %v; want %s", named, err, target)
	}
}

// Someone put a link of their own at the path after the removal. The rollback
// does not take it for the one it recorded, and does not write its file.
func TestRestoreRefusesALinkLeftBySomeoneElse(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := filepath.Join(filepath.Dir(path), "elsewhere.json")
	if err := os.Symlink(elsewhere, path); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, preimage, postimage).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "now names") {
		t.Fatalf("restore = %v, want a refusal of the foreign link", err)
	}
	if named, err := os.Readlink(path); err != nil || named != elsewhere {
		t.Fatalf("the foreign link was replaced: %q, %v", named, err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("the rollback wrote the file of a foreign link: %v", err)
	}
}

// A link between the path and the file is re-pointed after the removal. The
// rollback writes the recorded file but cannot make the path lead to it
// again, so it reports that instead of claiming the preimage is restored.
func TestRestoreReportsARetargetedIntermediateLink(t *testing.T) {
	root := t.TempDir()
	middle := filepath.Join(root, "dotfiles", "linked.json")
	final := filepath.Join(root, "dotfiles", "settings.json")
	other := filepath.Join(root, "dotfiles", "other.json")
	path := filepath.Join(root, "home", "settings.json")
	for _, folder := range []string{filepath.Dir(final), filepath.Dir(path)} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(final, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(final, middle); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(middle, path); err != nil {
		t.Fatal(err)
	}
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	postimage, err := RemoveFileFollowingIfUnchanged(path, preimage)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(middle); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("theirs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, middle); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, preimage, postimage).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "no longer leads to") {
		t.Fatalf("restore = %v, want the retargeted link reported", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "theirs\n" {
		t.Fatalf("the path reads %q, %v; want the file the middle link now names", data, err)
	}
}

// A write through a link, and someone then replaced the link with a regular
// file holding exactly what was written. The rollback refuses the file at the
// path instead of writing through it.
func TestRestoreRefusesAFileHoldingThePostimage(t *testing.T) {
	path, _ := linkedFile(t, "before\n")
	preimage, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	written := []byte("after\n")
	postimage, err := WriteFileAtomicIfUnchanged(path, preimage, written, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, written, 0o600); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, preimage, postimage).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "a file stands at") {
		t.Fatalf("restore = %v, want the file at the path refused", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "after\n" {
		t.Fatalf("the rollback wrote through the file at the path: %q, %v", data, err)
	}
}
