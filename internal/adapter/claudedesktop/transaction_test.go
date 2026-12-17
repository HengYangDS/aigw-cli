package claudedesktop

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/platform"
)

func TestRollbackRejectsAChangedPostimage(t *testing.T) {
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	desired := Desired{
		BaseURL:              "https://gateway.example.test/v1",
		CredentialExecutable: filepath.Join(root, "aigw"),
		CredentialArguments:  []string{"credential", "claude-desktop", "fingerprint"},
		Models:               []Model{{Name: "claude-fable-5-1"}},
	}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	foreign := []byte("{\n  \"deploymentMode\": \"3p\",\n  \"foreign\": true\n}\n")
	if err := os.WriteFile(paths.StandardConfig, foreign, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := receipt.Rollback(); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("Rollback() error = %v", err)
	}
	if got, err := os.ReadFile(paths.StandardConfig); err != nil || !bytes.Equal(got, foreign) {
		t.Fatalf("foreign postimage = %q, %v", got, err)
	}
}

func TestProjectionCompensatesFailureAtEveryOwnedWrite(t *testing.T) {
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	desired := Desired{
		BaseURL:              "https://gateway.example.test/v1",
		CredentialExecutable: filepath.Join(root, "aigw"),
		Models:               []Model{{Name: "claude-fable-5-1"}},
	}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.changes) < 3 {
		t.Fatalf("expected a multi-file projection, got %d writes", len(plan.changes))
	}
	for index, failed := range plan.changes {
		t.Run(filepath.Base(failed.path), func(t *testing.T) {
			if failed.before.Exists {
				t.Fatal("fixture unexpectedly owns a pre-existing file")
			}
			if err := os.MkdirAll(filepath.Dir(failed.path), 0o700); err != nil {
				t.Fatal(err)
			}
			foreign := []byte("{\"foreign\":true}\n")
			if err := os.WriteFile(failed.path, foreign, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := plan.Apply(); err == nil || !strings.Contains(err.Error(), "preimage changed for "+failed.path) {
				t.Fatalf("write %d did not expose its exact conflict: %v", index, err)
			}
			for position, change := range plan.changes {
				current, readErr := os.ReadFile(change.path)
				if position == index {
					if readErr != nil || !bytes.Equal(current, foreign) {
						t.Fatalf("foreign target changed: %q, %v", current, readErr)
					}
				} else if !os.IsNotExist(readErr) {
					t.Fatalf("owned file %s survived compensation: %q, %v", change.path, current, readErr)
				}
			}
			if err := os.Remove(failed.path); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A committed failure at any file the plan writes restores every file that it
// wrote, including the one whose folder flush failed.
func TestProjectionRestoresCommittedFailures(t *testing.T) {
	for index := range 3 {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			root := t.TempDir()
			paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
			desired := Desired{
				BaseURL:              "https://gateway.example.test/v1",
				CredentialExecutable: filepath.Join(root, "aigw"),
				Models:               []Model{{Name: "claude-fable-5-1"}},
			}
			plan, err := Prepare(paths, &desired)
			if err != nil {
				t.Fatal(err)
			}
			if index >= len(plan.changes) {
				t.Skipf("the plan writes %d files", len(plan.changes))
			}
			failedPath := plan.changes[index].path
			originalWrite, originalRemove := writeFileIfUnchanged, removeFileFollowingIfUnchanged
			t.Cleanup(func() {
				writeFileIfUnchanged, removeFileFollowingIfUnchanged = originalWrite, originalRemove
			})
			writeFileIfUnchanged = func(target string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				post, err := originalWrite(target, before, data, mode)
				if err == nil && target == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			removeFileFollowingIfUnchanged = func(target string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
				post, err := originalRemove(target, before)
				if err == nil && target == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			if _, err := plan.Apply(); !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("Apply() error = %v, want a committed failure", err)
			}
			for _, change := range plan.changes {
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

// A withdrawal whose profile link could not be removed after the file it
// named was removed is a committed partial removal: the rollback puts the
// profile back through the surviving link, and the files after it stay.
func TestRollbackRestoresAPartialRemovalThroughItsLink(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes entries from a read-only folder")
	}
	root := t.TempDir()
	paths := PathsForLibrary(filepath.Join(root, "Claude-3p", "configLibrary"))
	desired := Desired{
		BaseURL:              "https://gateway.example.test/v1",
		CredentialExecutable: filepath.Join(root, "aigw"),
		Models:               []Model{{Name: "claude-fable-5-1"}},
	}
	plan, err := Prepare(paths, &desired)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "dotfiles", profileID+".json")
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(paths.Profile, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, paths.Profile); err != nil {
		t.Fatal(err)
	}
	before, err := platform.CaptureFileSnapshot(paths.Profile)
	if err != nil {
		t.Fatal(err)
	}
	withdrawal, err := Prepare(paths, nil)
	if err != nil {
		t.Fatal(err)
	}
	removesProfile := false
	for _, change := range withdrawal.changes {
		if change.path == paths.Profile {
			removesProfile = !change.after.Exists
		}
	}
	if !removesProfile {
		t.Fatalf("withdrawal changes = %+v, want the profile link removed", withdrawal.changes)
	}
	library := filepath.Dir(paths.Profile)
	if err := os.Chmod(library, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(library, 0o700) })
	if _, err := withdrawal.Apply(); !errors.Is(err, platform.ErrCommitted) {
		t.Fatalf("Apply() error = %v, want a committed partial removal", err)
	}
	if err := os.Chmod(library, 0o700); err != nil {
		t.Fatal(err)
	}
	requireLink(t, paths.Profile)
	current, err := platform.CaptureFileSnapshot(paths.Profile)
	if err != nil {
		t.Fatal(err)
	}
	if !current.Equal(before) {
		t.Fatalf("profile after rollback = %#v, want %#v", current, before)
	}
}
