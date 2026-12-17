package synchronization

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/processtest"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
)

func TestCodexInspectionKeepsAnIntactRetainedVersionedReader(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	target := filepath.Join(root, "codex.toml")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var sources []string
	for _, version := range []string{"predecessor", "successor"} {
		source := filepath.Join(root, version)
		if err := os.WriteFile(source, []byte(version), 0o700); err != nil {
			t.Fatal(err)
		}
		sources = append(sources, source)
	}
	retained, err := versionedReaderPath(data, sources[0], "aigw")
	if err != nil {
		t.Fatal(err)
	}
	current, err := versionedReaderPath(data, sources[1], "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(sources[0], retained); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(t, target)
	runtime, err := cfg.ResolveRuntime(codex.ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	projected := runtime
	projected.CredentialCommand = retained
	if _, err := codex.ReconcileConfigs(nil, []codex.TargetRef{codex.HomeTarget(target)}, projected, projected, false); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Discovery: targetDiscovery(target), AIGWExecutable: sources[1], ResolveCredentialPath: readerAt(current)}
	if status := syncer.Inspect(t.Context(), cfg, codex.ID, runtime); !status.Ready {
		t.Fatalf("unchanged Route with an intact retained reader was rejected: %s", status.Issue)
	}
	if err := errors.Join(os.Remove(retained), os.Remove(retained+".sha256")); err != nil {
		t.Fatal(err)
	}
	if status := syncer.Inspect(t.Context(), cfg, codex.ID, runtime); status.Ready {
		t.Fatal("missing retained reader was accepted as a healthy Codex projection")
	}
}

func TestClaudeInspectionKeepsAnIntactRetainedVersionedReader(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "data")
	settings := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, 2)
	for _, version := range []string{"predecessor", "successor"} {
		source := filepath.Join(root, version)
		if err := os.WriteFile(source, []byte(version), 0o700); err != nil {
			t.Fatal(err)
		}
		path, err := versionedReaderPath(data, source, "aigw")
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	retained, current := paths[0], paths[1]
	if _, err := ensureReader(filepath.Join(root, "predecessor"), retained); err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["team"] = domain.Provider{Label: "Team", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Models[domain.NewModelRef("team", "claude-test")] = domain.Model{Label: "Claude", Provider: "team", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.SetSelectedModel(claude.ID, domain.NewModelRef("team", "claude-test"), "")
	cfg.SetClientActivation(claude.ID, true, filepath.Join(root, "predecessor"), nil)
	runtime, err := cfg.ResolveRuntime(claude.ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := claude.ReconcileSettings(settings, false, runtime, retained, runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Host: hostAt(root), AIGWExecutable: filepath.Join(root, "successor"), ResolveCredentialPath: readerAt(current)}
	if status := syncer.Inspect(t.Context(), cfg, claude.ID, runtime); !status.Ready {
		t.Fatalf("unchanged Claude Route with an intact retained reader was rejected: %s", status.Issue)
	}
	if err := errors.Join(os.Remove(retained), os.Remove(retained+".sha256")); err != nil {
		t.Fatal(err)
	}
	if status := syncer.Inspect(t.Context(), cfg, claude.ID, runtime); status.Ready {
		t.Fatal("missing retained Claude reader was accepted")
	}
}

func TestCancelledProjectionAfterVersionedReaderPreparationRestoresOwnedState(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	target := filepath.Join(root, "codex.toml")
	original := []byte("model_provider = \"native\"\n")
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, original, 0o600); err != nil {
		t.Fatal(err)
	}
	reader, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	store := &configStoreStub{onCommit: func() {
		if _, err := os.Lstat(reader); err != nil {
			t.Fatalf("reader was not prepared before configuration commit: %v", err)
		}
		cancel()
	}}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: store, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(reader)}
	if err := syncer.CommitProjection(ctx, domain.NewConfig(clients.Admission()), testConfig(t, target), "test"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled projection error = %v, want context cancellation", err)
	}
	if store.commits != 1 || store.restores != 1 {
		t.Fatalf("cancelled projection commits/restores = %d/%d, want 1/1", store.commits, store.restores)
	}
	for _, path := range []string{reader, reader + ".sha256"} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("cancelled projection retained new reader %s: %v", path, err)
		}
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, original) {
		t.Fatalf("cancelled projection changed client file: %q, %v", got, err)
	}
}

func TestFailedSynchronizationRemovesOnlyItsNewCredentialEntrypoint(t *testing.T) {
	for _, phase := range []string{"commit", "apply"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "aigw")
			helper := filepath.Join(root, "data", "credential", "aigw")
			target := filepath.Join(root, "codex.toml")
			if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			store := &configStoreStub{}
			if phase == "commit" {
				store.commitErr = errors.New("commit failed")
			}
			if phase == "apply" {
				store.onCommit = func() {
					if err := os.WriteFile(target, []byte("invalid TOML {"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: store, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper)}
			cfg := testConfig(t, target)
			err := syncer.CommitProjection(t.Context(), domain.NewConfig(clients.Admission()), cfg, "test")
			if err == nil {
				t.Fatal("injected failure did not fail synchronization")
			}
			for _, path := range []string{helper, helper + ".sha256"} {
				if _, statErr := os.Lstat(path); !os.IsNotExist(statErr) {
					t.Fatalf("failed %s left an unconsumed credential entrypoint at %s: %v", phase, path, statErr)
				}
			}
		})
	}
}

func TestCredentialEntrypointPlanScopesDefaultTokenClients(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "codex.toml")
	helper := filepath.Join(root, "data", "credential", "aigw")
	cfg := testConfig(t, target)
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, ResolveCredentialPath: readerAt(helper)}
	if action, err := syncer.CredentialEntrypointPlan(cfg); err != nil || action != CredentialEntrypointInstall {
		t.Fatalf("default Token client plan = %q, %v; want helper creation", action, err)
	}
	disabled := cfg.Clone()
	disabled.SetClientActivation(codex.ID, false, "", nil)
	if action, err := syncer.CredentialEntrypointPlan(disabled); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("disabled client plan = %q, %v; want no helper", action, err)
	}
	external := cfg.Clone()
	binding := external.Clients[codex.ID]
	binding.CredentialCommand = filepath.Join(root, "external-helper")
	external.Clients[codex.ID] = binding
	if action, err := syncer.CredentialEntrypointPlan(external); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("explicit credential command plan = %q, %v; want no AIGW helper", action, err)
	}
	source := filepath.Join(root, "aigw")
	if err := os.WriteFile(source, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(source, helper); err != nil {
		t.Fatal(err)
	}
	if action, err := syncer.CredentialEntrypointPlan(disabled); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("last client disabled plan = %q, %v; cached caller may remain", action, err)
	}
	if action, err := syncer.CredentialEntrypointPlan(external); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("external credential plan = %q, %v; cached caller may remain", action, err)
	}
	otherActive := disabled.Clone()
	account := otherActive.Providers["gateway"]
	account.Endpoints.Anthropic = "https://gateway.test"
	otherActive.Providers["gateway"] = account
	otherActive.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	otherActive.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	otherActive.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/client"), nil)
	if action, err := syncer.CredentialEntrypointPlan(otherActive); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("another default Token client plan = %q, %v; want retained helper", action, err)
	}
	if err := os.WriteFile(helper+".sha256", []byte("changed receipt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := syncer.CredentialEntrypointPlan(cfg); err == nil {
		t.Fatal("active default Token consumer accepted a changed entrypoint")
	}
	if action, err := syncer.CredentialEntrypointPlan(disabled); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("unused changed entrypoint blocked withdrawal: %q, %v", action, err)
	}
	explicitConsumer := otherActive.Clone()
	binding = explicitConsumer.Clients[claude.ID]
	binding.CredentialCommand = helper
	explicitConsumer.Clients[claude.ID] = binding
	if action, err := syncer.CredentialEntrypointPlan(explicitConsumer); err != nil || action != CredentialEntrypointUnchanged {
		t.Fatalf("explicit client using the owned path plan = %q, %v; want retained helper", action, err)
	}
	invalid := cfg.Clone()
	delete(invalid.Models, domain.NewModelRef("gateway", "gpt-test"))
	if _, err := syncer.CredentialEntrypointPlan(invalid); err == nil {
		t.Fatal("invalid selected Route was accepted for credential entrypoint planning")
	}
}

func TestProjectionRejectsMissingCredentialSourceBeforeWriting(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "codex.toml")
	helper := filepath.Join(root, "data", "credential", "aigw")
	original := []byte("model_provider = \"native\"\n")
	if err := os.WriteFile(target, original, 0o600); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: &configStoreStub{}, Discovery: targetDiscovery(target), AIGWExecutable: filepath.Join(root, "missing-aigw"), ResolveCredentialPath: readerAt(helper)}
	if err := syncer.CommitProjection(t.Context(), domain.NewConfig(clients.Admission()), testConfig(t, target), "sync"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing source error = %v, want missing executable", err)
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, original) {
		t.Fatalf("missing source changed client projection: %q, %v", got, err)
	}
	if _, err := os.Lstat(helper); !os.IsNotExist(err) {
		t.Fatalf("missing source created credential entrypoint: %v", err)
	}
}

func TestProjectionPreflightRejectsInvalidTargetBeforeEntrypointCreation(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	target := filepath.Join(root, "codex.toml")
	helper := filepath.Join(root, "data", "credential", "aigw")
	if err := os.WriteFile(source, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: &configStoreStub{}, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper)}
	if err := syncer.CommitProjection(t.Context(), domain.NewConfig(clients.Admission()), testConfig(t, target), "sync"); err == nil {
		t.Fatal("invalid client target passed projection preflight")
	}
	if _, err := os.Lstat(helper); !os.IsNotExist(err) {
		t.Fatalf("preflight failure created credential entrypoint: %v", err)
	}
}

func TestDisablingLastTokenClientRemovesOwnedVersionedReader(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	target := filepath.Join(root, "codex.toml")
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	helper, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	configStore := store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission())
	before := testConfig(t, target)
	if err := configStore.Save(before); err != nil {
		t.Fatal(err)
	}
	readers := &CredentialReaders{}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper), Readers: readers}
	if err := syncer.CommitProjection(t.Context(), before, before, "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(helper); err != nil {
		t.Fatalf("setup did not create credential entrypoint: %v", err)
	}
	if _, _, _, ok := readers.Result(); ok {
		t.Fatal("a commit that left a client enabled scanned the readers")
	}
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	if err := syncer.CommitProjection(t.Context(), before, after, "disable", codex.ID); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{helper, helper + ".sha256", filepath.Dir(helper), filepath.Dir(filepath.Dir(helper))} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("last configured consumer disabled, owned reader path %s remains: %v", path, err)
		}
	}
	result, preview, pruneErr, ok := readers.Result()
	if !ok || preview || pruneErr != nil || len(result.Removed) != 1 || result.Removed[0].Path != helper || len(result.Kept) != 0 {
		t.Fatalf("recorded prune = %+v, preview=%v, err=%v, ok=%v", result, preview, pruneErr, ok)
	}
	stored, err := configStore.Load()
	if err != nil || stored.Clients[codex.ID].Enabled {
		t.Fatalf("Client Binding was not disabled: %#v, %v", stored.Clients, err)
	}
}

func TestDisablingOneTokenClientRetainsEntrypointForAnother(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	helper := filepath.Join(root, "data", "credential", "aigw")
	target := filepath.Join(root, "codex.toml")
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := testConfig(t, target)
	account := before.Providers["gateway"]
	account.Endpoints.Anthropic = "https://gateway.test"
	before.Providers["gateway"] = account
	before.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	before.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	before.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/client"), nil)
	configStore := store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission())
	if err := configStore.Save(before); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper)}
	if err := syncer.CommitProjection(t.Context(), before, before, "setup", codex.ID); err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	if err := syncer.CommitProjection(t.Context(), before, after, "disable", codex.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(helper); err != nil {
		t.Fatalf("remaining Claude consumer lost credential entrypoint: %v", err)
	}
}

func TestDisablingDefaultClientRetainsEntrypointForExplicitSelfReference(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	helper := filepath.Join(root, "data", "credential", "aigw")
	target := filepath.Join(root, "codex.toml")
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("model_provider = \"native\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := testConfig(t, target)
	account := before.Providers["gateway"]
	account.Endpoints.Anthropic = "https://gateway.test"
	before.Providers["gateway"] = account
	before.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	before.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	before.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/client"), nil)
	binding := before.Clients[claude.ID]
	binding.CredentialCommand = helper
	before.Clients[claude.ID] = binding
	configStore := store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission())
	if err := configStore.Save(before); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper)}
	if err := syncer.CommitProjection(t.Context(), before, before, "setup", codex.ID); err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	if err := syncer.CommitProjection(t.Context(), before, after, "disable", codex.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(helper); err != nil {
		t.Fatalf("explicit active caller lost the owned entrypoint: %v", err)
	}
}

func TestWithdrawingLastClientKeepsUnprovenReaderEntry(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	target := filepath.Join(root, "codex.toml")
	original := []byte("model_provider = \"native\"\n")
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, original, 0o600); err != nil {
		t.Fatal(err)
	}
	helper, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	configStore := store.NewStore(filepath.Join(root, "aigw.toml"), clients.Admission())
	before := testConfig(t, target)
	if err := configStore.Save(before); err != nil {
		t.Fatal(err)
	}
	readers := &CredentialReaders{}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper), Readers: readers}
	if err := syncer.CommitProjection(t.Context(), before, before, "setup"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper+".sha256", []byte("changed receipt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	if err := syncer.CommitProjection(t.Context(), before, after, "disable", codex.ID); err != nil {
		t.Fatalf("a drifted reader entry is kept, not a commit failure: %v", err)
	}
	stored, loadErr := configStore.Load()
	if loadErr != nil || stored.Clients[codex.ID].Enabled {
		t.Fatalf("client withdrawal was not committed: %#v, %v", stored.Clients, loadErr)
	}
	if got, readErr := os.ReadFile(target); readErr != nil || !bytes.Equal(got, original) {
		t.Fatalf("client projection was not withdrawn: %q, %v", got, readErr)
	}
	result, _, pruneErr, ok := readers.Result()
	if !ok || pruneErr != nil || len(result.Removed) != 0 || len(result.Kept) != 1 || result.Kept[0].Path != filepath.Dir(helper) {
		t.Fatalf("recorded prune = %+v, err=%v, ok=%v", result, pruneErr, ok)
	}
	if got, readErr := os.ReadFile(helper + ".sha256"); readErr != nil || string(got) != "changed receipt\n" {
		t.Fatalf("kept entry changed: %q, %v", got, readErr)
	}
}

// ensureReader installs the program at source as the credential reader at
// target, or verifies the one there, as a synchronization does, and returns
// the compensation that removes only what it created.
func ensureReader(source, target string) (func() error, error) {
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		return nil, err
	}
	_, undo, err := program.EnsureEntrypoint(target)
	return undo, err
}
