package discovery

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"aigw-cli/internal/platform"
)

// An executable path that runs through a regular file is a failure to inspect,
// not an absent client that discovery would report as not installed.
func TestAnExecutableThroughAFileIsNotAbsent(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	available, err := executableAvailable(filepath.Join(file, "codex"))
	if available || err == nil || !errors.Is(err, platform.ErrFileAsFolder) {
		t.Fatalf("an executable through a file = %v, %v", available, err)
	}
}

// Discovery requires execute access for the effective credentials on Unix.
func TestAnExecutableWithoutExecuteAccessIsRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("execute access is not a Unix file mode")
	}
	path := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if available, err := executableAvailable(path); available || err != nil {
		t.Fatalf("a file without execute access = %v, %v", available, err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if available, err := executableAvailable(path); !available || err != nil {
		t.Fatalf("an executable file = %v, %v", available, err)
	}
}
