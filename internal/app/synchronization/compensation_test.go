package synchronization

import (
	"context"
	"errors"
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

// A setup or a selection whose client file could not be restored keeps each
// Token it stored, and names its provider, while the configuration that the
// credential entrypoint reads still names that provider; a Token that no
// entrypoint can return, or one whose client file was restored, is taken
// back. The provider extra, which only a two-provider setup stores, is in
// the configuration only when it could not be restored.
func TestAFailedClientRollbackKeepsTheStoredToken(t *testing.T) {
	configured := testConfig(t, filepath.Join(t.TempDir(), "codex.toml"))
	empty := domain.NewConfig(clients.Admission())
	// elsewhere has the same provider with another model selected, so a
	// selection of gpt-test changes the client file without a Token.
	elsewhere := configured.Clone()
	other := domain.NewModelRef("gateway", "gpt-other")
	elsewhere.Models[other] = domain.Model{Label: "Other", Provider: "gateway", Family: "gpt-other", ID: "gpt-other", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}}}
	elsewhere.SetSelectedModel(codex.ID, other, "")
	notRestored := errors.New("restore projection: newer edit")
	const gatewayKept = "the Token that this command stored for provider gateway was kept"
	for _, tc := range []struct {
		name       string
		commands   []string
		before     domain.Config
		clientErr  error
		restoreErr error
		kept       string
	}{
		{name: "client file not restored, provider configured", commands: []string{"setup", "selection"}, before: configured, clientErr: notRestored, kept: gatewayKept},
		{name: "client file not restored, configuration not restored", commands: []string{"setup"}, before: empty, clientErr: notRestored, restoreErr: errors.New("newer configuration"), kept: gatewayKept},
		{name: "client file not restored, configuration not restored, two providers", commands: []string{"setup of two providers"}, before: empty, clientErr: notRestored, restoreErr: errors.New("newer configuration"), kept: "the Tokens that this command stored for providers extra, gateway were kept"},
		{name: "client file not restored, provider not configured", commands: []string{"setup"}, before: empty, clientErr: notRestored},
		{name: "client file not restored, one of two providers configured", commands: []string{"setup of two providers"}, before: configured, clientErr: notRestored, kept: gatewayKept},
		{name: "client file not restored, no Token stored", commands: []string{"selection without a Token"}, before: elsewhere, clientErr: notRestored},
		{name: "client file restored", commands: []string{"setup", "selection"}, before: configured},
	} {
		for _, command := range tc.commands {
			t.Run(tc.name+"/"+command, func(t *testing.T) {
				got := failTokenCommand(t, command, tc.before, tc.clientErr, tc.restoreErr)
				if got.err == nil || errors.Is(got.err, adapter.ErrProjectionRollbackFailed) != (tc.clientErr != nil) {
					t.Fatalf("the failure does not reach the client-file rollback it tests: %v", got.err)
				}
				if _, statErr := os.Stat(got.reader); (statErr == nil) != (tc.clientErr != nil) {
					t.Fatalf("credential entrypoint present = %t; want it only while a client file may read it", statErr == nil)
				}
				kept, said := errors.AsType[*platform.KeptError](got.err)
				token, getErr := got.secrets.Get("gateway")
				if extra, err := got.secrets.Get("extra"); (err == nil) != strings.Contains(tc.kept, "extra") {
					t.Fatalf("Token of provider extra = %q, %v; want it only where the configuration names extra", extra, err)
				}
				switch {
				case tc.kept != "" && (getErr != nil || token != "new-token"):
					t.Fatalf("Token = %q, %v; want the stored Token kept", token, getErr)
				case tc.kept != "" && (!said || kept.Kept != tc.kept || strings.Contains(got.err.Error(), "credentials were rolled back")):
					t.Fatalf("error does not say %q: %v", tc.kept, got.err)
				case tc.kept == "" && token == "new-token":
					t.Fatalf("Token %q survived a failure that no client file can read it after", token)
				case tc.kept == "" && said:
					t.Fatalf("error claims a kept Token: %v", got.err)
				}
			})
		}
	}
}

// failedTokenCommand is what failTokenCommand observed: the command's error,
// the store it wrote Tokens to, and the credential entrypoint's path.
type failedTokenCommand struct {
	err     error
	secrets secret.Store
	reader  string
}

// failTokenCommand runs command from before through a client adapter that
// fails after writing its file and whose own undo of that file fails with
// clientErr, while restoring the configuration fails with restoreErr. A
// setup or a selection stores the Token "new-token" for provider gateway; a
// setup of two providers also stores one for provider extra, which it adds;
// a selection without a Token is served by gateway's stored "old-token".
func failTokenCommand(t *testing.T, command string, before domain.Config, clientErr, restoreErr error) failedTokenCommand {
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
	registry, err := adapter.NewRegistry(failingAfterApply{removedEntrypointAdapter{target: target, reader: reader, rollbackErr: clientErr}})
	if err != nil {
		t.Fatal(err)
	}
	store := &configStoreStub{restoreErr: restoreErr}
	store.bindConfiguration(t, before)
	secrets := secret.NewMemoryStore()
	if command == "selection without a Token" {
		if err := secrets.Set("gateway", "old-token"); err != nil {
			t.Fatal(err)
		}
	}
	syncer := Synchronizer{Stops: &Stops{}, Config: store, Registry: registry, Secrets: secrets, AIGWExecutable: source, ResolveCredentialPath: readerAt(reader), Discovery: setupDiscovery(nil)}
	after, tokens := testConfig(t, target), map[string]string{"gateway": "new-token"}
	if command == "setup of two providers" {
		after.Providers["extra"] = domain.Provider{Label: "Extra", Endpoints: domain.Endpoints{Responses: "https://extra.test/v1"}}
		tokens["extra"] = "extra-token"
	}
	if strings.HasPrefix(command, "setup") {
		_, err = syncer.Setup(t.Context(), before, after, tokens, codex.ID)
	} else {
		token := map[string]string{"selection": "new-token"}[command]
		_, _, _, err = selectModel(t.Context(), syncer, before, codex.ID, domain.NewModelRef("gateway", "gpt-test"), token)
	}
	return failedTokenCommand{err: err, secrets: secrets, reader: reader}
}

// failingAfterApply writes its client file, then fails, and undoes that
// write itself; an undo that fails leaves the compensation incomplete, as
// selfCompensationAdapter does.
type failingAfterApply struct{ removedEntrypointAdapter }

func (clientAdapter failingAfterApply) Apply(context.Context, adapter.Dependencies, domain.Config, domain.Config) (adapter.ProjectionReceipt, error) {
	previous, err := os.ReadFile(clientAdapter.target)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(clientAdapter.target, []byte("reader="+clientAdapter.reader), 0o600); err != nil {
		return nil, err
	}
	undoErr := clientAdapter.rollbackErr
	if undoErr == nil {
		undoErr = os.WriteFile(clientAdapter.target, previous, 0o600)
	}
	return nil, platform.CompensationFailed(errors.New("write projection state"), undoErr)
}

// Converge derives nothing: the fixture's client needs no configuration of
// its own before it is applied.
func (failingAfterApply) Converge(adapter.Dependencies, *domain.Config, discovery.Result) error {
	return nil
}

// ProjectionChanged reports every transition as a change of the client file,
// so that a selection reconciles the fixture's client.
func (failingAfterApply) ProjectionChanged(domain.Config, domain.Config) bool { return true }
