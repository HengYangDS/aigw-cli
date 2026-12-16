package synchronization

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/secret"
)

// selfCompensationAdapter writes a client configuration that references the
// reader, then fails and cannot undo its own write, as a client adapter does
// when its sidecar write and its guarded self-restore both fail.
type selfCompensationAdapter struct {
	removedEntrypointAdapter
}

func (clientAdapter selfCompensationAdapter) Apply(context.Context, adapter.Dependencies, domain.Config, domain.Config) (adapter.ProjectionReceipt, error) {
	if err := os.WriteFile(clientAdapter.target, []byte("reader="+clientAdapter.reader), 0o600); err != nil {
		return nil, err
	}
	return nil, platform.CompensationFailed(errors.New("write projection state"), errors.New("restore projection: newer edit"))
}

func TestFailedSelfCompensationPreservesTheReaderItProjected(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "aigw"), filepath.Join(root, "codex.toml")
	for path, data := range map[string]string{source: "executable fixture", target: "user settings"} {
		if err := os.WriteFile(path, []byte(data), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	reader, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	clientAdapter := selfCompensationAdapter{removedEntrypointAdapter{target: target, reader: reader}}
	registry, err := adapter.NewRegistry(clientAdapter)
	if err != nil {
		t.Fatal(err)
	}
	configStore := &configStoreStub{}
	syncer := Synchronizer{Stops: &Stops{}, Config: configStore, Registry: registry, AIGWExecutable: source, ResolveCredentialPath: readerAt(reader)}
	err = syncer.CommitProjection(t.Context(), domain.NewConfig(clients.Admission()), testConfig(t, target), "sync")
	if !errors.Is(err, adapter.ErrProjectionRollbackFailed) || !errors.Is(err, platform.ErrCompensationIncomplete) {
		t.Fatalf("incomplete self-compensation was not reported as a failed rollback: %v", err)
	}
	if _, statErr := os.Stat(reader); statErr != nil {
		t.Fatalf("a reader that the surviving client configuration references was removed: %v", statErr)
	}
	if data, readErr := os.ReadFile(target); readErr != nil || string(data) != "reader="+reader {
		t.Fatalf("client configuration = %q, %v", data, readErr)
	}
}

// undoRefusingStore stores Tokens but refuses to delete one, as a credential
// store that locked after a Token was written does.
type undoRefusingStore struct{ secret.Store }

func (undoRefusingStore) Delete(string) error { return errors.New("the credential store is locked") }

// A selection whose configuration write fails, and whose Token then cannot be
// removed, keeps that failed undo recognizable beside its failure, and so
// does a credential reader that a failed transaction could not remove, so
// that a report can state each one.
func TestFailedUndosStayRecognizable(t *testing.T) {
	before := setupConfiguration()
	delete(before.Clients, claude.ID)
	failure := errors.New("configuration write failed")
	store := &configStoreStub{commitErr: failure}
	store.bindConfiguration(t, before)
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: store, Secrets: undoRefusingStore{secret.NewMemoryStore()}, Discovery: setupDiscovery(nil)}
	_, _, _, err := selectModel(t.Context(), syncer, before, claude.ID, domain.NewModelRef("team", "claude-test"), "new-token")
	undo, recognized := errors.AsType[*platform.RestoreError](err)
	if !errors.Is(err, failure) || !recognized || undo.Undo != "removing the Token that this command stored for provider team" {
		t.Fatalf("selection error = %v", err)
	}
	if err := undoCreatedEntrypoint(func() error { return os.ErrPermission }); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("a failed reader removal = %v", err)
	} else if undo, recognized := errors.AsType[*platform.RestoreError](err); !recognized || undo.Undo != "removing the credential reader that this command installed" {
		t.Fatalf("a failed reader removal = %v", err)
	}
	if err := undoCreatedEntrypoint(func() error { return nil }); err != nil {
		t.Fatalf("a reader removal that succeeded = %v", err)
	}
}

// versionedReaderPath is the versioned credential reader below dataDir for
// the program at source, as the program names its own.
func versionedReaderPath(dataDir, source, installName string) (string, error) {
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		return "", err
	}
	return program.EntrypointPath(dataDir, installName)
}

// A setup or a selection whose client file could not be restored keeps the
// Token it stored, which that file still reads through the credential
// entrypoint, and says so; once the client file is restored, the same
// failure takes the Token back.
func TestAFailedClientRollbackKeepsTheStoredToken(t *testing.T) {
	for _, tc := range []struct {
		name        string
		rollbackErr error
		kept        bool
	}{
		{name: "client file not restored", rollbackErr: errors.New("restore projection: newer edit"), kept: true},
		{name: "client file restored"},
	} {
		for _, command := range []string{"setup", "selection"} {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				err, token, getErr := failTokenCommand(t, command, tc.rollbackErr)
				if err == nil || errors.Is(err, adapter.ErrProjectionRollbackFailed) != tc.kept {
					t.Fatalf("the failure does not reach the client-file rollback it tests: %v", err)
				}
				said := strings.Contains(err.Error(), tokenKept)
				switch {
				case tc.kept && (getErr != nil || token != "new-token"):
					t.Fatalf("Token = %q, %v; want the stored Token kept", token, getErr)
				case tc.kept && (!said || strings.Contains(err.Error(), "credentials were rolled back")):
					t.Fatalf("error does not say that the Token was kept: %v", err)
				case !tc.kept && getErr == nil:
					t.Fatalf("Token %q survived a failure whose client file was restored", token)
				case !tc.kept && said:
					t.Fatalf("error claims a kept Token: %v", err)
				}
			})
		}
	}
}

// failTokenCommand runs command, a setup or a selection that stores the
// Token "new-token" for provider gateway, through a client adapter that
// fails after writing its file and whose own undo of that file fails with
// rollbackErr, and returns the command's error and the Token stored after it.
func failTokenCommand(t *testing.T, command string, rollbackErr error) (error, string, error) {
	t.Helper()
	root := t.TempDir()
	source, target := filepath.Join(root, "aigw"), filepath.Join(root, "codex.toml")
	for path, data := range map[string]string{source: "executable fixture", target: "user settings"} {
		if err := os.WriteFile(path, []byte(data), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	reader, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	registry, err := adapter.NewRegistry(failingAfterApply{removedEntrypointAdapter{target: target, reader: reader, rollbackErr: rollbackErr}})
	if err != nil {
		t.Fatal(err)
	}
	configured := testConfig(t, target)
	before := configured
	if command == "setup" {
		before = domain.NewConfig(clients.Admission())
	}
	store := &configStoreStub{}
	store.bindConfiguration(t, before)
	secrets := secret.NewMemoryStore()
	syncer := Synchronizer{Stops: &Stops{}, Config: store, Registry: registry, Secrets: secrets, AIGWExecutable: source, ResolveCredentialPath: readerAt(reader), Discovery: setupDiscovery(nil)}
	if command == "setup" {
		_, err = syncer.Setup(t.Context(), before, configured, map[string]string{"gateway": "new-token"}, codex.ID)
	} else {
		_, _, _, err = selectModel(t.Context(), syncer, before, codex.ID, domain.NewModelRef("gateway", "gpt-test"), "new-token")
	}
	token, getErr := secrets.Get("gateway")
	return err, token, getErr
}

// failingAfterApply writes its client file and returns a receipt whose
// rollback may fail, then fails the projection, as an adapter does when a
// later step of its own transaction fails.
type failingAfterApply struct{ removedEntrypointAdapter }

func (clientAdapter failingAfterApply) Apply(ctx context.Context, deps adapter.Dependencies, before, after domain.Config) (adapter.ProjectionReceipt, error) {
	receipt, err := clientAdapter.removedEntrypointAdapter.Apply(ctx, deps, before, after)
	if err != nil {
		return nil, err
	}
	if rollbackErr := receipt.Rollback(); rollbackErr != nil {
		return nil, fmt.Errorf("%w: %w", adapter.ErrProjectionRollbackFailed, rollbackErr)
	}
	return nil, errors.New("write projection state")
}

// Converge derives nothing: the fixture's client needs no configuration of
// its own before it is applied.
func (failingAfterApply) Converge(adapter.Dependencies, *domain.Config, discovery.Result) error {
	return nil
}

// ProjectionChanged reports every transition as a change of the client file,
// so that a selection reconciles the fixture's client.
func (failingAfterApply) ProjectionChanged(domain.Config, domain.Config) bool { return true }
