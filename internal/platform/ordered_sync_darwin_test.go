//go:build darwin

package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// A regular file takes the barrier, and a replacement through it ends with the
// new bytes in place.
func TestAReplacementFlushesItsFileWithABarrier(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "ordered-*")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if _, err := file.WriteString("bytes"); err != nil {
		t.Fatal(err)
	}
	if err := orderedSync(file); err != nil {
		t.Fatalf("barrier on a regular file: %v", err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := WriteFileAtomic(target, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "new" {
		t.Fatalf("replaced target = %q, %v", data, err)
	}
}

// When the barrier fails, the flush that it replaces runs and its error is the
// one reported: a pipe refuses both, and a closed file refuses before either.
func TestAFailedBarrierReportsTheFlushItReplaces(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close(); _ = writer.Close() }()
	err = orderedSync(writer)
	if failure, ok := errors.AsType[*fs.PathError](err); !ok || failure.Op != "sync" || !errors.Is(err, syscall.EBADF) {
		t.Fatalf("flush of a pipe = %v, want Sync's bad file descriptor", err)
	}
	closed, err := os.CreateTemp(t.TempDir(), "closed-*")
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := orderedSync(closed); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("flush of a closed file = %v, want %v", err, os.ErrClosed)
	}
	standIn := &failingTemporaryFile{syncErr: errors.New("stand-in flush failed")}
	if err := orderedSync(standIn); !errors.Is(err, standIn.syncErr) {
		t.Fatalf("flush of a file without a descriptor = %v, want its own Sync", err)
	}
}
