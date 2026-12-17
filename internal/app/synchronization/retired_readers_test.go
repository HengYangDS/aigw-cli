package synchronization

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/processtest"
	"aigw-cli/internal/store"
)

// TestPreviewProposesRetiredReadersOnlyWithoutEnabledClient previews the
// disable of the last enabled client, which proposes removing the owned
// reader pair without removing it, and the disable of one of two enabled
// clients, which proposes no reader removal.
func TestPreviewProposesRetiredReadersOnlyWithoutEnabledClient(t *testing.T) {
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
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	if _, err := syncer.Preview(before, after); err != nil {
		t.Fatal(err)
	}
	result, isPreview, previewErr, ok := readers.Result()
	if !ok || !isPreview || previewErr != nil || len(result.Removed) != 1 || result.Removed[0].Path != helper {
		t.Fatalf("preview recorded prune = %+v, preview=%v, err=%v, ok=%v", result, isPreview, previewErr, ok)
	}
	if _, err := os.Lstat(helper); err != nil {
		t.Fatalf("preview removed the reader: %v", err)
	}

	both := before.Clone()
	account := both.Providers["gateway"]
	account.Endpoints.Anthropic = "https://gateway.test"
	both.Providers["gateway"] = account
	both.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	both.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	both.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/client"), nil)
	readers = &CredentialReaders{}
	syncer.Readers = readers
	oneDisabled := both.Clone()
	oneDisabled.SetClientActivation(codex.ID, false, "", nil)
	if _, err := syncer.Preview(both, oneDisabled); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := readers.Result(); ok {
		t.Fatal("preview proposed a reader prune while Claude remained enabled")
	}
	if _, err := os.Lstat(helper); err != nil {
		t.Fatalf("preview removed the reader: %v", err)
	}
}

// unconfiguredFixture is a Codex projection with an owned reader whose
// aigw.toml is then removed, as a home that lost its configuration directory.
type unconfiguredFixture struct {
	t             *testing.T
	target        string
	original      string
	helper        string
	configuration string
	statePath     string
	stateBytes    []byte
	projected     []byte
	syncer        Synchronizer
	readers       *CredentialReaders
}

func newUnconfiguredFixture(t *testing.T) *unconfiguredFixture {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	f := &unconfiguredFixture{t: t, target: filepath.Join(root, "codex.toml"), original: "model_provider = \"native\"\n", configuration: filepath.Join(root, "aigw.toml")}
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.target, []byte(f.original), 0o600); err != nil {
		t.Fatal(err)
	}
	helper, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
	if err != nil {
		t.Fatal(err)
	}
	f.helper = helper
	configStore := store.NewStore(f.configuration, clients.Admission())
	before := testConfig(t, f.target)
	if err := configStore.Save(before); err != nil {
		t.Fatal(err)
	}
	f.readers = &CredentialReaders{}
	f.syncer = Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: targetDiscovery(f.target), AIGWExecutable: source, ResolveCredentialPath: readerAt(helper), Readers: f.readers}
	if err := f.syncer.CommitProjection(t.Context(), before, before, "setup"); err != nil {
		t.Fatal(err)
	}
	projected, err := os.ReadFile(f.target)
	if err != nil || !bytes.Contains(projected, []byte("model_provider")) || bytes.Equal(projected, []byte(f.original)) {
		t.Fatalf("setup did not project the Codex file: %q, %v", projected, err)
	}
	f.projected = projected
	canonicalTarget, err := filepath.EvalSymlinks(f.target)
	if err != nil {
		t.Fatal(err)
	}
	f.statePath = canonicalTarget + adapter.StateSuffix
	if f.stateBytes, err = os.ReadFile(f.statePath); err != nil {
		t.Fatalf("setup kept no Codex record: %v", err)
	}
	if err := os.Remove(f.configuration); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *unconfiguredFixture) resetReaders() {
	f.readers = &CredentialReaders{}
	f.syncer.Readers = f.readers
}

// TestUnconfiguredWithdrawalWithdrawsWithoutConfiguration withdraws a client
// file that AIGW wrote when aigw.toml is gone, plans the same withdrawal for a
// preview without writing, creates no configuration, and refuses a file that
// holds AIGW's content without its record without changing it.
func TestUnconfiguredWithdrawalWithdrawsWithoutConfiguration(t *testing.T) {
	f := newUnconfiguredFixture(t)
	t.Run("preview", func(t *testing.T) {
		f.resetReaders()
		plan, err := f.syncer.PreviewUnconfiguredWithdrawal()
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Targets) == 0 || !bytes.Equal(mustReadFile(t, f.target), f.projected) {
			t.Fatalf("preview changed the Codex file or planned nothing: %+v", plan)
		}
		if _, err := os.Lstat(f.configuration); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("preview created a configuration: %v", err)
		}
		if result, isPreview, previewErr, ok := f.readers.Result(); !ok || !isPreview || previewErr != nil || len(result.Removed) != 1 {
			t.Fatalf("preview recorded prune = %+v, preview=%v, err=%v, ok=%v", result, isPreview, previewErr, ok)
		}
	})
	t.Run("withdraw", func(t *testing.T) {
		f.resetReaders()
		changed, err := f.syncer.UnconfiguredWithdrawal(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(changed) != 1 || changed[0] != codex.ID {
			t.Fatalf("withdrawn clients = %v; want [%s]", changed, codex.ID)
		}
		if got := string(mustReadFile(t, f.target)); got != f.original {
			t.Fatalf("Codex file after withdrawal = %q; want %q", got, f.original)
		}
		for _, path := range []string{f.configuration, f.helper, f.statePath} {
			if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unconfigured withdrawal kept %s: %v", path, err)
			}
		}
		if _, _, pruneErr, ok := f.readers.Result(); !ok || pruneErr != nil {
			t.Fatalf("withdrawal did not record its prune: ok=%v err=%v", ok, pruneErr)
		}
	})
	t.Run("unrecorded", f.refuseUnrecorded)
}

// refuseUnrecorded returns the projected file without its record, whose
// withdrawal refuses without changing the file or creating a configuration.
func (f *unconfiguredFixture) refuseUnrecorded(t *testing.T) {
	if err := os.WriteFile(f.target, f.projected, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.statePath, f.stateBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.statePath); err != nil {
		t.Fatal(err)
	}
	if _, err := f.syncer.PreviewUnconfiguredWithdrawal(); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("preview of an unrecorded withdrawal error = %v", err)
	}
	if _, err := f.syncer.UnconfiguredWithdrawal(t.Context()); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("unrecorded withdrawal error = %v", err)
	}
	if !bytes.Equal(mustReadFile(t, f.target), f.projected) {
		t.Fatal("refused withdrawal changed the Codex file")
	}
	if _, err := os.Lstat(f.configuration); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("refused withdrawal created a configuration: %v", err)
	}
}

// TestUnconfiguredWithdrawalRecognizesAUserClaudeModelChange withdraws
// Claude Code's settings when aigw.toml is gone and the user changed the
// model after AIGW projected it: the record's projected model identifies
// what AIGW wrote, so the user's model stays.
func TestUnconfiguredWithdrawalRecognizesAUserClaudeModelChange(t *testing.T) {
	root := t.TempDir()
	settings := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["gateway"] = domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Models[domain.NewModelRef("gateway", "claude-team")] = domain.Model{Label: "Claude", Provider: "gateway", Family: "claude-team", ID: "claude-team", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-team"), "")
	cfg.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/client"), nil)
	configuration := filepath.Join(root, "aigw.toml")
	configStore := store.NewStore(configuration, clients.Admission())
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients, Config: configStore, Discovery: staticDiscovery{}, Host: hostAt(root), AIGWExecutable: filepath.Join(root, "aigw")}
	if err := syncer.CommitProjection(t.Context(), cfg, cfg, "setup"); err != nil {
		t.Fatal(err)
	}
	var projected map[string]any
	if err := json.Unmarshal(mustReadFile(t, settings), &projected); err != nil {
		t.Fatal(err)
	}
	if projected["model"] != "claude-team" {
		t.Fatalf("setup did not project the selected model: %v", projected)
	}
	projected["model"] = "user-model"
	edited, err := json.Marshal(projected)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(configuration); err != nil {
		t.Fatal(err)
	}
	if _, err := syncer.PreviewUnconfiguredWithdrawal(); err != nil {
		t.Fatalf("preview of a Claude withdrawal after a user model change: %v", err)
	}
	if !bytes.Equal(mustReadFile(t, settings), edited) {
		t.Fatal("preview changed Claude settings")
	}
	changed, err := syncer.UnconfiguredWithdrawal(t.Context())
	if err != nil {
		t.Fatalf("Claude withdrawal after a user model change: %v", err)
	}
	if len(changed) != 1 || changed[0] != claude.ID {
		t.Fatalf("withdrawn clients = %v; want [%s]", changed, claude.ID)
	}
	var restored map[string]any
	if err := json.Unmarshal(mustReadFile(t, settings), &restored); err != nil {
		t.Fatal(err)
	}
	if restored["model"] != "user-model" || restored["theme"] != "dark" {
		t.Fatalf("Claude settings after withdrawal = %v; want the user's model and theme", restored)
	}
	if _, present := restored["apiKeyHelper"]; present {
		t.Fatalf("Claude settings after withdrawal kept AIGW's helper: %v", restored)
	}
	if _, err := os.Lstat(settings + adapter.StateSuffix); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("withdrawal kept Claude's record: %v", err)
	}
}

// TestRetiredReaderPruneFailureIsReportedBesideCommit keeps a committed
// withdrawal whose reader prune failed: CommitProjection reports the prune
// failure, and the configuration and client file stay withdrawn.
func TestRetiredReaderPruneFailureIsReportedBesideCommit(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("folder permissions do not bind root")
	}
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	target := filepath.Join(root, "codex.toml")
	original := "model_provider = \"native\"\n"
	if err := os.WriteFile(source, []byte("AIGW executable fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(original), 0o600); err != nil {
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
	locked := filepath.Dir(helper)
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	after := before.Clone()
	after.SetClientActivation(codex.ID, false, "", nil)
	err = syncer.CommitProjection(t.Context(), before, after, "disable", codex.ID)
	if _, retired := errors.AsType[*RetiredReadersError](err); !retired {
		t.Fatalf("commit error = %v; want *RetiredReadersError", err)
	}
	stored, loadErr := configStore.Load()
	if loadErr != nil || stored.Clients[codex.ID].Enabled {
		t.Fatalf("commit rolled back the withdrawal after a prune failure: %#v, %v", stored.Clients, loadErr)
	}
	if got := string(mustReadFile(t, target)); got != original {
		t.Fatalf("commit rolled back the client file after a prune failure: %q", got)
	}
	result, isPreview, pruneErr, ok := readers.Result()
	if !ok || isPreview || pruneErr == nil || len(result.Removed) != 0 || len(result.Kept) != 1 || result.Kept[0].Path != locked {
		t.Fatalf("recorded prune = %+v, preview=%v, err=%v, ok=%v", result, isPreview, pruneErr, ok)
	}
	if _, statErr := os.Lstat(helper); statErr != nil {
		t.Fatalf("failed removal lost the reader: %v", statErr)
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
