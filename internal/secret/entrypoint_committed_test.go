package secret

import (
	"aigw-cli/internal/platform"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A committed executable or receipt write, whose file reached disk before
// its folder flush failed, is removed with the rest of the new entrypoint.
func TestCommittedEntrypointWriteFailureLeavesNoCredentialEntrypoint(t *testing.T) {
	for _, failed := range []string{"executable", "receipt"} {
		t.Run(failed, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "source")
			target := filepath.Join(root, "data", "credential", "aigw")
			if err := os.WriteFile(source, []byte("verified-source"), 0o700); err != nil {
				t.Fatal(err)
			}
			failedPath := target
			if failed == "receipt" {
				failedPath = target + ".sha256"
			}
			write := func(path string, expected platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				post, err := platform.WriteFileAtomicExactModeIfUnchanged(path, expected, data, mode)
				if err == nil && path == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			if _, err := ensureEntrypoint(source, target, write); !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("ensureEntrypoint() error = %v, want a committed failure", err)
			}
			for _, path := range []string{target, target + ".sha256", filepath.Dir(target)} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatalf("committed %s write retained %s: %v", failed, path, err)
				}
			}
		})
	}
}

// A committed removal of the receipt or of the binary, whose file was removed
// before its folder flush failed, leaves the pair removed; a non-committed
// binary removal restores the receipt that the committed removal took.
func TestRemoveEntrypointPairHandlesCommittedRemovals(t *testing.T) {
	setup := func(t *testing.T) (target string, binary, receipt platform.FileSnapshot) {
		t.Helper()
		root := t.TempDir()
		source := filepath.Join(root, "source")
		target = filepath.Join(root, "data", "credential", "aigw")
		if err := os.WriteFile(source, []byte("verified-source"), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := EnsureEntrypoint(source, target); err != nil {
			t.Fatal(err)
		}
		var err error
		if binary, err = platform.CaptureFileSnapshot(target); err != nil {
			t.Fatal(err)
		}
		if receipt, err = platform.CaptureFileSnapshot(target + ".sha256"); err != nil {
			t.Fatal(err)
		}
		return target, binary, receipt
	}
	t.Run("committed receipt removal", func(t *testing.T) {
		target, binary, receipt := setup(t)
		original := removeFileIfUnchanged
		t.Cleanup(func() { removeFileIfUnchanged = original })
		removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
			post, err := original(path, before)
			if err == nil && path == target+".sha256" {
				return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
			}
			return post, err
		}
		if err := removeEntrypointPair(target, binary, receipt); !errors.Is(err, platform.ErrCommitted) {
			t.Fatalf("removeEntrypointPair() error = %v, want a committed failure", err)
		}
		for _, path := range []string{target, target + ".sha256"} {
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatalf("committed receipt removal retained %s: %v", path, err)
			}
		}
	})
	t.Run("committed receipt removal and binary refusal", func(t *testing.T) {
		target, binary, receipt := setup(t)
		originalRemove, originalWrite := removeFileIfUnchanged, writeFileExactModeIfUnchanged
		t.Cleanup(func() { removeFileIfUnchanged, writeFileExactModeIfUnchanged = originalRemove, originalWrite })
		refusal := errors.New("binary removal failed")
		removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
			if path == target {
				return platform.FileSnapshot{}, refusal
			}
			post, err := originalRemove(path, before)
			if err == nil {
				return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
			}
			return post, err
		}
		if err := removeEntrypointPair(target, binary, receipt); !errors.Is(err, platform.ErrCommitted) || !errors.Is(err, refusal) {
			t.Fatalf("removeEntrypointPair() error = %v, want the committed receipt and binary failures", err)
		}
		if got, err := os.ReadFile(target + ".sha256"); err != nil || !bytes.Equal(got, receipt.Data) {
			t.Fatalf("receipt after failed binary removal = %q, %v; want %q", got, err, receipt.Data)
		}
		if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, binary.Data) {
			t.Fatalf("binary after failed removal = %q, %v; want %q", got, err, binary.Data)
		}
	})
	t.Run("committed binary removal", func(t *testing.T) {
		target, binary, receipt := setup(t)
		original := removeFileIfUnchanged
		t.Cleanup(func() { removeFileIfUnchanged = original })
		removeFileIfUnchanged = func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
			post, err := original(path, before)
			if err == nil && path == target {
				return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
			}
			return post, err
		}
		if err := removeEntrypointPair(target, binary, receipt); !errors.Is(err, platform.ErrCommitted) {
			t.Fatalf("removeEntrypointPair() error = %v, want a committed failure", err)
		}
		for _, path := range []string{target, target + ".sha256"} {
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatalf("committed binary removal retained %s: %v", path, err)
			}
		}
	})
}
