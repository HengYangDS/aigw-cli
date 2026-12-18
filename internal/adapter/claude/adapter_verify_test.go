package claude

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
)

func TestClaudeVerificationBoundsClientProcesses(t *testing.T) {
	claudeExecutable := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(claudeExecutable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	claudeConfig := domain.NewConfig(testAdmission())
	claudeConfig.Providers["gateway"] = domain.Provider{Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	claudeConfig.Models[domain.NewModelRef("gateway", "claude-test")] = qualifiedModel("", "gateway", "claude-test", domain.ProtocolAnthropic)
	claudeConfig.SetSelectedModel(ID, domain.NewModelRef("gateway", "claude-test"), "")
	claudeConfig.SetClientActivation(ID, true, claudeExecutable, nil)
	claudeRuntime, err := claudeConfig.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	secretStore := secret.NewMemoryStore()
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	claudeRunner := &captureAdapterRunner{err: errors.New("stop after deadline observation")}
	home := t.TempDir()
	settings := filepath.Join(home, ".claude", "settings.json")
	aigwExecutable := filepath.Join(t.TempDir(), "aigw")
	if _, err := ReconcileSettings(settings, false, claudeRuntime, aigwExecutable, claudeRuntime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	_, _ = (claudeAdapter{}).Verify(context.Background(), adapter.Dependencies{Runner: claudeRunner, Secrets: secretStore, Host: hostAt(home), AIGWExecutable: aigwExecutable}, claudeConfig, claudeRuntime, "")
	if len(claudeRunner.deadlines) != 1 || !claudeRunner.deadlines[0] {
		t.Fatalf("Claude verification deadlines = %#v", claudeRunner.deadlines)
	}
}

func TestClaudeVerificationRequiresTheSynchronizedProjection(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "claude")
	if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig(testAdmission())
	cfg.SetClientActivation(ID, true, executable, nil)
	store := secret.NewMemoryStore()
	if err := store.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runner := &captureAdapterRunner{err: errors.New("client must not start")}
	deps := adapter.Dependencies{Runner: runner, Secrets: store, Host: hostAt(root), AIGWExecutable: filepath.Join(root, "aigw")}
	runtime := domain.Runtime{ProviderID: "gateway", Model: domain.NewModelRef("gateway", "claude-model"), UpstreamModel: "claude-model", Endpoint: "https://gateway.test"}
	_, err := (claudeAdapter{}).Verify(context.Background(), deps, cfg, runtime, "")
	if err == nil || !strings.Contains(err.Error(), "not synchronized") || runner.calls != 0 {
		t.Fatalf("unsynchronized projection: calls=%d error=%v", runner.calls, err)
	}
}

func TestClaudeAdapterReportsExecutableAndSecretFailures(t *testing.T) {
	runtime := domain.Runtime{ProviderID: "gateway"}
	secretStore := secret.NewMemoryStore()
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	dependencies := adapter.Dependencies{Secrets: secretStore}
	cfg := domain.NewConfig(testAdmission())
	if _, err := (claudeAdapter{}).Verify(context.Background(), dependencies, cfg, runtime, ""); err == nil || !strings.Contains(err.Error(), "adapter is disabled") {
		t.Fatalf("Verify() disabled error = %v", err)
	}
	cfg.SetClientActivation(ID, true, "", nil)
	if _, err := (claudeAdapter{}).Verify(context.Background(), dependencies, cfg, runtime, ""); err == nil || err.Error() != "Claude Code program was not found" {
		t.Fatalf("Verify() without a program error = %v", err)
	}

	loop := filepath.Join(t.TempDir(), "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	// A configured executable that cannot be inspected, or that is gone, is
	// reported with the one fix that can help: another executable.
	cfg.SetClientActivation(ID, true, loop, nil)
	status := claudeRegistry().Inspect(context.Background(), adapter.Dependencies{}, cfg, ID, domain.Runtime{})
	if status.Ready || status.Issue != "Claude Code program cannot be inspected" || status.RepairAction != "aigw client edit claude --program <path> or --extensions <dir>" {
		t.Fatalf("status = %#v", status)
	}
	gone := cfg.Clone()
	gone.SetClientActivation(ID, true, filepath.Join(t.TempDir(), "gone"), nil)
	status = claudeRegistry().Inspect(context.Background(), adapter.Dependencies{}, gone, ID, domain.Runtime{})
	if status.Ready || status.Issue != "Claude Code program is missing" || status.RepairAction != "aigw client edit claude --program <path> or --extensions <dir>" {
		t.Fatalf("status = %#v", status)
	}

	if _, err := (claudeAdapter{}).Verify(context.Background(), adapter.Dependencies{}, cfg, runtime, ""); err == nil || !strings.Contains(err.Error(), "secret store is unavailable") {
		t.Fatalf("Verify() error = %v", err)
	}
}

func TestFailedClaudeVerificationProjectionRemovesItsWorkspace(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	_, workspace, err := isolateProjection(domain.Runtime{}, root, "")
	if err == nil {
		t.Fatal("directory source unexpectedly copied as Claude settings")
	}
	if workspace != "" {
		t.Fatalf("failed projection retained workspace %q", workspace)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed projection left temporary resources: %v, %v", entries, err)
	}
}

func TestClaudeVerificationUsesAnIsolatedProjectionForAnUnselectedModel(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "claude")
	if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["gateway"] = domain.Provider{Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Models[domain.NewModelRef("gateway", "claude-selected")] = qualifiedModel("", "gateway", "claude-selected", domain.ProtocolAnthropic)
	cfg.Models[domain.NewModelRef("gateway", "claude-alternate")] = qualifiedModel("", "gateway", "claude-alternate", domain.ProtocolAnthropic)
	cfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "claude-selected"), "")
	cfg.SetClientActivation(ID, true, executable, nil)
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(root, ".claude", "settings.json")
	aigwExecutable := filepath.Join(root, "aigw")
	if _, err := ReconcileSettings(settings, false, selected, aigwExecutable, selected.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := cfg.ResolveRuntime(ID, domain.NewModelRef("gateway", "claude-alternate"))
	if err != nil {
		t.Fatal(err)
	}
	store := secret.NewMemoryStore()
	if err := store.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runner := &captureAdapterRunner{outputs: [][]byte{[]byte(`{"type":"result","is_error":false,"result":"AIGW_OK"}` + "\n")}}
	if _, err := (claudeAdapter{}).Verify(context.Background(), adapter.Dependencies{
		Runner: runner, Secrets: store, Host: hostAt(root), AIGWExecutable: aigwExecutable,
	}, cfg, runtime, "alternate"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(before, after) {
		t.Fatal("explicit Route verification changed the selected Claude projection")
	}
	request := runner.plans[len(runner.plans)-1]
	settingsIndex := slices.Index(request.Args, "--settings")
	if settingsIndex < 0 || settingsIndex+1 >= len(request.Args) {
		t.Fatalf("verification plan has no settings path: %#v", request)
	}
	verificationSettings := request.Args[settingsIndex+1]
	if verificationSettings == settings {
		t.Fatalf("verification settings = %q, want an isolated projection", verificationSettings)
	}
	if _, err := os.Stat(filepath.Dir(verificationSettings)); !os.IsNotExist(err) {
		t.Fatalf("isolated Claude projection survived verification: %s: %v", verificationSettings, err)
	}
}

// A check with no selected Claude model isolates the projection with no
// previous model and runs the session without panicking.
func TestClaudeVerificationWithNoSelectedModelIsolatesTheProjection(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "claude")
	if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	aigwExecutable := filepath.Join(root, "aigw")
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["gateway"] = domain.Provider{Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	cfg.Models[domain.NewModelRef("gateway", "claude-alternate")] = qualifiedModel("", "gateway", "claude-alternate", domain.ProtocolAnthropic)
	cfg.SetClientActivation(ID, true, executable, nil)
	runtime, err := cfg.ResolveRuntime(ID, domain.NewModelRef("gateway", "claude-alternate"))
	if err != nil {
		t.Fatal(err)
	}
	store := secret.NewMemoryStore()
	if err := store.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runner := &captureAdapterRunner{outputs: [][]byte{[]byte(`{"type":"result","is_error":false,"result":"AIGW_OK"}` + "\n")}}
	if _, err := (claudeAdapter{}).Verify(t.Context(), adapter.Dependencies{
		Runner: runner, Secrets: store, Host: hostAt(root), AIGWExecutable: aigwExecutable,
	}, cfg, runtime, "alternate"); err != nil {
		t.Fatal(err)
	}
	request := runner.plans[len(runner.plans)-1]
	settingsIndex := slices.Index(request.Args, "--settings")
	if settingsIndex < 0 || settingsIndex+1 >= len(request.Args) {
		t.Fatalf("verification plan has no settings path: %#v", request)
	}
	if _, err := os.Stat(filepath.Dir(request.Args[settingsIndex+1])); !os.IsNotExist(err) {
		t.Fatalf("isolated Claude projection survived verification: %v", err)
	}
}

func TestClaudeVerificationRefusesUnresolvedSelectionBeforeInvocation(t *testing.T) {
	for _, failure := range []string{"selected route", "retained reader"} {
		t.Run(failure, func(t *testing.T) {
			home := t.TempDir()
			settings := filepath.Join(home, ".claude", "settings.json")
			if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(settings, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			executable := filepath.Join(t.TempDir(), "claude")
			if err := os.WriteFile(executable, []byte("fixture"), 0o700); err != nil {
				t.Fatal(err)
			}
			cfg := domain.NewConfig(testAdmission())
			cfg.Providers["gateway"] = domain.Provider{Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
			cfg.Models[domain.NewModelRef("gateway", "claude-test")] = qualifiedModel("", "gateway", "claude-test", domain.ProtocolAnthropic)
			binding := domain.ClientBinding{Model: domain.NewModelRef("gateway", "claude-test"), Enabled: true, Program: executable}
			cfg.Clients[ID] = binding
			selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
			if err != nil {
				t.Fatal(err)
			}
			store := secret.NewMemoryStore()
			if err := store.Set("gateway", "fixture-token"); err != nil {
				t.Fatal(err)
			}
			runner := &captureAdapterRunner{}
			deps := adapter.Dependencies{Runner: runner, Secrets: store, Host: hostAt(home)}
			want := "unknown model"
			if failure == "selected route" {
				binding.Model = domain.NewModelRef("gateway", "missing")
				cfg.Clients[ID] = binding
			} else {
				_, deps.AIGWExecutable = versionedReaders(t)
				if err := os.Remove(settings); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(settings, 0o700); err != nil {
					t.Fatal(err)
				}
				want = "retained"
			}
			if _, err := (claudeAdapter{}).Verify(t.Context(), deps, cfg, selected, ""); err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("verification refusal = %v, want %q", err, want)
			}
			if len(runner.plans) != 0 {
				t.Fatalf("verification invoked a client before resolving its selection: %#v", runner.plans)
			}
		})
	}
}

func versionedReaders(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	paths := make([]string, 0, 2)
	for _, version := range []string{"predecessor", "successor"} {
		source := filepath.Join(root, version)
		if err := os.WriteFile(source, []byte(version), 0o700); err != nil {
			t.Fatal(err)
		}
		reader, err := versionedReaderPath(filepath.Join(root, "data"), source, "aigw")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ensureReader(source, reader); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, reader)
	}
	return paths[0], paths[1]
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

// versionedReaderPath is the versioned credential reader below dataDir for
// the program at source, as the program names its own.
func versionedReaderPath(dataDir, source, installName string) (string, error) {
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		return "", err
	}
	return program.EntrypointPath(dataDir, installName)
}
