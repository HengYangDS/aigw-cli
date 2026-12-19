//go:build unix

package program

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// A named pipe at the program path is neither read, replaced nor removed.
func TestInstallAndUninstallRefuseAFifoProgramPath(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source-aigw")
	if err := os.WriteFile(source, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(root, "aigw")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, operation := range map[string]func() error{
		"install":   func() error { return Install(source, fifo) },
		"uninstall": func() error { return Uninstall(fifo) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := operation(); err == nil || !strings.Contains(err.Error(), "is not a regular file; name the program file") {
				t.Fatalf("fifo %s = %v", name, err)
			}
			if info, err := os.Lstat(fifo); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
				t.Fatalf("fifo after %s = %v, %v", name, info, err)
			}
		})
	}
}

// A named pipe at the rollback path is refused before it is read, so rollback
// does not block on it.
func TestRollbackRefusesAFifoRetainedProgram(t *testing.T) {
	assertRollbackRefusesRetained(t, func(path string) error { return syscall.Mkfifo(path, 0o600) })
}

// A path that climbs through ".." after a symbolic link resolves the link
// before it is cleaned, so the program lands where the operating system
// would resolve it.
func TestInstallResolvesASymbolicLinkBeforeCleaningTraversal(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "real", "nested")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(nested, link); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source-aigw")
	if err := os.WriteFile(source, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := link + "/../aigw"
	if err := Install(source, target); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "real", "aigw")); err != nil || string(data) != "current" {
		t.Fatalf("resolved target = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, "aigw")); !os.IsNotExist(err) {
		t.Fatalf("cleaned traversal created a file: %v", err)
	}
}
