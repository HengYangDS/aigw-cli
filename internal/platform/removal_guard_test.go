package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A rollback to absence finds a dangling link that the preimage did not record.
// The link is newer state and stays as it is.
func TestRestoreToAbsenceRefusesALinkItDidNotRecord(t *testing.T) {
	path, target := linkedFile(t, "{}\n")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	err := Restore(path, FileSnapshot{}, FileSnapshot{}).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "postimage changed") {
		t.Fatalf("restore = %v, want a refusal of the link the postimage did not record", err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was changed: %v, %v", info, err)
	}
}

// A removal finds a dangling link where the preimage recorded a regular file.
// The link is newer state and stays as it is.
func TestRemoveFollowingRefusesADanglingLinkThePreimageDidNotRecord(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "gone.json"), path); err != nil {
		t.Fatal(err)
	}
	_, err = RemoveFileFollowingIfUnchanged(path, before)
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "preimage changed") {
		t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a refusal of the dangling link", err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the dangling link was changed: %v, %v", info, err)
	}
}

// The link was repointed after preparation. The removal refuses it and leaves
// both files and the link as they are.
func TestRemoveFollowingRefusesALinkRepointedAfterPreparation(t *testing.T) {
	path, first := linkedFile(t, "before\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(filepath.Dir(first), "other.json")
	if err := os.WriteFile(second, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second, path); err != nil {
		t.Fatal(err)
	}
	_, err = RemoveFileFollowingIfUnchanged(path, before)
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "preimage changed") {
		t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a refusal of the repointed link", err)
	}
	for _, kept := range []string{path, first, second} {
		if _, err := os.Lstat(kept); err != nil {
			t.Fatalf("%s did not stay: %v", kept, err)
		}
	}
}

// A regular file stands where the preimage recorded a link. The removal refuses
// it and leaves the file as it is.
func TestRemoveFollowingRefusesAFileWhereThePreimageRecordedALink(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = RemoveFileFollowingIfUnchanged(path, before)
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "preimage changed") {
		t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a refusal of the file at the path", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "before\n" {
		t.Fatalf("the file at the path = %q, %v", data, err)
	}
	if _, err := os.Lstat(target); err != nil {
		t.Fatalf("the link's target was removed: %v", err)
	}
}

// A guarded write through an unchanged link writes the file the link names and
// reports the postimage with the link's identity, which equals a later capture
// at the path.
func TestGuardedWriteThroughALinkReportsLinkIdentity(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	after, err := WriteFileAtomicIfUnchanged(path, before, []byte("after\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if after.LinkTarget != before.LinkTarget || after.LinkFile != before.LinkFile {
		t.Fatalf("postimage = %+v, want the link identity of %+v", after, before)
	}
	onDisk, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if !after.Equal(onDisk) {
		t.Fatalf("postimage = %+v, want the file on disk %+v", after, onDisk)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v, %v", info, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "after\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// The link was repointed after preparation to a file with the same bytes. The
// guarded write refuses it and leaves both files as they are.
func TestGuardedWriteRefusesARepointedLink(t *testing.T) {
	path, first := linkedFile(t, "before\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(filepath.Dir(first), "other.json")
	if err := os.WriteFile(second, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second, path); err != nil {
		t.Fatal(err)
	}
	_, err = WriteFileAtomicIfUnchanged(path, before, []byte("after\n"), 0o600)
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "preimage changed") {
		t.Fatalf("WriteFileAtomicIfUnchanged() error = %v, want a refusal of the repointed link", err)
	}
	for _, unchanged := range []string{first, second} {
		if data, err := os.ReadFile(unchanged); err != nil || string(data) != "before\n" {
			t.Fatalf("%s = %q, %v; want it unchanged", unchanged, data, err)
		}
	}
	if named, err := os.Readlink(path); err != nil || named != second {
		t.Fatalf("the link names %q, %v; want %s", named, err, second)
	}
}

// A regular file stands where the preimage recorded a link. The guarded write
// refuses it and leaves the file as it is.
func TestGuardedWriteRefusesAFileWhereThePreimageRecordedALink(t *testing.T) {
	path, target := linkedFile(t, "before\n")
	before, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("before\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = WriteFileAtomicIfUnchanged(path, before, []byte("after\n"), 0o600)
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "preimage changed") {
		t.Fatalf("WriteFileAtomicIfUnchanged() error = %v, want a refusal of the file at the path", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "before\n" {
		t.Fatalf("the file at the path = %q, %v", data, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "before\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// A replacement's postimage recorded a regular file, and a symbolic link to a
// file with the same bytes stands at the path when the rollback runs. The
// rollback refuses it and leaves the link as it is.
func TestRestoreRefusesALinkWhereThePostimageRecordedARegularFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings.json")
	after, err := WriteFileAtomicIfUnchanged(path, FileSnapshot{}, []byte("after\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other.json")
	if err := os.WriteFile(other, []byte("after\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, path); err != nil {
		t.Fatal(err)
	}
	err = Restore(path, FileSnapshot{}, after).Err
	if failed, ok := errors.AsType[*FileError](err); !ok || !failed.Changed || !strings.Contains(failed.Error(), "postimage changed") {
		t.Fatalf("restore = %v, want a refusal of the link at the path", err)
	}
	if named, err := os.Readlink(path); err != nil || named != other {
		t.Fatalf("the link names %q, %v; want %s", named, err, other)
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != "after\n" {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}
