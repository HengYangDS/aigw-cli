package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failingSnapshotFile struct {
	readErr error
	statErr error
	closed  bool
}

type failingTemporaryFile struct {
	name     string
	writeErr error
	chmodErr error
	syncErr  error
	closeErr error
	closes   int
}

func (file *failingTemporaryFile) Name() string { return file.name }

func (file *failingTemporaryFile) Write(value []byte) (int, error) {
	if file.writeErr != nil {
		return 0, file.writeErr
	}
	return len(value), nil
}

func (file *failingTemporaryFile) Chmod(os.FileMode) error { return file.chmodErr }

func (file *failingTemporaryFile) Sync() error { return file.syncErr }

func (file *failingTemporaryFile) Close() error {
	file.closes++
	return file.closeErr
}

func (file *failingSnapshotFile) Read([]byte) (int, error) {
	if file.readErr != nil {
		return 0, file.readErr
	}
	return 0, io.EOF
}

func (file *failingSnapshotFile) Stat() (os.FileInfo, error) {
	return nil, file.statErr
}

func (file *failingSnapshotFile) Close() error {
	file.closed = true
	return nil
}

func TestCaptureOpenedFileSurfacesReadAndStatErrors(t *testing.T) {
	tests := []struct {
		name    string
		file    *failingSnapshotFile
		message string
	}{
		{name: "read", file: &failingSnapshotFile{readErr: errors.New("read failure")}, message: "read fixture"},
		{name: "stat", file: &failingSnapshotFile{statErr: errors.New("stat failure")}, message: "inspect fixture"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := captureOpenedFile("fixture", test.file); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("captureOpenedFile() error = %v, want %q", err, test.message)
			}
			if !test.file.closed {
				t.Fatal("captureOpenedFile did not close its file")
			}
		})
	}
}

func TestCommitTemporaryFileSurfacesDeterministicStageErrors(t *testing.T) {
	tests := []struct {
		name    string
		file    *failingTemporaryFile
		message string
	}{
		{name: "write", file: &failingTemporaryFile{writeErr: errors.New("write failure")}, message: "write temporary file"},
		{name: "chmod", file: &failingTemporaryFile{chmodErr: errors.New("chmod failure")}, message: "set temporary mode"},
		{name: "sync", file: &failingTemporaryFile{syncErr: errors.New("sync failure")}, message: "sync temporary file"},
		{name: "close", file: &failingTemporaryFile{closeErr: errors.New("close failure")}, message: "close temporary file"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := commitTemporaryFile(test.file, "target", []byte("data"), 0o600); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("commitTemporaryFile() error = %v, want %q", err, test.message)
			}
			if test.file.closes != 1 {
				t.Fatalf("temporary handle close count = %d, want one", test.file.closes)
			}
		})
	}
}

func TestCommitTemporaryFilePreservesWriteAndCloseFailures(t *testing.T) {
	writeErr, closeErr := errors.New("write failed"), errors.New("close failed")
	file := &failingTemporaryFile{writeErr: writeErr, closeErr: closeErr}
	err := commitTemporaryFile(file, "target", []byte("data"), 0o600)
	if !errors.Is(err, writeErr) || !errors.Is(err, closeErr) || file.closes != 1 {
		t.Fatalf("write and close outcomes were lost: closes=%d, %v", file.closes, err)
	}
}

func TestAtomicWriteRemovesOnlyItsFailedStagingFile(t *testing.T) {
	root := t.TempDir()
	target, foreign := filepath.Join(root, "target"), filepath.Join(root, "operator-file")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, []byte("preserved"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(target, []byte("replacement"), 0o600); err == nil {
		t.Fatal("file unexpectedly replaced the target directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("failed write left temporary files: %v, %v", entries, err)
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "preserved" {
		t.Fatalf("failed write changed foreign file: %q, %v", data, err)
	}
}

func TestGuardedRemovalSurfacesDeterministicRemoveErrors(t *testing.T) {
	path := t.TempDir() + "/file"
	if err := os.WriteFile(path, []byte("prepared"), 0o600); err != nil {
		t.Fatal(err)
	}
	prepared, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	remove := func(string) error { return errors.New("remove failure") }
	if _, err := removeFileIfUnchanged(path, prepared, remove); err == nil || !strings.Contains(err.Error(), "remove failure") {
		t.Fatalf("removeFileIfUnchanged() error = %v, want remove failure", err)
	}

	absent := FileSnapshot{}
	if err := restoreFileAtomicIfPostimage(path, absent, prepared, remove); err == nil || !strings.Contains(err.Error(), "remove failure") {
		t.Fatalf("restoreFileAtomicIfPostimage() error = %v, want remove failure", err)
	}
}

func TestGuardedRemovalAcceptsAlreadyAbsentState(t *testing.T) {
	path := t.TempDir() + "/absent"
	removeCalled := false
	remove := func(string) error {
		removeCalled = true
		return nil
	}
	if _, err := removeFileIfUnchanged(path, FileSnapshot{}, remove); err != nil {
		t.Fatal(err)
	}
	if removeCalled {
		t.Fatal("removeFileIfUnchanged called remove for an already absent file")
	}
	if err := restoreFileAtomicIfPostimage(path, FileSnapshot{}, FileSnapshot{}, remove); err != nil {
		t.Fatal(err)
	}
	if removeCalled {
		t.Fatal("restoreFileAtomicIfPostimage called remove for an already absent file")
	}
}

func TestGuardedWriteSurfacesDeterministicWriteError(t *testing.T) {
	path := t.TempDir() + "/file"
	expected, err := CaptureFileSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	write := func(string, []byte, os.FileMode) error { return errors.New("write failure") }
	if _, err := writeFileAtomicIfUnchanged(path, expected, []byte("desired"), 0o600, false, write); err == nil || !strings.Contains(err.Error(), "write failure") {
		t.Fatalf("writeFileAtomicIfUnchanged() error = %v, want write failure", err)
	}
}

// failFolderFlush replaces the folder flush until the test ends, so each test
// sees the operation report a flush that failed.
func failFolderFlush(t *testing.T, err error) {
	t.Helper()
	original := syncDirectory
	t.Cleanup(func() { syncDirectory = original })
	syncDirectory = func(string) error { return err }
}

func requireCommittedFlushAt(t *testing.T, err, flushErr error, path string) {
	t.Helper()
	var fileErr *FileError
	if !errors.Is(err, flushErr) || !errors.Is(err, ErrCommitted) || !errors.As(err, &fileErr) || fileErr.Path != path {
		t.Fatalf("error = %v, want a committed flush failure at %s", err, path)
	}
}

func TestFolderFlushFailureIsReportedAtTheTarget(t *testing.T) {
	flushErr := errors.New("flush failure")
	t.Run("replacement", func(t *testing.T) {
		failFolderFlush(t, flushErr)
		target := filepath.Join(t.TempDir(), "file")
		err := WriteFileAtomic(target, []byte("new"), 0o600)
		if !errors.Is(err, flushErr) || !errors.Is(err, ErrCommitted) || !strings.Contains(err.Error(), target) {
			t.Fatalf("WriteFileAtomic() error = %v, want a committed flush failure naming %s", err, target)
		}
	})
	t.Run("removal", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(path, []byte("prepared"), 0o600); err != nil {
			t.Fatal(err)
		}
		prepared, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		failFolderFlush(t, flushErr)
		_, err = RemoveFileIfUnchanged(path, prepared)
		requireCommittedFlushAt(t, err, flushErr, path)
	})
	t.Run("dangling link", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), path); err != nil {
			t.Fatal(err)
		}
		prepared, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		failFolderFlush(t, flushErr)
		after, err := RemoveFileFollowingIfUnchanged(path, prepared)
		requireCommittedFlushAt(t, err, flushErr, path)
		if !after.Equal(FileSnapshot{}) {
			t.Fatalf("postimage = %+v, want absence", after)
		}
	})
	t.Run("restored link", func(t *testing.T) {
		// A link that already led nowhere restores without writing a file
		// first, so only the flush after the restored link can fail here.
		path, target := linkedFile(t, "prepared")
		if err := os.Remove(target); err != nil {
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
		failFolderFlush(t, flushErr)
		err = RestoreFileAtomicIfPostimage(path, preimage, postimage)
		requireCommittedFlushAt(t, err, flushErr, path)
		if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("the restored link is not at %s: %v, %v", path, info, err)
		}
	})
	t.Run("removed postimage", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(path, []byte("written"), 0o600); err != nil {
			t.Fatal(err)
		}
		postimage, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		failFolderFlush(t, flushErr)
		err = RestoreFileAtomicIfPostimage(path, FileSnapshot{}, postimage)
		requireCommittedFlushAt(t, err, flushErr, path)
	})
}

func TestReplacementFlushesTheFolderOfItsTarget(t *testing.T) {
	original := syncDirectory
	t.Cleanup(func() { syncDirectory = original })
	var flushed []string
	syncDirectory = func(dir string) error {
		flushed = append(flushed, dir)
		return original(dir)
	}
	target := filepath.Join(t.TempDir(), "file")
	if err := WriteFileAtomic(target, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if len(flushed) != 1 || flushed[0] != filepath.Dir(target) {
		t.Fatalf("flushed folders = %v, want [%s]", flushed, filepath.Dir(target))
	}
}

func TestReplacementLeavesAnotherWritersStagingFile(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	for name, write := range map[string]func(string) error{
		".aigw-write-other":  func(path string) error { return os.WriteFile(path, []byte("other writer"), 0o600) },
		"operator-file":      func(path string) error { return os.WriteFile(path, []byte("kept"), 0o600) },
		".aigw-write-link":   func(path string) error { return os.Symlink(target, path) },
		".aigw-write-folder": func(path string) error { return os.Mkdir(path, 0o700) },
	} {
		if err := write(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteFileAtomic(target, []byte("replacement"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, wantType := range map[string]os.FileMode{".aigw-write-other": 0, "operator-file": 0, ".aigw-write-link": os.ModeSymlink, ".aigw-write-folder": os.ModeDir} {
		info, err := os.Lstat(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("%s did not stay: %v", name, err)
		}
		if info.Mode().Type() != wantType {
			t.Fatalf("%s mode = %v, want %v", name, info.Mode(), wantType)
		}
	}
	if data, err := os.ReadFile(filepath.Join(root, ".aigw-write-other")); err != nil || string(data) != "other writer" {
		t.Fatalf("the other writer's staging file = %q, %v", data, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "replacement" {
		t.Fatalf("replacement = %q, %v", data, err)
	}
}

func TestFailedReplacementLeavesAnotherWritersStagingFile(t *testing.T) {
	root := t.TempDir()
	leftover := filepath.Join(root, ".aigw-write-other")
	if err := os.WriteFile(leftover, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(target, []byte("new"), 0o600); err == nil {
		t.Fatal("write unexpectedly replaced the target directory")
	}
	if data, err := os.ReadFile(leftover); err != nil || string(data) != "partial" {
		t.Fatalf("the other writer's staging file changed: %q, %v", data, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("failed write left temporary files: %v, %v", entries, err)
	}
}

func TestCommittedGuardedWriteReportsPostimage(t *testing.T) {
	flushErr := errors.New("flush failure")
	original := syncDirectory
	t.Cleanup(func() { syncDirectory = original })
	t.Run("regular file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
			t.Fatal(err)
		}
		before, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		syncDirectory = func(string) error { return flushErr }
		after, err := WriteFileAtomicIfUnchanged(path, before, []byte("after"), 0o600)
		syncDirectory = original
		if !errors.Is(err, ErrCommitted) || !errors.Is(err, flushErr) {
			t.Fatalf("WriteFileAtomicIfUnchanged() error = %v, want a committed flush failure", err)
		}
		var fileErr *FileError
		if !errors.As(err, &fileErr) || fileErr.Path != path || fileErr.Changed {
			t.Fatalf("error = %v, want a FileError naming %s", err, path)
		}
		onDisk, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		if !after.Equal(onDisk) || string(after.Data) != "after" {
			t.Fatalf("postimage = %+v, want the file on disk %+v", after, onDisk)
		}
		if err := RestoreFileAtomicIfPostimage(path, before, after); err != nil {
			t.Fatalf("restore after committed write: %v", err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "before" {
			t.Fatalf("restored file = %q, %v", data, err)
		}
	})
	t.Run("link", func(t *testing.T) {
		path, _ := linkedFile(t, "before\n")
		before, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		syncDirectory = func(string) error { return flushErr }
		after, err := WriteFileAtomicIfUnchanged(path, before, []byte("after\n"), 0o600)
		syncDirectory = original
		if !errors.Is(err, ErrCommitted) {
			t.Fatalf("WriteFileAtomicIfUnchanged() error = %v, want a committed flush failure", err)
		}
		onDisk, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		if after.LinkTarget != before.LinkTarget || !after.Equal(onDisk) {
			t.Fatalf("postimage = %+v, want the link identity of %+v", after, before)
		}
		if err := RestoreFileAtomicIfPostimage(path, before, after); err != nil {
			t.Fatalf("restore after committed write through a link: %v", err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "before\n" {
			t.Fatalf("restored file = %q, %v", data, err)
		}
	})
}

func TestCommittedRemovalReportsPostimage(t *testing.T) {
	flushErr := errors.New("flush failure")
	original := syncDirectory
	t.Cleanup(func() { syncDirectory = original })
	t.Run("file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(path, []byte("prepared"), 0o600); err != nil {
			t.Fatal(err)
		}
		before, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		syncDirectory = func(string) error { return flushErr }
		after, err := RemoveFileFollowingIfUnchanged(path, before)
		syncDirectory = original
		if !errors.Is(err, ErrCommitted) || !errors.Is(err, flushErr) {
			t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a committed flush failure", err)
		}
		if !after.Equal(FileSnapshot{}) {
			t.Fatalf("postimage = %+v, want absence", after)
		}
	})
	t.Run("link", func(t *testing.T) {
		path, _ := linkedFile(t, "prepared\n")
		before, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		syncDirectory = func(string) error { return flushErr }
		after, err := RemoveFileFollowingIfUnchanged(path, before)
		syncDirectory = original
		if !errors.Is(err, ErrCommitted) || !errors.Is(err, flushErr) {
			t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a committed flush failure", err)
		}
		if !after.Equal(FileSnapshot{}) {
			t.Fatalf("postimage = %+v, want absence", after)
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("link stayed after committed removal: %v", err)
		}
	})
	t.Run("link removal refused after the file was removed", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root removes entries from a read-only folder")
		}
		path, _ := linkedFile(t, "prepared\n")
		before, err := CaptureFileSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		folder := filepath.Dir(path)
		if err := os.Chmod(folder, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
		after, err := RemoveFileFollowingIfUnchanged(path, before)
		if !errors.Is(err, ErrCommitted) {
			t.Fatalf("RemoveFileFollowingIfUnchanged() error = %v, want a committed partial removal", err)
		}
		if after.LinkTarget != before.LinkTarget || after.Exists {
			t.Fatalf("postimage = %+v, want the dangling link %s", after, before.LinkTarget)
		}
		if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("link at %s = %v, %v; want it still there leading nowhere", path, info, err)
		}
		if err := os.Chmod(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := RestoreFileAtomicIfPostimage(path, before, after); err != nil {
			t.Fatalf("restore after a committed partial removal: %v", err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "prepared\n" {
			t.Fatalf("restored file = %q, %v", data, err)
		}
	})
}
