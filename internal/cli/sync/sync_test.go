package sync

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/app"
	domainreadiness "aigw-cli/internal/app/readiness"
	"aigw-cli/internal/app/synchronization"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/processtest"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"
)

type syncDiscovery struct{ result discovery.Result }

func (candidate syncDiscovery) Discover(...string) discovery.Result { return candidate.result }

func TestDryRunPreservesUnusedChangedCredentialEntrypointWithoutWriting(t *testing.T) {
	store, _ := configuredRepairStore(t)
	root := t.TempDir()
	source := filepath.Join(root, "aigw")
	if err := os.WriteFile(source, []byte("AIGW fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	program, err := secret.ReadProgram(nil, source)
	if err != nil {
		t.Fatal(err)
	}
	helper, err := program.EntrypointPath(filepath.Join(root, "data"), "aigw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ensureReader(source, helper); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper+".sha256", []byte("changed receipt\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	runtime := invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Executable: source, ResolveCredentialPath: func() (string, error) { return helper, nil }, Config: store, Discovery: staticDiscovery{}, Out: &bytes.Buffer{}}
	cmd := NewCommand(runtime)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs([]string{"--dry-run", "--json"})
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("sync dry-run inspected an unused cached entrypoint: %v", err)
	}
	after, readErr := os.ReadFile(store.Path())
	if readErr != nil || !bytes.Equal(after, before) {
		t.Fatalf("sync dry-run changed configuration: %v", readErr)
	}
	if _, statErr := os.Lstat(helper); statErr != nil {
		t.Fatalf("sync dry-run removed a changed helper: %v", statErr)
	}
}

func TestDryRunUsesOneResolvedReaderWithoutWriting(t *testing.T) {
	store, cfg := configuredRepairStore(t)
	root := t.TempDir()
	source, reader := filepath.Join(root, "source"), filepath.Join(root, "data", "credential", "reader")
	cfg.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/claude"), nil)
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	out := &bytes.Buffer{}
	tokens := secret.NewMemoryStore()
	if err := tokens.Set("one", "synthetic-fixture"); err != nil {
		t.Fatal(err)
	}
	runtime := invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: store, Executable: source, Secrets: tokens, Out: out, Discovery: staticDiscovery{}, Host: hostAt(root), ResolveCredentialPath: sync.OnceValues(func() (string, error) {
		calls++
		return reader, nil
	})}
	cmd := NewCommand(runtime)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs([]string{"--dry-run", "--json"})
	err = cmd.Execute()
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Reader *app.CredentialEntrypointPlan `json:"credential_entrypoint"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Reader == nil || result.Reader.Path != reader || result.Reader.Action != "install" || calls != 1 {
		t.Fatalf("preview reader = %+v; resolutions=%d error=%v", result.Reader, calls, err)
	}
	after, err := os.ReadFile(store.Path())
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("preview changed configuration: %v", err)
	}
	if _, err := os.Lstat(reader); !os.IsNotExist(err) {
		t.Fatalf("preview wrote reader: %v", err)
	}
}

func TestSyncMetadataObservationScopeExpiresWithCommand(t *testing.T) {
	store, cfg := configuredRepairStore(t)
	root := t.TempDir()
	source := filepath.Join(root, "source")
	reader := filepath.Join(root, "data", "credential", "reader")
	cfg.SetClientActivation(claude.ID, true, processtest.Program(t, "/opt/claude"), nil)
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	lookups := 0
	tokens := environmentBackend(func(key string) string {
		if key == secret.EnvironmentKey("one") {
			lookups++
			return "synthetic-fixture"
		}
		return ""
	})
	runtime := invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{},
		Config: store, Executable: source, Secrets: tokens, Out: &bytes.Buffer{}, Discovery: staticDiscovery{},
		Host: hostAt(root), ResolveCredentialPath: func() (string, error) { return reader, nil },
	}
	for invocation := 1; invocation <= 2; invocation++ {
		// The composition root opens one availability scope for the commands
		// of each invocation; this test builds the command's context itself.
		runtime.Secrets = secret.ObserveAvailability(tokens)
		cmd := NewCommand(runtime)
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs([]string{"--dry-run", "--json"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if lookups != invocation {
			t.Fatalf("command %d observed Account metadata %d times; want one fresh observation per command", invocation, lookups)
		}
		if _, err := os.Stat(reader); !os.IsNotExist(err) {
			t.Fatalf("dry-run wrote a credential reader: %v", err)
		}
	}
}

// A preview refuses what synchronization refuses, with the same error, and
// reports no plan: here a home without a configuration, whose fix is setup.
func TestDryRunRefusesWhatSynchronizationRefuses(t *testing.T) {
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	execute := func(args ...string) (string, error) {
		out := &bytes.Buffer{}
		command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: configStore, Discovery: syncDiscovery{}, Out: out})
		command.SilenceErrors, command.SilenceUsage = true, true
		command.SetArgs(args)
		err := command.Execute()
		return out.String(), err
	}
	_, refused := execute()
	if problem := terminal.ProblemFor(refused); refused == nil || problem.Title != "Not configured" || problem.Fix != "aigw setup" {
		t.Fatalf("synchronization error = %v (%+v), want the refusal of an empty configuration", refused, problem)
	}
	for _, args := range [][]string{{"--dry-run"}, {"--dry-run", "--json"}} {
		if output, err := execute(args...); err == nil || err.Error() != refused.Error() || output != "" {
			t.Fatalf("%v error = %v, output = %q; want %q and no plan", args, err, output, refused)
		}
	}
	if _, err := os.Stat(configStore.Path()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused synchronization wrote the configuration: %v", err)
	}
}

func TestSyncPropagatesPlanningAndReconciliationFailures(t *testing.T) {
	t.Run("configuration load", func(t *testing.T) {
		command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: store.NewStore(t.TempDir(), clients.Admission())})
		command.SilenceErrors = true
		command.SilenceUsage = true
		if err := command.Execute(); err == nil {
			t.Fatal("configuration load failure was accepted")
		}
	})

	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "planning", args: []string{"--dry-run"}},
		{name: "reconciliation"},
	} {
		t.Run(test.name, func(t *testing.T) {
			configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
			cfg := domain.NewConfig(clients.Admission())
			cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{Responses: "https://one.test/v1"}}
			cfg.Models[domain.NewModelRef("one", "gpt-test")] = domain.Model{
				Label: "One", Provider: "one", Family: "gpt-test", ID: "gpt-test",
				Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
			}
			cfg.SetSelectedModel(codex.ID, domain.NewModelRef("one", "gpt-test"), "")
			cfg.SetClientActivation(codex.ID, true, "/portable/codex", []string{"/portable/config.toml"})
			if err := configStore.Save(cfg); err != nil {
				t.Fatal(err)
			}
			out := &bytes.Buffer{}
			errOut := &bytes.Buffer{}
			command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: configStore, Out: out})
			command.SilenceErrors = true
			command.SilenceUsage = true
			command.SetOut(out)
			command.SetErr(errOut)
			command.SetArgs(test.args)

			err := command.Execute()
			if err == nil || !strings.Contains(errors.Unwrap(err).Error(), "discovery") {
				t.Fatalf("sync error = %v, want discovery failure", err)
			}
			if strings.Contains(out.String(), "completed") {
				t.Fatalf("sync reported completion after failure: %q", out.String())
			}
			combined := strings.ToLower(out.String() + errOut.String())
			for _, residue := range []string{"usage:", "warning", "traceback"} {
				if strings.Contains(combined, residue) {
					t.Fatalf("sync emitted %q after a handled failure: %q", residue, combined)
				}
			}
		})
	}
}

func TestSyncReportsProjectionPlanningAndApplyFailures(t *testing.T) {
	t.Run("planning", func(t *testing.T) {
		configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
		cfg := domain.NewConfig(clients.Admission())
		cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{Responses: "https://one.test/v1"}}
		cfg.Models[domain.NewModelRef("one", "gpt-test")] = domain.Model{
			Label: "One", Provider: "one", Family: "gpt-test", ID: "gpt-test",
			Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
		}
		cfg.SetSelectedModel(codex.ID, domain.NewModelRef("one", "gpt-test"), "")
		cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), []string{""})
		if err := configStore.Save(cfg); err != nil {
			t.Fatal(err)
		}
		command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: configStore, Discovery: syncDiscovery{}, Out: &bytes.Buffer{}})
		command.SilenceErrors = true
		command.SilenceUsage = true
		command.SetArgs([]string{"--dry-run"})
		if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "target is empty") {
			t.Fatalf("planning error = %v", err)
		}
	})
}

func TestSyncRollsBackModelSelectionWhenProjectionFails(t *testing.T) {
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{Responses: "https://one.test/v1"}}
	cfg.Providers["two"] = domain.Provider{Label: "Two", Endpoints: domain.Endpoints{Responses: "https://two.test/v1"}}
	cfg.Models[domain.NewModelRef("one", "gpt-test")] = domain.Model{
		Label: "One", Provider: "one", Family: "gpt-test", ID: "gpt-test",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
	}
	cfg.Models[domain.NewModelRef("two", "gpt-test")] = domain.Model{
		Label: "Two", Provider: "two", Family: "gpt-test", ID: "gpt-test",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
	}
	cfg.SetSelectedModel(codex.ID, domain.NewModelRef("one", "gpt-test"), "")
	cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), []string{t.TempDir()})
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	secretStore := secret.NewMemoryStore()
	if err := secretStore.Set("two", "token"); err != nil {
		t.Fatal(err)
	}
	command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: configStore, Secrets: secretStore, Discovery: syncDiscovery{}, Out: &bytes.Buffer{}})
	command.SilenceErrors = true
	command.SilenceUsage = true

	if err := command.Execute(); err == nil {
		t.Fatal("projection failure after Client Binding selection was accepted")
	}
	after, err := configStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := after.SelectedModel(codex.ID); got != domain.NewModelRef("one", "gpt-test") {
		t.Fatalf("failed sync left Client Binding %q, want rolled-back binding one", got)
	}
}

func TestSyncReportsFailureWhenRepairingAnExistingProjection(t *testing.T) {
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	target := t.TempDir()
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{Responses: "https://one.test/v1"}}
	cfg.Models[domain.NewModelRef("one", "gpt-test")] = domain.Model{
		Label: "One", Provider: "one", Family: "gpt-test", ID: "gpt-test",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}},
	}
	cfg.SetSelectedModel(codex.ID, domain.NewModelRef("one", "gpt-test"), "")
	cfg.SetClientActivation(codex.ID, true, processtest.Program(t, "/opt/codex"), []string{target})
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	command := NewCommand(invocation.Context{Clients: clients.Registry(), Stops: &synchronization.Stops{}, Config: configStore, Discovery: syncDiscovery{}, Out: &bytes.Buffer{}})
	command.SilenceErrors = true
	command.SilenceUsage = true
	if err := command.Execute(); err == nil {
		t.Fatal("existing projection repair failure was accepted")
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

// environmentBackend is the read-only environment backend that getenv
// supplies, as an invocation selects it.
func environmentBackend(getenv func(string) string) secret.Store {
	store, err := secret.Select(secret.Selection{Backend: "env", Getenv: getenv})
	if err != nil {
		panic(err)
	}
	return store
}

// A preview that plans no client file names why when a selected client's
// files wait for its Token.
func TestSyncPreviewSaysAWaitingClientNeedsItsToken(t *testing.T) {
	var out bytes.Buffer
	renderer := terminal.NewRenderer(&out, false)
	cfg := domain.NewConfig(clients.Admission())
	renderSyncPreview(renderer, cfg, syncResult{EnabledClients: 1, State: string(domainreadiness.Configured), waiting: true})
	if err := renderer.Err(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No client file changes until a waiting client's Token is stored") {
		t.Fatalf("preview = %q", out.String())
	}
}
