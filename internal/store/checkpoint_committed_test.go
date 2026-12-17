package store

import (
	"aigw-cli/internal/platform"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A checkpoint write that reached disk before its folder flush failed restores
// the checkpoint that was there before, or removes the one it created.
func TestSaveVerifiedCheckpointRestoresACommittedWrite(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(fmt.Sprintf("existing=%t", existing), func(t *testing.T) {
			store := NewStore(filepath.Join(t.TempDir(), "aigw.toml"), testAdmission())
			cfg := convergenceConfig("current")
			if err := store.Save(cfg); err != nil {
				t.Fatal(err)
			}
			if existing {
				if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientCodex), nil); err != nil {
					t.Fatal(err)
				}
			}
			before, err := store.CaptureSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			originalWrite := writeConfigurationFileIfUnchanged
			t.Cleanup(func() { writeConfigurationFileIfUnchanged = originalWrite })
			writeConfigurationFileIfUnchanged = func(path string, expected platform.FileSnapshot, data []byte, mode os.FileMode) (platform.FileSnapshot, error) {
				post, err := originalWrite(path, expected, data, mode)
				if err == nil && path == store.verifiedPath() {
					return post, fmt.Errorf("flush folder: %w", platform.ErrCommitted)
				}
				return post, err
			}
			if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientCodex), nil); !errors.Is(err, platform.ErrCommitted) {
				t.Fatalf("SaveVerifiedCheckpoint() error = %v, want a committed failure", err)
			}
			after, err := store.CaptureSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			if !before.Verified.Equal(after.Verified) || !before.Config.Equal(after.Config) {
				t.Fatalf("checkpoint after committed write = %#v, want %#v", after.Verified, before.Verified)
			}
		})
	}
}
