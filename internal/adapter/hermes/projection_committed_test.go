package hermes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"aigw-cli/internal/platform"
)

// A committed failure at any file the plan writes restores every file that it
// wrote, including the one whose folder flush failed.
func TestProjectionRestoresCommittedFailures(t *testing.T) {
	original := []byte("# User preference\nterminal: {backend: local}\n")
	for index := range 3 {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			desired := testDesired()
			plan, err := prepare(path, &desired)
			if err != nil {
				t.Fatal(err)
			}
			changes := plan.changes()
			if index >= len(changes) {
				t.Skipf("the plan writes %d files", len(changes))
			}
			failedPath := changes[index].path
			originalWrite, originalRemove := writeFileIfUnchanged, removeFileIfUnchanged
			t.Cleanup(func() {
				writeFileIfUnchanged, removeFileIfUnchanged = originalWrite, originalRemove
			})
			writeFileIfUnchanged = func(target string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				post, err := originalWrite(target, before, data, mode)
				if err == nil && target == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			removeFileIfUnchanged = func(target string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
				post, err := originalRemove(target, before)
				if err == nil && target == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			if _, err := plan.Apply(); !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("Apply() error = %v, want a committed failure", err)
			}
			for _, change := range changes {
				current, err := platform.CaptureFileSnapshot(change.path)
				if err != nil {
					t.Fatal(err)
				}
				if !current.Equal(change.before) {
					t.Fatalf("%s after committed failure = %#v, want %#v", change.path, current, change.before)
				}
			}
		})
	}
}

// A configuration whose restore reached disk but failed to flush is back, so
// the records that describe it are restored too.
func TestProjectionRestoresRecordsAfterACommittedConfigRestore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("# User preference\nterminal: {backend: local}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	desired := testDesired()
	plan, err := prepare(path, &desired)
	if err != nil {
		t.Fatal(err)
	}
	changes := plan.changes()
	if len(changes) < 2 {
		t.Skipf("the plan writes %d files", len(changes))
	}
	originalRestore := restoreFile
	t.Cleanup(func() { restoreFile = originalRestore })
	restoreFile = func(target string, preimage, postimage platform.FileSnapshot) platform.FileOutcome {
		outcome := originalRestore(target, preimage, postimage)
		if outcome.Err == nil && target == path {
			outcome.Err = fmt.Errorf("flush folder: %w", platform.ErrCommitted)
		}
		return outcome
	}
	last := changes[len(changes)-1].path
	originalWrite := writeFileIfUnchanged
	t.Cleanup(func() { writeFileIfUnchanged = originalWrite })
	writeFileIfUnchanged = func(target string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
		post, err := originalWrite(target, before, data, mode)
		if err == nil && target == last {
			return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
		}
		return post, err
	}
	if _, err := plan.Apply(); !errors.Is(err, platform.ErrCommitted) {
		t.Fatalf("Apply() error = %v, want a committed failure", err)
	}
	for _, change := range changes {
		current, err := platform.CaptureFileSnapshot(change.path)
		if err != nil {
			t.Fatal(err)
		}
		if !current.Equal(change.before) {
			t.Fatalf("%s after committed failure = %#v, want %#v", change.path, current, change.before)
		}
	}
}
