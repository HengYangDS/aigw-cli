package store

import (
	"aigw-cli/internal/domain"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The clients a checkpoint records are exactly the configuration's enabled
// clients: a checkpoint that omits one or adds a disabled one is refused
// when saved and when read.
func TestVerifiedCheckpointClientsMatchTheEnabledClients(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "aigw.toml"), testAdmission())
	cfg := convergenceConfig("current")
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientClaude), nil); err == nil {
		t.Fatal("a checkpoint recorded a client that the configuration does not enable")
	}
	if _, err := os.Stat(store.verifiedPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a mismatched checkpoint was written: %v", err)
	}
	if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientCodex), nil); err != nil {
		t.Fatal(err)
	}
	var checkpoint checkpointDocument
	if err := json.Unmarshal(readTestFile(t, store.verifiedPath()), &checkpoint); err != nil {
		t.Fatal(err)
	}
	checkpoint.Clients = sessions(ClientClaude)
	if _, err := decodeVerifiedCheckpoint(mustMarshal(t, checkpoint), testAdmission()); err == nil {
		t.Fatal("the reader accepted a checkpoint whose clients are not the enabled clients")
	}
	checkpoint.Clients = sessions(ClientCodex, ClientClaude)
	if _, err := decodeVerifiedCheckpoint(mustMarshal(t, checkpoint), testAdmission()); err == nil {
		t.Fatal("the reader accepted a checkpoint with an extra client")
	}
}

// When the view reads client files, a selection that changes during the
// checkpoint write is found by comparing the working configuration again
// after the write, and the snapshot is rolled back.
func TestVerifiedCheckpointComparesTheViewAgainAfterWriting(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "aigw.toml"), testAdmission())
	cfg := convergenceConfig("current")
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	read := cfg.Clone()
	calls := 0
	view := func(current domain.Config) domain.Config {
		calls++
		viewed := current.Clone()
		if calls > 1 {
			if err := viewed.SetForwardingRoot(ClientCodex, "http://127.0.0.1:8793"); err != nil {
				t.Fatal(err)
			}
		}
		return viewed
	}
	if err := store.SaveVerifiedCheckpoint(t.Context(), read, sessions(ClientCodex), view); err == nil || !strings.Contains(err.Error(), "configuration changed while the verified snapshot was written") {
		t.Fatalf("a selection changed during the write: %v", err)
	}
	if calls < 2 {
		t.Fatalf("the view was called %d times; it was not compared again after the write", calls)
	}
	if _, err := os.Stat(store.verifiedPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a stale checkpoint remains: %v", err)
	}
}

func TestVerifiedCheckpointFollowsALinkAndItsInvalidationDropsIt(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "aigw.toml"), testAdmission())
	cfg := convergenceConfig("current")
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	// The dotfiles file exists; AIGW writes into it rather than creating it.
	target := filepath.Join(t.TempDir(), "aigw.toml.verified.json")
	if err := os.WriteFile(target, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, store.verifiedPath()); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveVerifiedCheckpoint(t.Context(), cfg, sessions(ClientCodex), nil); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(store.verifiedPath()); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the checkpoint path is no longer a link: %v, %v", info, err)
	}
	if data, err := os.ReadFile(target); err != nil || !strings.Contains(string(data), `"verified_at"`) {
		t.Fatalf("the link's target = %q, %v", data, err)
	}

	before, err := store.CaptureSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	changed := cfg.Clone()
	if err := changed.SetForwardingRoot(ClientCodex, "http://127.0.0.1:8792"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Commit(before, changed); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{store.verifiedPath(), target} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s survived the invalidation: %v", gone, err)
		}
	}
}
