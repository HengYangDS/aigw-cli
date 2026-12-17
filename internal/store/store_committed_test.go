package store

import (
	"aigw-cli/internal/platform"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A backup write, config write or checkpoint removal that reached disk before
// its folder flush failed reports the postimage and a committed error; the
// commit then restores every owned file, including the one that failed.
func TestCommitRestoresFilesAfterACommittedFailure(t *testing.T) {
	for _, component := range []string{"backup", "config", "checkpoint"} {
		t.Run(component, func(t *testing.T) {
			store := NewStore(filepath.Join(t.TempDir(), "aigw.toml"), testAdmission())
			cfg := convergenceConfig("current")
			forwardTo(t, &cfg, "http://127.0.0.1:8792")
			previous := cfg.Clone()
			provider := previous.Providers["current"]
			provider.Label = "Previous generation"
			previous.Providers["current"] = provider
			if err := store.Save(previous); err != nil {
				t.Fatal(err)
			}
			if err := store.Save(cfg); err != nil {
				t.Fatal(err)
			}
			if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientCodex), nil); err != nil {
				t.Fatal(err)
			}
			before, err := store.CaptureSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			forwardTo(t, &cfg, "http://127.0.0.1:8793")
			failedPath := map[string]string{
				"backup": store.backupPath(), "config": store.Path(), "checkpoint": store.verifiedPath(),
			}[component]
			originalWrite := writeConfigurationFileIfUnchanged
			originalRemove := removeConfigurationFileIfUnchanged
			t.Cleanup(func() {
				writeConfigurationFileIfUnchanged = originalWrite
				removeConfigurationFileIfUnchanged = originalRemove
			})
			writeConfigurationFileIfUnchanged = func(path string, expected platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				post, err := originalWrite(path, expected, data, mode)
				if err == nil && path == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			removeConfigurationFileIfUnchanged = func(path string, expected platform.FileSnapshot) (platform.FileSnapshot, error) {
				post, err := originalRemove(path, expected)
				if err == nil && path == failedPath {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			_, err = store.Commit(before, cfg)
			if !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("Commit() error = %v, want a committed failure", err)
			}
			if strings.Contains(err.Error(), "postimage changed") || strings.Contains(err.Error(), "restore ") {
				t.Fatalf("compensation reported a conflict for its own postimage: %v", err)
			}
			after, err := store.CaptureSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			if !before.equal(after) {
				t.Fatalf("snapshot after committed failure = %#v, want %#v", after, before)
			}
		})
	}
}
