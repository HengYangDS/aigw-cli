package credential

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/secret/native"
	"aigw-cli/internal/store"
	"aigw-cli/internal/terminal"
)

func TestCredentialHelperPrintsOnlyTheProjectedProviderToken(t *testing.T) {
	for _, client := range clients.Admission().IDs() {
		for _, change := range []string{"none", "token", "model", "label"} {
			t.Run(client+"/"+change, func(t *testing.T) {
				runtime, buffer := helperRuntime(t, client, true)
				args := helperArgs(t, runtime, client)
				if err := runtime.Secrets.Set("gateway", "original-token"); err != nil {
					t.Fatal(err)
				}
				want := "original-token\n"
				if change == "token" {
					if err := runtime.Secrets.Set("gateway", "rotated-token"); err != nil {
						t.Fatal(err)
					}
					want = "rotated-token\n"
				}
				cfg, err := runtime.Config.Load()
				if err != nil {
					t.Fatal(err)
				}
				route := cfg.Models[clientModel(client)]
				switch change {
				case "model":
					route.Family = "another-model"
				case "label":
					route.Label = "Another label"
				}
				cfg.Models[clientModel(client)] = route
				if err := runtime.Config.Save(cfg); err != nil {
					t.Fatal(err)
				}
				command := NewCommand(runtime)
				if !command.Hidden {
					t.Fatal("credential helper must remain hidden")
				}
				if err := command.RunE(command, args); err != nil {
					t.Fatal(err)
				}
				if got := buffer.String(); got != want {
					t.Fatalf("matching projection output = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestCredentialHelperNamesReaderAndStage(t *testing.T) {
	for _, stage := range []string{"read", "parse", "parse a field of the view"} {
		t.Run(stage, func(t *testing.T) {
			runtime, stdout := helperRuntime(t, codex.ID, true)
			runtime.Version = "9.8.7"
			args := helperArgs(t, runtime, codex.ID)
			path := runtime.Config.Path()
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"AIGW 9.8.7 credential reader", "configuration parse stage", "aigw sync", "reload the client"}
			switch stage {
			case "read":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
				_, readErr := os.ReadFile(path)
				failure, ok := errors.AsType[*os.PathError](readErr)
				if !ok {
					t.Fatalf("directory read error = %v, want a path error", readErr)
				}
				want = []string{"AIGW 9.8.7 credential reader", "configuration read stage", "(" + failure.Op + ": " + failure.Err.Error() + ")", "read access", "aigw config path"}
			case "parse":
				data = []byte("[invalid configuration")
			default:
				data = editConfiguration(t, data, "enabled = true", "enabled = 'yes'")
			}
			if stage != "read" {
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			command := NewCommand(runtime)
			err = command.RunE(command, args)
			var stderr bytes.Buffer
			terminal.RenderCredentialError(terminal.NewRenderer(&stderr, false), err)
			diagnostic := stderr.String()
			if err == nil || stdout.Len() != 0 {
				t.Fatalf("error=%v stdout=%q", err, stdout.String())
			}
			for _, text := range want {
				if !strings.Contains(diagnostic, text) {
					t.Fatalf("diagnostic lacks %q:\n%s", text, diagnostic)
				}
			}
			// The diagnostic names no path or configuration content, and no
			// doctor, which loads the same configuration and fails the same way.
			if strings.Contains(diagnostic, filepath.Dir(path)) || strings.Contains(diagnostic, "'yes'") || strings.Contains(diagnostic, "aigw check --depth local") {
				t.Fatalf("diagnostic disclosed a path or configuration content, or named doctor:\n%s", diagnostic)
			}
		})
	}
}

func TestCredentialHelperResolvesAnUnselectedModelProjection(t *testing.T) {
	for _, client := range clients.Admission().IDs() {
		t.Run(client, func(t *testing.T) {
			runtime, buffer := helperRuntime(t, client, true)
			cfg, err := runtime.Config.Load()
			if err != nil {
				t.Fatal(err)
			}
			account := domain.Provider{Label: "Alternate"}
			spec, _ := clients.Admission().Spec(client)
			if spec.EndpointProtocols[0] == domain.ProtocolAnthropic {
				account.Endpoints.Anthropic = "https://alternate.test"
			} else {
				account.Endpoints.Responses = "https://alternate.test/v1"
			}
			cfg.Providers["alternate"] = account
			alternate := domain.NewModelRef("alternate", client+"-alternate")
			cfg.Models[alternate] = domain.Model{
				Label: "Alternate", Provider: "alternate", ID: client + "-alternate",
				Protocols: map[domain.EndpointProtocol][]domain.Capability{spec.EndpointProtocols[0]: {}},
			}
			if err := runtime.Config.Save(cfg); err != nil {
				t.Fatal(err)
			}
			if err := runtime.Secrets.Set("alternate", "alternate-token"); err != nil {
				t.Fatal(err)
			}
			projection, err := cfg.ResolveRuntime(client, alternate)
			if err != nil {
				t.Fatal(err)
			}
			command := NewCommand(runtime)
			err = command.RunE(command, []string{client, projection.CredentialProjectionFingerprint(client)})
			if err != nil {
				t.Fatal(err)
			}
			if got := buffer.String(); got != "alternate-token\n" {
				t.Fatalf("unselected Route credential = %q", got)
			}
		})
	}
}

func TestCredentialHelperResolvesEveryProjectedModelProtocol(t *testing.T) {
	runtime, buffer := helperRuntime(t, hermes.ID, true)
	cfg, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	account := cfg.Providers["gateway"]
	account.Endpoints.Chat = "https://gateway.test/chat/v1"
	cfg.Providers["gateway"] = account
	route := cfg.Models[clientModel(hermes.ID)]
	route.Protocols = map[domain.EndpointProtocol][]domain.Capability{
		domain.ProtocolResponses: {},
		domain.ProtocolChat:      {},
	}
	cfg.Models[clientModel(hermes.ID)] = route
	if err := runtime.Config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Secrets.Set("gateway", "gateway-token"); err != nil {
		t.Fatal(err)
	}
	projection, err := cfg.ResolveRuntime(hermes.ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	projection.Protocol = domain.ProtocolChat
	projection.Endpoint = account.Endpoints.Chat

	command := NewCommand(runtime)
	if err := command.RunE(command, []string{hermes.ID, projection.CredentialProjectionFingerprint(hermes.ID)}); err != nil {
		t.Fatal(err)
	}
	if got := buffer.String(); got != "gateway-token\n" {
		t.Fatalf("alternate protocol credential = %q", got)
	}
}

func TestCredentialHelperRejectsStaleBindingBeforeSecretAccess(t *testing.T) {
	for _, client := range clients.Admission().IDs() {
		for _, change := range []string{"client", "account", "endpoint"} {
			t.Run(client+"/"+change, func(t *testing.T) {
				runtime, buffer := helperRuntime(t, client, true)
				cfg, err := runtime.Config.Load()
				if err != nil {
					t.Fatal(err)
				}
				projection, err := cfg.ResolveRuntime(client, domain.ModelRef{})
				if err != nil {
					t.Fatal(err)
				}
				fingerprintClient := client
				switch change {
				case "client":
					fingerprintClient = "another-client"
				case "account":
					// The model moves to another provider with the same
					// endpoints, and its provider goes.
					cfg.Providers["other"] = cfg.Providers[projection.ProviderID]
					delete(cfg.Providers, projection.ProviderID)
					route := cfg.Models[clientModel(client)]
					delete(cfg.Models, route.Ref())
					route.Provider = "other"
					cfg.Models[route.Ref()] = route
					binding := cfg.Clients[client]
					binding.Model = route.Ref()
					cfg.Clients[client] = binding
				case "endpoint":
					account := cfg.Providers[projection.ProviderID]
					account.Endpoints = domain.Endpoints{
						Anthropic: "https://other.test",
						Responses: "https://other.test/v1",
					}
					cfg.Providers[projection.ProviderID] = account
				}
				if err := runtime.Config.Save(cfg); err != nil {
					t.Fatal(err)
				}
				store := &refusingSecretStore{}
				runtime.Secrets = store
				command := NewCommand(runtime)
				err = command.RunE(command, []string{client, projection.CredentialProjectionFingerprint(fingerprintClient)})
				if err == nil || !strings.Contains(err.Error(), "no longer matches") {
					t.Fatalf("stale projection error = %v", err)
				}
				if got := buffer.String(); got != "" || store.getCalls != 0 || store.existsCalls != 0 {
					t.Fatalf("stale projection accessed credentials: stdout=%q get=%d exists=%d", got, store.getCalls, store.existsCalls)
				}
			})
		}
	}
}

func TestClaudeCredentialHelperFailsClosedWithoutWritingStdout(t *testing.T) {
	for name := range map[string]bool{"wrong client": true, "load": true, "disabled": true, "route": true, "secret": true} {
		t.Run(name, func(t *testing.T) {
			runtime, buffer := helperRuntime(t, claude.ID, true)
			args := helperArgs(t, runtime, claude.ID)
			switch name {
			case "load":
				runtime.Config = store.NewStore(t.TempDir(), clients.Admission())
			case "disabled":
				runtime, buffer = helperRuntime(t, claude.ID, false)
			case "route":
				cfg, err := runtime.Config.Load()
				if err != nil {
					t.Fatal(err)
				}
				route := cfg.Models[clientModel(claude.ID)]
				route.Family = "changed-after-projection"
				cfg.Models[clientModel(claude.ID)] = route
				if err := runtime.Config.Save(cfg); err != nil {
					t.Fatal(err)
				}
			}
			argument := claude.ID
			if name == "wrong client" {
				argument = "unsupported"
			}
			command := NewCommand(runtime)
			args[0] = argument
			err := command.RunE(command, args)
			if err == nil || buffer.Len() != 0 {
				t.Fatalf("error=%v stdout=%q", err, buffer.String())
			}
		})
	}
}

func TestCredentialCommandRequiresProjectionFingerprintBeforeSecretAccess(t *testing.T) {
	runtime, buffer := helperRuntime(t, codex.ID, true)
	store := &refusingSecretStore{}
	runtime.Secrets = store
	command := NewCommand(runtime)
	command.SetArgs([]string{codex.ID})
	command.SetOut(&bytes.Buffer{})
	command.SetErr(&bytes.Buffer{})
	err := command.Execute()
	if err == nil || !strings.Contains(err.Error(), "accepts 2 arg(s)") {
		t.Fatalf("credential command error = %v", err)
	}
	if store.getCalls != 0 || store.existsCalls != 0 || buffer.Len() != 0 {
		t.Fatal("incomplete invocation accessed or emitted credential bytes")
	}
}

func TestCredentialHelperUsesAccountTokenLanguage(t *testing.T) {
	runtime, stdout := helperRuntime(t, claude.ID, true)
	command := NewCommand(runtime)

	if command.Short != "Read the provider Token that a client file's fingerprint names" {
		t.Fatalf("short help = %q", command.Short)
	}
	err := command.RunE(command, helperArgs(t, runtime, claude.ID))
	var stderr bytes.Buffer
	terminal.RenderCredentialError(terminal.NewRenderer(&stderr, false), err)
	if err == nil || stdout.Len() != 0 || !strings.Contains(stderr.String(), "claude Token is not configured") ||
		!strings.Contains(stderr.String(), "aigw check --depth local") || strings.Contains(stderr.String(), "gateway") {
		t.Fatalf("credential error = %v, output = %q", err, stderr.String())
	}
}

func TestClaudeCredentialHelperPropagatesOutputFailure(t *testing.T) {
	runtime, _ := helperRuntime(t, claude.ID, true)
	if err := runtime.Secrets.Set("gateway", "secret-token"); err != nil {
		t.Fatal(err)
	}
	writeErr := errors.New("write failed")
	runtime.Out = failingWriter{err: writeErr}
	command := NewCommand(runtime)
	if err := command.RunE(command, helperArgs(t, runtime, claude.ID)); !errors.Is(err, writeErr) {
		t.Fatalf("error=%v", err)
	}
}

func TestCredentialHelperRedactsBackendDiagnostics(t *testing.T) {
	runtime, stdout := helperRuntime(t, codex.ID, true)
	store := &refusingSecretStore{readError: errors.New("locked login Keychain at /private/account-token")}
	runtime.Secrets = store
	command := NewCommand(runtime)
	err := command.RunE(command, helperArgs(t, runtime, codex.ID))
	var stderr bytes.Buffer
	renderer := terminal.NewRenderer(&stderr, false)
	terminal.RenderCredentialError(renderer, err)
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "Token could not be read") ||
		!strings.Contains(stderr.String(), "unlock the native store if locked") {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
	if store.getCalls != 1 || store.existsCalls != 0 || strings.Contains(stderr.String(), "/private/account-token") {
		t.Fatalf("raw backend error escaped the credential boundary: %q", stderr.String())
	}
}

// clientModel is the model that helperRuntime gives client.
func clientModel(client string) domain.ModelRef { return domain.NewModelRef("gateway", client+"-team") }

func helperRuntime(t *testing.T, client string, enabled bool) (invocation.Context, *bytes.Buffer) {
	t.Helper()
	configStore := store.NewStore(filepath.Join(t.TempDir(), "configuration.toml"), clients.Admission())
	cfg := domain.NewConfig(clients.Admission())
	account := domain.Provider{Label: "Gateway"}
	spec, _ := clients.Admission().Spec(client)
	if spec.EndpointProtocols[0] == domain.ProtocolAnthropic {
		account.Endpoints.Anthropic = "https://gateway.test"
	} else {
		account.Endpoints.Responses = "https://gateway.test/v1"
	}
	cfg.Providers["gateway"] = account
	cfg.Models[clientModel(client)] = domain.Model{
		Label: client, Provider: "gateway", ID: client + "-team",
		Protocols: map[domain.EndpointProtocol][]domain.Capability{spec.EndpointProtocols[0]: {}},
	}
	cfg.Clients[client] = domain.ClientBinding{Model: clientModel(client), Enabled: enabled, Protocol: spec.EndpointProtocols[0], Program: "/opt/" + client}
	if err := configStore.Save(cfg); err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	return invocation.Context{Clients: clients.Registry(), Config: configStore, Secrets: secret.NewMemoryStore(), Out: out}, out
}

func helperArgs(t *testing.T, runtime invocation.Context, client string) []string {
	t.Helper()
	cfg, err := runtime.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	projection, err := cfg.ResolveRuntime(client, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	return []string{client, projection.CredentialProjectionFingerprint(client)}
}

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }

type refusingSecretStore struct {
	getCalls    int
	existsCalls int
	readError   error
}

func (store *refusingSecretStore) Get(string) (string, error) {
	store.getCalls++
	if store.readError != nil {
		return "", store.readError
	}
	return "", errors.New("credential access is forbidden")
}

func (*refusingSecretStore) Set(string, string) error { return nil }
func (*refusingSecretStore) Delete(string) error      { return nil }

func (store *refusingSecretStore) Exists(string) (bool, error) {
	store.existsCalls++
	return false, errors.New("credential observation is forbidden")
}

func TestCredentialHelperReportsSafeNativeStatusWithoutRetry(t *testing.T) {
	runtime, output := helperRuntime(t, codex.ID, true)
	store := &refusingSecretStore{readError: &native.KeychainError{Status: -25308}}
	runtime.Secrets = store
	command := NewCommand(runtime)
	err := command.RunE(command, helperArgs(t, runtime, codex.ID))
	var diagnostic bytes.Buffer
	terminal.RenderCredentialError(terminal.NewRenderer(&diagnostic, false), err)
	if output.Len() != 0 || !strings.Contains(diagnostic.String(), "Keychain OSStatus -25308") ||
		!strings.Contains(diagnostic.String(), "repeated helper calls cannot grant access") || store.getCalls != 1 || store.existsCalls != 0 {
		t.Fatalf("native credential result = %q, calls=%d/%d", diagnostic.String(), store.getCalls, store.existsCalls)
	}
	failure, ok := errors.AsType[*native.KeychainError](err)
	if !ok || failure.Status != -25308 {
		t.Fatal("CLI wrapper lost typed native status")
	}
}

// A Token whose Keychain item macOS refuses the reader while its keychain is
// unlocked keeps the helper's title: its evidence names the status and the
// unlocked keychain, and its action is the item's one fix. A locked keychain,
// which answers with the same status, keeps the native-status guidance.
func TestCredentialHelperNamesTheFixOfAKeychainItemThatMacOSRefuses(t *testing.T) {
	for _, test := range []struct {
		name             string
		cause            error
		evidence, action string
	}{
		{name: "another program's item", cause: &secret.KeychainItemRefusedError{Kind: secret.APIToken, Provider: "gateway", Status: -25293},
			evidence: "macOS refused AIGW the item while its keychain was unlocked (Keychain OSStatus -25293).",
			action:   "Have the Token at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a gateway`, then run `aigw provider rotate gateway`."},
		{name: "a locked keychain", cause: &native.KeychainError{Status: -25293},
			evidence: "Keychain OSStatus -25293; the native read did not permit user interaction.",
			action:   "Inspect the selected native store, item authorization and credential-reader identity; repeated helper calls cannot grant access."},
	} {
		t.Run(test.name, func(t *testing.T) {
			runtime, output := helperRuntime(t, codex.ID, true)
			store := &refusingSecretStore{readError: fmt.Errorf("read AIGW_TOKEN/gateway from system keyring: %w", test.cause)}
			runtime.Secrets = store
			command := NewCommand(runtime)
			err := command.RunE(command, helperArgs(t, runtime, codex.ID))
			want := terminal.Problem{Title: "codex Token could not be read", Evidence: test.evidence, Impact: "No Token was returned.", Fix: test.action}
			if got := terminal.ProblemFor(err); got != want {
				t.Fatalf("problem = %+v\nwant      %+v", got, want)
			}
			failure, typed := errors.AsType[*native.KeychainError](err)
			if output.Len() != 0 || store.getCalls != 1 || !typed || failure.Status != -25293 {
				t.Fatalf("output %q, reads %d, native status %v", output, store.getCalls, failure)
			}
		})
	}
}

// A person who runs the credential command in a terminal gets a refusal that
// names the inspection command, and no Token. The command reads neither the
// configuration, which here does not exist, nor the credential store, which
// would fail the test on a read, so a terminal never shows the value.
func TestCredentialHelperRefusesAnInteractiveTerminal(t *testing.T) {
	for _, client := range clients.Admission().IDs() {
		t.Run(client, func(t *testing.T) {
			runtime, buffer := helperRuntime(t, client, true)
			args := helperArgs(t, runtime, client)
			runtime.OutputTerminal = true
			// A directory fails to load, so a read before the refusal changes the problem.
			runtime.Config = store.NewStore(t.TempDir(), clients.Admission())
			runtime.Secrets = unreadableSecrets{secret.NewMemoryStore()}
			command := NewCommand(runtime)
			err := command.RunE(command, args)
			problem := terminal.ProblemFor(err)
			if err == nil || buffer.Len() != 0 || problem.Title != "The credential command writes no Token to a terminal" ||
				!strings.Contains(problem.Fix, "aigw check "+client+" --depth local") {
				t.Fatalf("terminal output = %q, problem = %+v, error = %v", buffer.String(), problem, err)
			}
		})
	}
}

// unreadableSecrets fails the test on a Token read.
type unreadableSecrets struct{ secret.Store }

func (unreadableSecrets) Get(string) (string, error) {
	panic("the credential command read a Token on a terminal")
}

func (store *refusingSecretStore) Observe(account string) secret.TokenObservation {
	present, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (store *refusingSecretStore) List() ([]string, error) { return nil, nil }

func (store *refusingSecretStore) Unused([]string) ([]string, error) { return nil, nil }

func (store *refusingSecretStore) ReadOnly() bool { return false }

func (store *refusingSecretStore) EnvironmentVariables(string) []string { return nil }

func (store *refusingSecretStore) View(secret.Kind) (secret.Store, error) { return store, nil }
