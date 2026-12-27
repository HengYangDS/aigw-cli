package client

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/platform/processtest"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"

	"github.com/spf13/cobra"
)

type adapterDiscovery struct{ result discovery.Result }

// hostAt observes home as the user's home directory, so Claude Code's settings
// file is home/.claude/settings.json.
func hostAt(home string) discovery.Host {
	return discovery.Host{GOOS: goruntime.GOOS, Home: home, Env: map[string]string{"HOME": home}}
}

// claudeSettingsPath returns the Claude Code settings file on host.
func claudeSettingsPath(t testing.TB, host discovery.Host) string {
	t.Helper()
	path, err := claude.SettingsPath(host)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func (d adapterDiscovery) Discover(...string) discovery.Result { return d.result }

type adapterRunner struct {
	plans []process.Plan
	err   error
}

func (r *adapterRunner) RunCapture(_ context.Context, plan process.Plan) ([]byte, error) {
	if !slices.Equal(plan.Args, []string{"--version"}) && !slices.Equal(plan.Args, []string{"debug", "models", "--bundled"}) {
		r.plans = append(r.plans, plan)
	}
	return nil, r.err
}

func (r *adapterRunner) RunCaptureStreams(ctx context.Context, plan process.Plan) ([]byte, []byte, error) {
	output, err := r.RunCapture(ctx, plan)
	return output, nil, err
}

func adapterConfig() domain.Config {
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["gateway"] = domain.Provider{
		Label: "Gateway",
		Endpoints: domain.Endpoints{
			Anthropic: "https://gateway.test",
			Responses: "https://gateway.test/v1",
		},
	}
	cfg.Models[domain.NewModelRef("gateway", "claude-test")] = domain.Model{Label: "Claude", Provider: "gateway", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.Models[domain.NewModelRef("gateway", "codex-test")] = domain.Model{Label: "Codex", Provider: "gateway", Family: "codex-test", ID: "codex-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}}}
	cfg.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	cfg.SetSelectedModel(codex.ID, domain.NewModelRef("gateway", "codex-test"), "")
	return cfg
}

func adapterRuntime(t *testing.T, cfg domain.Config) (invocation.Context, *bytes.Buffer, secret.Store, *adapterRunner) {
	t.Helper()
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	secretStore := secret.NewMemoryStore()
	runner := &adapterRunner{}
	return invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Executable: filepath.Join(t.TempDir(), "aigw"),
		Config:     configStore,
		Host:       hostAt(t.TempDir()),
		Secrets:    secretStore,
		Out:        out,
		Runner:     runner,
		Discovery:  adapterDiscovery{},
	}, out, secretStore, runner
}

// executeAdapter runs `aigw client <args>`.
func executeAdapter(t *testing.T, runtime invocation.Context, args ...string) error {
	t.Helper()
	root := &cobra.Command{Use: "aigw", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(NewCommand(runtime))
	root.SetArgs(append([]string{"client"}, args...))
	return root.Execute()
}

// Enable refuses a declaration of the program that cannot hold, before it
// changes anything: both declarations, an extensions directory for a client
// without an editor extension, an extensions directory that resolves to no
// program, a program that cannot run and a program inside one installed
// version of the client's extension.
func TestEnableRejectsInvalidInputsBeforeMutation(t *testing.T) {
	cfg := adapterConfig()
	runtime, _, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(runtime.Config.Path())
	if err != nil {
		t.Fatal(err)
	}
	extensions := t.TempDir()
	versioned := filepath.Join(extensions, "anthropic.claude-code-2.1.0", "resources", "native-binary", "claude")
	processtest.Write(t, versioned, processtest.Failing)
	empty := t.TempDir()
	for _, test := range []struct {
		name string
		args []string
		want string
		fix  string
	}{
		{name: "unknown client", args: []string{"enable", "future", "--program", processtest.Program(t, "/opt/future")}, want: `unknown client "future"`},
		{name: "codex target required", args: []string{"enable", codex.ID, "--program", processtest.Program(t, "/opt/codex")}, want: "requires at least one --target"},
		{name: "both declarations", args: []string{"enable", claude.ID, "--program", processtest.Program(t, "/opt/claude"), "--extensions", extensions}, want: "--program and --extensions are mutually exclusive"},
		{name: "extensions for Hermes", args: []string{"enable", "hermes", "--extensions", extensions}, want: "Hermes has no editor extension, so it names its program with --program"},
		{
			name: "extensions without the program", args: []string{"enable", claude.ID, "--extensions", empty},
			want: "The extensions directory holds no installed Claude Code extension (anthropic.claude-code) for this host",
			fix:  "aigw client edit claude --program <path> or --extensions <dir>",
		},
		{name: "a program that cannot run", args: []string{"enable", claude.ID, "--program", filepath.Join(empty, "claude")}, want: "is not a file that can run"},
		{
			name: "a program inside an installed version", args: []string{"enable", claude.ID, "--program", versioned},
			want: "lies in one installed version of the Claude Code extension, which the next version replaces",
			fix:  "aigw client enable claude --extensions " + extensions,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := executeAdapter(t, runtime, test.args...)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			if fix := terminal.ProblemFor(err).Fix; test.fix != "" && fix != test.fix {
				t.Fatalf("fix = %q, want %q", fix, test.fix)
			}
			if after, err := os.ReadFile(runtime.Config.Path()); err != nil || !bytes.Equal(after, saved) {
				t.Fatalf("a refused enable changed the configuration: %v", err)
			}
		})
	}
}

func TestEnableRejectsInvalidConfigurationAndMissingSecret(t *testing.T) {
	// The file loses the Anthropic endpoint that Claude's selection uses.
	runtime, _, _, _ := adapterRuntime(t, adapterConfig())
	saved, err := os.ReadFile(runtime.Config.Path())
	if err != nil {
		t.Fatal(err)
	}
	missingEndpoint := strings.Replace(string(saved), "anthropic = 'https://gateway.test', ", "", 1)
	if missingEndpoint == string(saved) {
		t.Fatalf("the fixture has no Anthropic endpoint to remove:\n%s", saved)
	}
	if err := os.WriteFile(runtime.Config.Path(), []byte(missingEndpoint), 0o600); err != nil {
		t.Fatal(err)
	}
	err = executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/opt/claude"))
	if err == nil || !strings.Contains(err.Error(), "endpoint") {
		t.Fatalf("missing endpoint error = %v", err)
	}

	runtime, _, _, _ = adapterRuntime(t, adapterConfig())
	err = executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/opt/claude"))
	if err == nil || !strings.Contains(err.Error(), "is missing a Token") {
		t.Fatalf("missing token error = %v", err)
	}
}

func TestEnableClaudePersistsOnlyTheRealExecutable(t *testing.T) {
	cfg := adapterConfig()
	runtime, out, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(t.TempDir(), "Claude Code", "bin", "claude")
	processtest.Write(t, executable, processtest.Failing)
	if err := executeAdapter(t, runtime, "enable", claude.ID, "--program", executable); err != nil {
		t.Fatal(err)
	}
	got, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	adapter := got.Clients[claude.ID]
	if !adapter.Enabled || adapter.Program != executable {
		t.Fatalf("saved adapter = %#v", adapter)
	}
	if !strings.Contains(out.String(), "Client enabled") {
		t.Fatalf("output = %q", out.String())
	}

	err = executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/replacement"))
	if err == nil || !strings.Contains(err.Error(), "already enabled") {
		t.Fatalf("duplicate enable error = %v", err)
	}
}

func TestEnableCodexValidatesTargetsAndPersistsProjection(t *testing.T) {
	cfg := adapterConfig()
	runtime, _, secretStore, runner := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "configuration.toml")
	if err := os.WriteFile(target, []byte("model = \"original\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime.Discovery = adapterDiscovery{result: discovery.Result{Surfaces: []discovery.Surface{{
		ID:         string(codex.HomeDefault),
		ConfigPath: target,
		Present:    true,
	}}}}

	if err := executeAdapter(t, runtime, "enable", codex.ID, "--program", processtest.Program(t, "/opt/codex"), "--target", target); err != nil {
		t.Fatal(err)
	}
	got, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	adapter := got.Clients[codex.ID]
	if want, _ := filepath.Abs(processtest.Program(t, "/opt/codex")); !adapter.Enabled || adapter.Program != want || len(adapter.Targets) != 1 || adapter.Targets[0] != target {
		t.Fatalf("saved adapter = %#v", adapter)
	}
	if len(runner.plans) != 0 {
		t.Fatalf("authentication plans = %#v", runner.plans)
	}
	projected, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(projected), "AIGW managed provider") {
		t.Fatalf("target was not projected: %s", projected)
	}
}

func TestEnableCodexRejectsUnsafeTargetsAndUnavailableDiscovery(t *testing.T) {
	cfg := adapterConfig()
	runtime, _, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}

	runtime.Discovery = nil
	err := executeAdapter(t, runtime, "enable", codex.ID, "--program", processtest.Program(t, "/opt/codex"), "--target", "/tmp/configuration.toml")
	if err == nil || !strings.Contains(err.Error(), "discovery is unavailable") {
		t.Fatalf("nil discovery error = %v", err)
	}

	executable := filepath.Join(t.TempDir(), "codex")
	runtime.Discovery = adapterDiscovery{result: discovery.Result{Surfaces: []discovery.Surface{{ID: string(codex.HomeDefault), Executable: executable}}}}
	err = executeAdapter(t, runtime, "enable", codex.ID, "--program", processtest.Program(t, "/opt/codex"), "--target", executable)
	if err == nil || !strings.Contains(err.Error(), "executable") {
		t.Fatalf("executable target error = %v", err)
	}

	foreign := filepath.Join(t.TempDir(), "configuration.toml")
	runtime.Discovery = adapterDiscovery{result: discovery.Result{Surfaces: []discovery.Surface{{ID: "foreign-surface", ConfigPath: foreign}}}}
	err = executeAdapter(t, runtime, "enable", codex.ID, "--program", processtest.Program(t, "/opt/codex"), "--target", foreign)
	if err == nil || !strings.Contains(err.Error(), "foreign-surface") {
		t.Fatalf("foreign target error = %v", err)
	}
}

func TestEnableClaudeDoesNotRequireAnAIGWLauncherDirectory(t *testing.T) {
	cfg := adapterConfig()
	runtime, _, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	err := executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/opt/claude/claude"))
	if err != nil {
		t.Fatal(err)
	}
	got, loadErr := runtime.Config.Load()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if !got.Clients[claude.ID].Enabled {
		t.Fatal("Claude adapter was not enabled")
	}
}

type unavailableAdapterSecretStore struct{}

func (unavailableAdapterSecretStore) Get(string) (string, error) {
	return "", errors.New("secret store must not be accessed")
}

func (unavailableAdapterSecretStore) Set(string, string) error {
	return errors.New("secret store must not be accessed")
}

func (unavailableAdapterSecretStore) Delete(string) error {
	return errors.New("secret store must not be accessed")
}

func (unavailableAdapterSecretStore) Exists(string) (bool, error) {
	return false, errors.New("secret store must not be accessed")
}

func TestDisableHandlesUnknownAndAlreadyDisabledClients(t *testing.T) {
	runtime, out, _, _ := adapterRuntime(t, adapterConfig())
	err := executeAdapter(t, runtime, "disable", "future")
	if err == nil || !strings.Contains(err.Error(), `unknown client "future"`) {
		t.Fatalf("unknown client error = %v", err)
	}
	if err := executeAdapter(t, runtime, "disable", codex.ID); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Already disabled") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestDisableClaudeRemovesOnlyTheAIGWAdapter(t *testing.T) {
	cfg := adapterConfig()
	runtime, out, secretStore, _ := adapterRuntime(t, cfg)
	if err := os.MkdirAll(filepath.Dir(claudeSettingsPath(t, runtime.Host)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(claudeSettingsPath(t, runtime.Host), []byte("{\n  \"theme\": \"dark\"\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	if err := executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/opt/claude/claude")); err != nil {
		t.Fatal(err)
	}
	verified, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Config.SaveVerifiedCheckpoint(t.Context(), verified, sessions(claude.ID), nil); err != nil {
		t.Fatal(err)
	}
	if err := executeAdapter(t, runtime, "disable", claude.ID); err != nil {
		t.Fatal(err)
	}
	got, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if adapter, ok := got.Clients[claude.ID]; !ok || adapter.Enabled {
		t.Fatalf("explicit disabled intent was not retained: %#v", got.Clients)
	}
	if got.SelectedModel(claude.ID) != domain.NewModelRef("gateway", "claude-test") || got.Models[domain.NewModelRef("gateway", "claude-test")].Provider != "gateway" {
		t.Fatalf("capability configuration changed: %#v", got)
	}
	if token, err := secretStore.Get("gateway"); err != nil || token != "token" {
		t.Fatalf("credential = %q, %v; want preserved", token, err)
	}
	settings, err := os.ReadFile(claudeSettingsPath(t, runtime.Host))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), `"theme": "dark"`) || strings.Contains(string(settings), "apiKeyHelper") || strings.Contains(string(settings), "ANTHROPIC_BASE_URL") {
		t.Fatalf("restored Claude settings = %s", settings)
	}
	for _, path := range []string{claudeSettingsPath(t, runtime.Host) + ".aigw-state.json", strings.TrimSuffix(runtime.Config.Path(), ".toml") + ".verified.json"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("retired AIGW state remains at %s: %v", path, err)
		}
	}
	backup, err := runtime.Config.LoadBackup()
	if err != nil || !backup.Clients[claude.ID].Enabled {
		t.Fatalf("explicit previous configuration = %#v, %v", backup, err)
	}
	if !strings.Contains(out.String(), "Client disabled") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestDisableClaudeDoesNotInspectForeignFilesystemEntries(t *testing.T) {
	cfg := adapterConfig()
	cfg.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/claude/claude"), nil)
	runtime, _, _, _ := adapterRuntime(t, cfg)
	err := executeAdapter(t, runtime, "disable", claude.ID)
	if err != nil {
		t.Fatal(err)
	}
	got, loadErr := runtime.Config.Load()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if got.Clients[claude.ID].Enabled {
		t.Fatal("Claude adapter remains enabled")
	}
}

func TestDisableCodexRestoresProjection(t *testing.T) {
	cfg := adapterConfig()
	runtime, _, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "configuration.toml")
	original := "model = \"original\"\n"
	if err := os.WriteFile(target, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	runtime.Discovery = adapterDiscovery{result: discovery.Result{Surfaces: []discovery.Surface{{
		ID: string(codex.HomeDefault), ConfigPath: target,
	}}}}
	if err := executeAdapter(t, runtime, "enable", codex.ID, "--program", processtest.Program(t, "/opt/codex"), "--target", target); err != nil {
		t.Fatal(err)
	}
	if err := executeAdapter(t, runtime, "disable", codex.ID); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("restored target = %q", data)
	}
}

func TestCommandsPropagateConfigurationLoadErrors(t *testing.T) {
	badPath := t.TempDir()
	runtime := invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Config:    store.NewStore(badPath, clients.Admission()),
		Secrets:   secret.NewMemoryStore(),
		Out:       &bytes.Buffer{},
		Discovery: adapterDiscovery{},
	}
	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "list", args: []string{"list"}},
		{name: "enable", args: []string{"enable", claude.ID, "--program", processtest.Program(t, "/opt/claude")}},
		{name: "edit", args: []string{"edit", codex.ID, "--direct"}},
		{name: "disable", args: []string{"disable", codex.ID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := executeAdapter(t, runtime, test.args...); err == nil {
				t.Fatal("expected configuration load error")
			}
		})
	}
}

func TestEnablePropagatesRuntimeResolutionError(t *testing.T) {
	cfg := adapterConfig()
	delete(cfg.Clients, claude.ID)
	runtime, _, secretStore, _ := adapterRuntime(t, cfg)
	if err := secretStore.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	err := executeAdapter(t, runtime, "enable", claude.ID, "--program", processtest.Program(t, "/opt/claude"))
	if err == nil || !strings.Contains(err.Error(), "no model selected") {
		t.Fatalf("runtime error = %v", err)
	}
}

// A configured Codex file that does not exist, and of which AIGW keeps no
// record, holds nothing to withdraw, so disabling Codex succeeds and reports
// the file as absent. One whose record AIGW keeps is refused, naming the
// record, and the configuration is unchanged.
func TestDisableCodexWithAMissingConfigurationFile(t *testing.T) {
	cfg := adapterConfig()
	target := filepath.Join(t.TempDir(), "missing", "configuration.toml")
	cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), []string{target})
	runtime, out, _, _ := adapterRuntime(t, cfg)
	if err := executeAdapter(t, runtime, "disable", codex.ID, "--json"); err != nil {
		t.Fatalf("disable of a Codex whose file is gone = %v", err)
	}
	if !strings.Contains(out.String(), `"state": "disabled"`) {
		t.Fatalf("disable document = %s", out)
	}
	got, err := runtime.Config.Load()
	if err != nil || got.Clients[codex.ID].Enabled {
		t.Fatalf("Codex stays enabled: %v", err)
	}

	recorded := filepath.Join(t.TempDir(), "configuration.toml")
	if err := os.WriteFile(recorded+".aigw-state.json", []byte(`{"managed_block_hash":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), []string{recorded})
	runtime, _, _, _ = adapterRuntime(t, cfg)
	err = executeAdapter(t, runtime, "disable", codex.ID)
	if problem := terminal.ProblemFor(err); !strings.Contains(problem.Title, "AIGW's record of it, configuration.toml.aigw-state.json, remains") ||
		!strings.Contains(problem.Fix, "delete configuration.toml.aigw-state.json in its folder") {
		t.Fatalf("disable with a remaining record = %q, fix %q", problem.Title, problem.Fix)
	}
	if got, err := runtime.Config.Load(); err != nil || !got.Clients[codex.ID].Enabled {
		t.Fatalf("a refused disable changed the configuration: %v", err)
	}
}

// sessions records clients, each of which completed a session, in a verified
// snapshot.
func sessions(clients ...string) []store.VerifiedClient {
	verified := make([]store.VerifiedClient, 0, len(clients))
	for _, client := range clients {
		verified = append(verified, store.VerifiedClient{Client: client, Depth: "client"})
	}
	return verified
}

func (store unavailableAdapterSecretStore) Observe(account string) secret.TokenObservation {
	present, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (store unavailableAdapterSecretStore) List() ([]string, error) { return nil, nil }

func (store unavailableAdapterSecretStore) Unused([]string) ([]string, error) { return nil, nil }

func (store unavailableAdapterSecretStore) ReadOnly() bool { return false }

func (store unavailableAdapterSecretStore) EnvironmentVariables(string) []string { return nil }

func (store unavailableAdapterSecretStore) View(secret.Kind) (secret.Store, error) { return store, nil }
