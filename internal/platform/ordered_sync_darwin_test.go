//go:build darwin

package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// answerFcntl replaces fcntl until the test ends: it records each command and
// answers with the next of answers, then issues the real command.
func answerFcntl(t *testing.T, answers ...error) *[]int {
	t.Helper()
	t.Cleanup(func() { fcntl = unix.FcntlInt })
	commands := []int{}
	fcntl = func(descriptor uintptr, command, argument int) (int, error) {
		commands = append(commands, command)
		if len(answers) > 0 {
			answer := answers[0]
			answers = answers[1:]
			return -1, answer
		}
		return unix.FcntlInt(descriptor, command, argument)
	}
	return &commands
}

func regularFile(t *testing.T) *os.File {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "ordered-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	if _, err := file.WriteString("bytes"); err != nil {
		t.Fatal(err)
	}
	return file
}

// A replacement flushes its file with one barrier, issued again only when a
// signal interrupts it, and ends with the new bytes in place.
func TestAReplacementFlushesItsFileWithABarrier(t *testing.T) {
	commands := answerFcntl(t)
	target := filepath.Join(t.TempDir(), "target")
	if err := WriteFileAtomic(target, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "new" {
		t.Fatalf("replaced target = %q, %v", data, err)
	}
	if !slices.Equal(*commands, []int{unix.F_BARRIERFSYNC}) {
		t.Fatalf("flush commands = %v, want one F_BARRIERFSYNC", *commands)
	}
	commands = answerFcntl(t, unix.EINTR)
	if err := orderedSync(regularFile(t)); err != nil {
		t.Fatalf("barrier after an interruption: %v", err)
	}
	if !slices.Equal(*commands, []int{unix.F_BARRIERFSYNC, unix.F_BARRIERFSYNC}) {
		t.Fatalf("flush commands after an interruption = %v, want the barrier twice", *commands)
	}
}

// A descriptor or file system that refuses the barrier before any I/O gets the
// flush that the barrier replaces, and that flush's own result: a regular file
// flushes, a pipe refuses both, a closed file refuses before either, and a
// file without a descriptor uses its own Sync.
func TestARefusedBarrierFallsBackToTheFlushItReplaces(t *testing.T) {
	for _, refusal := range []error{unix.ENOTSUP, unix.ENOTTY, unix.EINVAL, unix.ENODEV, unix.EBADF} {
		t.Run(refusal.Error(), func(t *testing.T) {
			answerFcntl(t, refusal)
			if err := orderedSync(regularFile(t)); err != nil {
				t.Fatalf("flush after the barrier answered %v: %v", refusal, err)
			}
		})
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close(); _ = writer.Close() }()
	err = orderedSync(writer)
	if failure, ok := errors.AsType[*fs.PathError](err); !ok || failure.Op != "sync" || !errors.Is(err, syscall.EBADF) {
		t.Fatalf("flush of a pipe = %v, want Sync's bad file descriptor", err)
	}
	closed := regularFile(t)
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

// A barrier whose flush fails is reported as the flush's failure and never
// retried, since a retried flush may find the failed pages clean; the target
// keeps its bytes and no temporary file stays behind.
func TestAFailedFlushIsReportedAndLeavesTheTarget(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "target")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	commands := answerFcntl(t, unix.EIO)
	err := WriteFileAtomic(target, []byte("new"), 0o600)
	if failure, ok := errors.AsType[*fs.PathError](err); !ok || failure.Path != target || !errors.Is(err, unix.EIO) || !strings.Contains(err.Error(), "sync temporary file") {
		t.Fatalf("replacement after a failed flush = %v, want the flush's I/O error", err)
	}
	if !slices.Equal(*commands, []int{unix.F_BARRIERFSYNC}) {
		t.Fatalf("flush commands = %v, want one barrier and no retry", *commands)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "old" {
		t.Fatalf("target after a failed flush = %q, %v", data, err)
	}
	if entries, err := os.ReadDir(folder); err != nil || len(entries) != 1 {
		t.Fatalf("folder after a failed flush = %v, %v; want only the target", entries, err)
	}
}
