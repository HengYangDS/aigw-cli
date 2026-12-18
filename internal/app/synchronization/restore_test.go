package synchronization

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/store"
)

// partialRestoreStore restores only the main configuration, as a rollback
// whose backup or verified snapshot fails does.
type partialRestoreStore struct {
	*configStoreStub
	partial store.Snapshot
}

func (s *partialRestoreStore) RestoreSnapshot(_, after store.Snapshot) error {
	s.restores++
	if s.partial.Config.Exists {
		s.snapshot = s.partial
	} else {
		s.snapshot = after
	}
	return s.restoreErr
}

// A rollback that restores the main configuration and fails on a backup or
// verified snapshot still reports the configuration restored; one whose
// configuration restore fails reports it incomplete.
func TestCommitReportsWhetherTheMainConfigurationWasRestored(t *testing.T) {
	for _, tc := range []struct {
		name     string
		partial  bool
		restored bool
	}{
		{name: "a failed backup restore keeps the configuration restored", partial: true, restored: true},
		{name: "a failed configuration restore reports it incomplete", restored: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(target, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			before := domain.NewConfig(clients.Admission())
			want := errors.New("restore failed")
			stub := &configStoreStub{restoreErr: want, onCommit: func() {
				if err := os.WriteFile(target, []byte("invalid TOML {"), 0o600); err != nil {
					t.Fatal(err)
				}
			}}
			stub.bindConfiguration(t, before)
			configStore := &partialRestoreStore{configStoreStub: stub}
			if tc.partial {
				configStore.partial = store.Snapshot{Config: stub.snapshot.Config}
			}
			err := (Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(target), AIGWExecutable: filepath.Join(t.TempDir(), "aigw")}).Commit(context.Background(), before, testConfig(t, target), "change")
			var recovery interface{ ConfigurationRestored() bool }
			if !errors.Is(err, want) || !errors.As(err, &recovery) || recovery.ConfigurationRestored() != tc.restored {
				t.Fatalf("Commit() = %v; want ConfigurationRestored() = %t", err, tc.restored)
			}
		})
	}
}
