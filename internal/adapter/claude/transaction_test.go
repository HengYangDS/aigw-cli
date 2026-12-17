package claude

import (
	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsTransactionFailuresRollbackOrReportExactCause(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	runtime := domain.Runtime{Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://gateway.test"}

	t.Run("settings snapshot", func(t *testing.T) {
		withSettingsTransaction(t,
			func(string) (platform.FileSnapshot, error) { return platform.FileSnapshot{}, os.ErrPermission },
			writeGuarded, removeGuarded, restoreFollowing,
		)
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); !isTargetFailure(err, path) {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("state snapshot", func(t *testing.T) {
		calls := 0
		withSettingsTransaction(t,
			func(path string) (platform.FileSnapshot, error) {
				calls++
				if calls == 2 {
					return platform.FileSnapshot{}, os.ErrPermission
				}
				return platform.CaptureFileSnapshot(path)
			},
			writeGuarded, removeGuarded, restoreFollowing,
		)
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); !isTargetFailure(err, path+adapter.StateSuffix) {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("settings write", func(t *testing.T) {
		withSettingsTransaction(t, captureSnapshot,
			func(string, platform.FileSnapshot, []byte, os.FileMode) (platform.FileSnapshot, error) {
				return platform.FileSnapshot{}, os.ErrPermission
			},
			removeGuarded, restoreFollowing,
		)
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err == nil || !strings.Contains(err.Error(), "write Claude settings") {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("state write rollback", func(t *testing.T) {
		calls := 0
		rolledBack := false
		withSettingsTransaction(t, captureSnapshot,
			func(path string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				calls++
				if calls == 2 {
					return platform.FileSnapshot{}, os.ErrPermission
				}
				return platform.WriteFileAtomicIfUnchanged(path, before, data, mode)
			},
			removeGuarded,
			func(path string, before, after platform.FileSnapshot) platform.FileOutcome {
				rolledBack = true
				return platform.Restore(path, before, after)
			},
		)
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err == nil || !strings.Contains(err.Error(), "write Claude settings state") || !rolledBack {
			t.Fatalf("error=%v rolledBack=%t", err, rolledBack)
		}
	})

	t.Run("state write rollback failure", func(t *testing.T) {
		calls := 0
		withSettingsTransaction(t, captureSnapshot,
			func(path string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				calls++
				if calls == 2 {
					return platform.FileSnapshot{}, os.ErrPermission
				}
				return platform.WriteFileAtomicIfUnchanged(path, before, data, mode)
			},
			removeGuarded,
			func(path string, _ platform.FileSnapshot, _ platform.FileSnapshot) platform.FileOutcome {
				return platform.FileOutcome{Path: path, Err: errors.New("rollback failed")}
			},
		)
		if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err == nil || !strings.Contains(err.Error(), "rollback failed") {
			t.Fatalf("error=%v", err)
		}
	})
}

func TestSettingsDisableFailuresPreserveManagedProjection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := domain.Runtime{Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://gateway.test"}
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}

	t.Run("managed drift", func(t *testing.T) {
		data, _ := os.ReadFile(path)
		if err := os.WriteFile(path, bytes.Replace(data, []byte("gateway.test"), []byte("foreign.test"), 1), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err == nil || !strings.Contains(err.Error(), "refusing to remove") {
			t.Fatalf("error=%v", err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("restore write", func(t *testing.T) {
		withSettingsTransaction(t, captureSnapshot,
			func(string, platform.FileSnapshot, []byte, os.FileMode) (platform.FileSnapshot, error) {
				return platform.FileSnapshot{}, os.ErrPermission
			},
			removeGuarded, restoreFollowing,
		)
		if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err == nil || !strings.Contains(err.Error(), "restore Claude settings") {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("state removal and rollback", func(t *testing.T) {
		withSettingsTransaction(t, captureSnapshot, writeGuarded,
			func(string, platform.FileSnapshot) (platform.FileSnapshot, error) {
				return platform.FileSnapshot{}, os.ErrPermission
			},
			restoreFollowing,
		)
		if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err == nil || !strings.Contains(err.Error(), "remove Claude settings state") {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("state removal rollback failure", func(t *testing.T) {
		withSettingsTransaction(t, captureSnapshot, writeGuarded,
			func(string, platform.FileSnapshot) (platform.FileSnapshot, error) {
				return platform.FileSnapshot{}, os.ErrPermission
			},
			func(path string, _ platform.FileSnapshot, _ platform.FileSnapshot) platform.FileOutcome {
				return platform.FileOutcome{Path: path, Err: errors.New("rollback failed")}
			},
		)
		if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err == nil || !strings.Contains(err.Error(), "rollback failed") {
			t.Fatalf("error=%v", err)
		}
	})
}

func TestSettingsDisableAbsentFileReportsRemovalFailures(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		t.Run(fmt.Sprintf("remove-%d", failAt), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			runtime := domain.Runtime{Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://gateway.test"}
			if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); err != nil {
				t.Fatal(err)
			}
			calls := 0
			withSettingsTransaction(t, captureSnapshot, writeGuarded,
				func(path string, before platform.FileSnapshot) (platform.FileSnapshot, error) {
					calls++
					if calls == failAt {
						return platform.FileSnapshot{}, os.ErrPermission
					}
					return platform.RemoveFileIfUnchanged(path, before)
				},
				restoreFollowing,
			)
			if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err == nil {
				t.Fatal("removal failure was accepted")
			}
		})
	}
}

func withSettingsTransaction(
	t *testing.T,
	capture func(string) (platform.FileSnapshot, error),
	write func(string, platform.FileSnapshot, []byte, os.FileMode) (platform.FileSnapshot, error),
	remove func(string, platform.FileSnapshot) (platform.FileSnapshot, error),
	restore func(string, platform.FileSnapshot, platform.FileSnapshot) platform.FileOutcome,
) {
	t.Helper()
	oldCapture, oldWrite, oldRemove, oldRestore := captureSnapshot, writeGuarded, removeGuarded, restoreFollowing
	captureSnapshot, writeGuarded, removeGuarded, restoreFollowing = capture, write, remove, restore
	t.Cleanup(func() {
		captureSnapshot, writeGuarded, removeGuarded, restoreFollowing = oldCapture, oldWrite, oldRemove, oldRestore
	})
}

// isTargetFailure reports whether err is a failure of the client file at path,
// which a report names with the step that resolves it there.
func isTargetFailure(err error, path string) bool {
	failed, atTarget := errors.AsType[*adapter.TargetError](err)
	return atTarget && failed.Path == path && errors.Is(err, os.ErrPermission)
}

// The settings file and their ownership state are written through a symbolic
// link at each path, so the link stays a link and the file that it names holds
// the projection.
func TestSettingsWriteFollowsLinksAtEveryPath(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "settings.json")
	first := domain.Runtime{
		Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://first.test",
		Auxiliary: domain.AuxiliaryModel{Family: "claude-haiku-5-5", Model: domain.NewModelRef("gateway", "claude-haiku-5-5"), ID: "claude-haiku-5-5"},
	}
	second := domain.Runtime{
		Model: first.Model, ProviderID: first.ProviderID, Endpoint: "https://second.test",
		Auxiliary: domain.AuxiliaryModel{Family: "claude-haiku-5-5", Model: domain.NewModelRef("gateway", "claude-haiku-5-5"), ID: "claude-haiku-5-6"},
	}
	if _, err := ReconcileSettings(path, false, first, testExecutable(), first.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	// Each file that AIGW owns becomes a link to a copy in another folder.
	linked := map[string]string{}
	written := map[string][]byte{}
	for _, file := range []string{path, path + adapter.StateSuffix, adapter.OwnedSettingsPath(path)} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		written[file] = data
		target := filepath.Join(home, "dotfiles", filepath.Base(file))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, file); err != nil {
			t.Fatal(err)
		}
		linked[file] = target
	}

	if _, err := ReconcileSettings(path, false, second, testExecutable(), second.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	for file, target := range linked {
		requireSymbolicLink(t, file)
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(data, written[file]) {
			t.Fatalf("the second write did not reach the target of %s", file)
		}
	}
	if data, err := os.ReadFile(linked[path]); err != nil || !strings.Contains(string(data), second.Endpoint) {
		t.Fatalf("the link's target = %q, %v", data, err)
	}
}

// requireSymbolicLink fails unless path is still a symbolic link.
func requireSymbolicLink(t *testing.T, path string) {
	t.Helper()
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s is no longer a link: %v, %v", path, info, err)
	}
}

// A withdrawal removes what AIGW wrote through each link and then the links,
// so its records do not survive in the folder they were adopted into and the
// paths are clear for a later write.
func TestSettingsWithdrawalRemovesTheLinksAndTheirFiles(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "settings.json")
	runtime := overridesRuntime()
	if _, err := ReconcileSettings(path, false, runtime, testExecutable(), ""); err != nil {
		t.Fatal(err)
	}
	linked := map[string]string{}
	for _, file := range []string{path, path + adapter.StateSuffix, adapter.OwnedSettingsPath(path)} {
		target := filepath.Join(home, "dotfiles", filepath.Base(file))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(file, target); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, file); err != nil {
			t.Fatal(err)
		}
		linked[file] = target
	}
	if _, err := ReconcileSettings(path, true, domain.Runtime{}, "", ""); err != nil {
		t.Fatal(err)
	}
	for file, target := range linked {
		for _, gone := range []string{file, target} {
			if _, err := os.Lstat(gone); !os.IsNotExist(err) {
				t.Fatalf("%s survived the withdrawal: %v", gone, err)
			}
		}
	}
}

// A settings path that is a link leading nowhere refuses as that client file,
// and nothing is created in its place.
func TestSettingsBrokenLinkRefusesAndCreatesNothing(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "settings.json")
	target := filepath.Join(home, "dotfiles", "settings.json")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	_, err := ReconcileSettings(path, false, overridesRuntime(), testExecutable(), "")
	failed, atTarget := errors.AsType[*adapter.TargetError](err)
	if !atTarget || failed.Path != path {
		t.Fatalf("error=%v, want a refusal of %s", err, path)
	}
	if info, statErr := os.Lstat(path); statErr != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the refusal changed the link: %v, %v", info, statErr)
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Fatalf("the refusal created %s: %v", target, statErr)
	}
}

// A committed failure at the settings, the owned-keys record or the state
// step restores every file the transition wrote, including the one whose
// folder flush failed.
func TestSettingsCommittedFailuresUndoTheWrittenFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	runtime := domain.Runtime{
		Model: domain.NewModelRef("gateway", "team"), ProviderID: "gateway", Endpoint: "https://gateway.test",
		Auxiliary: domain.AuxiliaryModel{Family: "claude-haiku-5-5", Model: domain.NewModelRef("gateway", "claude-haiku-5-5"), ID: "claude-haiku-5-5"},
	}
	foreign := []byte(`{"theme":"dark"}`)
	keysPath := adapter.OwnedSettingsPath(path)
	statePath := path + adapter.StateSuffix
	for _, failPath := range []string{path, keysPath, statePath} {
		t.Run(filepath.Base(failPath), func(t *testing.T) {
			if err := os.WriteFile(path, foreign, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, gone := range []string{keysPath, statePath} {
				if err := os.Remove(gone); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			}
			withSettingsTransaction(t, captureSnapshot,
				func(target string, before platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
					post, err := platform.WriteFileAtomicIfUnchanged(target, before, data, mode)
					if err == nil && target == failPath {
						return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
					}
					return post, err
				},
				removeGuarded, restoreFollowing,
			)
			if _, err := ReconcileSettings(path, false, runtime, testExecutable(), runtime.UpstreamModel); !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("error = %v, want a committed failure", err)
			}
			if current, err := os.ReadFile(path); err != nil || !bytes.Equal(current, foreign) {
				t.Fatalf("settings after committed failure = %q, %v; want %q", current, err, foreign)
			}
			for _, gone := range []string{keysPath, statePath} {
				if _, err := os.Lstat(gone); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("%s survived committed failure: %v", gone, err)
				}
			}
		})
	}
}
