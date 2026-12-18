// Package synchronization owns configuration and client projection changes
// with guarded compensation for writes that remain owned.
package synchronization

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"

	"aigw-cli/internal/store"
)

// ClientIDs returns admitted clients in stable execution order.
func (s Synchronizer) ClientIDs() []string {
	return s.registry().IDs()
}

// Inspect observes one admitted client through its operational adapter.
func (s Synchronizer) Inspect(ctx context.Context, cfg domain.Config, clientID string, runtime domain.Runtime) adapter.Status {
	dependencies, err := s.clientDependencies([]string{clientID}, cfg)
	if err != nil {
		return adapter.Status{Issue: "AIGW credential reader identity is unavailable", RepairAction: "Run the installed aigw again; this program cannot read its own program file."}
	}
	return s.registry().Inspect(ctx, dependencies, cfg, clientID, runtime)
}

// Verify runs one explicit live request through the admitted client adapter.
func (s Synchronizer) Verify(ctx context.Context, cfg domain.Config, clientID string, runtime domain.Runtime, explicitRoute string) (adapter.Verification, error) {
	selected := cfg.Clone()
	selected.SetSelectedModel(clientID, runtime.Model, runtime.Protocol)
	dependencies, err := s.clientDependencies([]string{clientID}, cfg, selected)
	if err != nil {
		return adapter.Verification{}, err
	}
	return s.registry().Verify(ctx, dependencies, cfg, clientID, runtime, explicitRoute)
}

func (s Synchronizer) prepareCredentialEntrypoint(cfg domain.Config, clientIDs ...string) (*secret.Entrypoint, func() error, error) {
	accounts, err := s.credentialEntrypointProviders(cfg, clientIDs...)
	if err != nil || len(accounts) == 0 {
		return nil, nil, err
	}
	path, err := s.CredentialEntrypointPath()
	if err != nil {
		return nil, nil, err
	}
	program, err := s.program()
	if err != nil {
		return nil, nil, err
	}
	entrypoint, undo, err := program.EnsureEntrypoint(path)
	if err != nil {
		return nil, nil, err
	}
	if s.Secrets != nil {
		if err := secret.VerifyNativeReaderAccess(s.Secrets, path, accounts); err != nil {
			return nil, nil, errors.Join(err, undoCreatedEntrypoint(undo))
		}
	}
	return &entrypoint, undo, nil
}

// program returns the running AIGW program that this invocation already read,
// or reads AIGWExecutable when the invocation supplied no program.
func (s Synchronizer) program() (secret.Program, error) {
	if s.ResolveProgram != nil {
		return s.ResolveProgram()
	}
	return secret.ReadProgram(s.Files, s.AIGWExecutable)
}

// ConfigStore is the exact persistence capability needed by a synchronization
// transaction.
type ConfigStore interface {
	CaptureSnapshot() (store.Snapshot, error)
	ConfigSnapshot() (platform.FileSnapshot, error)
	Commit(before store.Snapshot, cfg domain.Config) (store.Snapshot, error)
	RestoreSnapshot(before, after store.Snapshot) error
}

// Synchronizer carries the explicit dependencies required for one convergence
// transaction. Client behavior is selected only through Registry.
type Synchronizer struct {
	Config                    ConfigStore
	Secrets                   secret.Store
	Runner                    process.VerificationRunner
	Discovery                 discovery.Discoverer
	Registry                  adapter.Registry
	Host                      discovery.Host
	AIGWExecutable            string
	ResolveCredentialPath     func() (string, error)
	ResolveProgram            func() (secret.Program, error)
	Files                     secret.Files
	AuthorizedSelectionClient string
	// Follows receives what a transition, or its preview, keeps of the
	// clients' own choices, for the invocation's report.
	Follows *Follows
	// Stops receives the clients that a transition, or its preview, stopped,
	// for the invocation's report.
	Stops *Stops
	// Adoptions receives the programs that convergence adopted and a
	// transition, or its preview, writes, for the invocation's report.
	Adoptions *Adoptions
	// Readers receives the retired versioned readers that a transition
	// removed, or its preview would remove, once no client is enabled, for
	// the invocation's report.
	Readers *CredentialReaders
}

// CredentialReaders records what removing retired versioned readers found or
// did for the invocation's report: a transition's result or its preview's,
// with the failure of a removal that did not finish. The zero value is ready.
type CredentialReaders struct {
	result  secret.EntrypointPrune
	preview bool
	err     error
	ran     bool
}

func (readers *CredentialReaders) record(result secret.EntrypointPrune, preview bool, err error) {
	if readers == nil {
		return
	}
	readers.result, readers.preview, readers.err, readers.ran = result, preview, err, true
}

// Result returns the retired reader prune of the invocation's last
// transition, or of its preview, with whether it was a preview and its
// failure; ok is false when no transition scanned or pruned readers.
func (readers *CredentialReaders) Result() (result secret.EntrypointPrune, preview bool, err error, ok bool) {
	if readers == nil || !readers.ran {
		return secret.EntrypointPrune{}, false, nil, false
	}
	return readers.result, readers.preview, readers.err, true
}

// RetiredReadersError reports that a committed transition left no client
// enabled and the removal of the retired readers did not finish: the
// configuration and client files remain as committed.
type RetiredReadersError struct {
	Err error
}

// Error reports the committed change and the readers that could not be removed.
func (e *RetiredReadersError) Error() string {
	return "the client configuration change was committed, but retired credential readers could not all be removed: " + e.Err.Error()
}

// Unwrap returns the removal failure behind the error.
func (e *RetiredReadersError) Unwrap() error { return e.Err }

// NextAction is the step that removes the kept entries.
func (e *RetiredReadersError) NextAction() string {
	return "Inspect the credential reader folder and remove the kept entries by hand, or run the same command again."
}

// pruneRetiredReaders scans or removes the owned versioned readers beside the
// invocation's reader identity, records the result for the command, and
// returns the failure, if any.
func (s Synchronizer) pruneRetiredReaders(preview bool) error {
	if s.ResolveCredentialPath == nil {
		return nil
	}
	path, err := s.CredentialEntrypointPath()
	var result secret.EntrypointPrune
	if err == nil {
		if preview {
			result, err = secret.ScanEntrypoints(path)
		} else {
			result, err = secret.PruneEntrypoints(path)
		}
	}
	s.Readers.record(result, preview, err)
	return err
}

// settleRetiredReaders removes the retired readers once a committed
// transition leaves no client enabled, reporting a failure beside the
// committed change rather than rolling it back.
func (s Synchronizer) settleRetiredReaders(after domain.Config) error {
	if len(after.EnabledClientIDs()) > 0 {
		return nil
	}
	if err := s.pruneRetiredReaders(false); err != nil {
		return &RetiredReadersError{Err: err}
	}
	return nil
}

// previewRetiredReaders reports the retired readers that a transition to
// after would remove when it leaves no client enabled.
func (s Synchronizer) previewRetiredReaders(after domain.Config) error {
	if len(after.EnabledClientIDs()) > 0 {
		return nil
	}
	return s.pruneRetiredReaders(true)
}

// DesiredClientConfiguration discovers the requested clients and derives the
// configuration that can be activated now. An empty list means every admitted
// client; unrequested adapters remain unchanged. The programs that it adopts
// for clients that declare none are recorded for the invocation's report.
func (s Synchronizer) DesiredClientConfiguration(before domain.Config, clientIDs ...string) (domain.Config, discovery.Result, error) {
	discovered, err := s.discoveredResult(clientIDs...)
	if err != nil {
		return domain.Config{}, discovery.Result{}, err
	}
	dependencies, err := s.clientDependencies(nil)
	if err != nil {
		return domain.Config{}, discovered, err
	}
	after, err := s.registry().Converge(dependencies, before, discovered, clientIDs...)
	if err == nil {
		s.Adoptions.observe(before, after)
	}
	return after, discovered, err
}

// DesiredSyncConfiguration activates unselected recommendations when a
// read-only credential source gains an Account Token after catalog import.
// Writable native stores are not searched for unselected credentials.
func (s Synchronizer) DesiredSyncConfiguration(before domain.Config) (domain.Config, discovery.Result, error) {
	if !secret.IsReadOnly(s.Secrets) {
		return s.DesiredClientConfiguration(before)
	}
	connected := make([]string, 0, len(before.Providers))
	for _, accountID := range slices.Sorted(maps.Keys(before.Providers)) {
		available, err := s.Secrets.Exists(accountID)
		if err != nil {
			return domain.Config{}, discovery.Result{}, fmt.Errorf("inspect provider %q Token availability: %w", accountID, err)
		}
		if available {
			connected = append(connected, accountID)
		}
	}
	selected, err := before.SelectModelsForConnectedProviders(connected)
	if err != nil {
		return domain.Config{}, discovery.Result{}, err
	}
	return s.DesiredClientConfiguration(selected)
}

// Withdraw removes selected adapters from desired configuration. With no
// explicit IDs it withdraws every admitted adapter for portable uninstall.
func (s Synchronizer) Withdraw(cfg *domain.Config, clientIDs ...string) error {
	if len(clientIDs) == 0 {
		clientIDs = s.registry().IDs()
	}
	for _, clientID := range clientIDs {
		if err := s.registry().Withdraw(cfg, clientID); err != nil {
			return err
		}
	}
	return nil
}

// unconfiguredWithdrawal derives the configurations of an uninstall that
// finds no aigw.toml: every client whose adapter can name its default or
// discovered files is enabled at them in before, and after withdraws them
// all. clients names those clients.
func (s Synchronizer) unconfiguredWithdrawal() (before, after domain.Config, clients []string, err error) {
	dependencies, err := s.clientDependencies(nil)
	if err != nil {
		return domain.Config{}, domain.Config{}, nil, err
	}
	before = domain.NewConfig(s.registry().Admission())
	for _, clientID := range s.registry().IDs() {
		targets, err := s.registry().DefaultTargets(dependencies, clientID)
		if err != nil {
			return domain.Config{}, domain.Config{}, nil, err
		}
		if len(targets) == 0 {
			continue
		}
		before.SetClientActivation(clientID, true, "", targets)
		clients = append(clients, clientID)
	}
	after = before.Clone()
	if err := s.Withdraw(&after, clients...); err != nil {
		return domain.Config{}, domain.Config{}, nil, err
	}
	return before, after, clients, nil
}

// PreviewUnconfiguredWithdrawal reports what UnconfiguredWithdrawal would
// change when no aigw.toml exists: the files of each client that AIGW can
// locate without the configuration. It writes nothing.
func (s Synchronizer) PreviewUnconfiguredWithdrawal() (Projection, error) {
	before, after, clients, err := s.unconfiguredWithdrawal()
	if err != nil {
		return Projection{}, &PreflightError{Err: err}
	}
	if len(clients) == 0 {
		if err := s.previewRetiredReaders(after); err != nil {
			return Projection{}, err
		}
		return Projection{}, nil
	}
	dependencies, err := s.clientDependencies(nil)
	if err != nil {
		return Projection{}, &PreflightError{Err: err}
	}
	plans, err := s.registry().Plan(dependencies, before, after, clients...)
	if err != nil {
		return Projection{}, &PreflightError{Err: err}
	}
	if err := s.previewRetiredReaders(after); err != nil {
		return Projection{}, err
	}
	return Projection{Targets: plans}, nil
}

// UnconfiguredWithdrawal withdraws AIGW from every client whose default or
// discovered files AIGW's records describe, when no aigw.toml exists, and
// returns the clients whose files changed.
func (s Synchronizer) UnconfiguredWithdrawal(ctx context.Context) ([]string, error) {
	before, after, clients, err := s.unconfiguredWithdrawal()
	if err != nil {
		return nil, &PreflightError{Err: err}
	}
	if len(clients) == 0 {
		return []string{}, s.settleRetiredReaders(after)
	}
	dependencies, err := s.clientDependencies(nil)
	if err != nil {
		return nil, &PreflightError{Err: err}
	}
	plans, err := s.registry().Plan(dependencies, before, after, clients...)
	if err != nil {
		return nil, &PreflightError{Err: err}
	}
	changed := make([]string, 0, len(clients))
	for _, clientID := range clients {
		if slices.ContainsFunc(plans, func(plan adapter.ProjectionPlan) bool {
			return plan.Client == clientID && plan.ChangesState
		}) {
			changed = append(changed, clientID)
		}
	}
	if len(changed) == 0 {
		return changed, s.settleRetiredReaders(after)
	}
	if _, _, err := s.registry().Apply(ctx, dependencies, before, after, clients...); err != nil {
		return nil, err
	}
	return changed, s.settleRetiredReaders(after)
}

// registry is the composition root's adapter registry. A synchronizer
// without one is a wiring defect, so it refuses instead of guessing clients.
func (s Synchronizer) registry() adapter.Registry {
	if s.Registry.Empty() {
		panic("synchronization requires the composition root's client registry")
	}
	return s.Registry
}

// CredentialEntrypointPath resolves the invocation-owned reader identity only
// when needed. A failed resolver never authorizes fallback to an
// installer-owned public executable.
func (s Synchronizer) CredentialEntrypointPath() (string, error) {
	if s.ResolveCredentialPath == nil {
		return "", nil
	}
	path, err := s.ResolveCredentialPath()
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", errors.New("AIGW credential reader identity is unavailable")
	}
	return path, nil
}

func (s Synchronizer) clientDependencies(clientIDs []string, configurations ...domain.Config) (adapter.Dependencies, error) {
	executable := s.AIGWExecutable
	for _, cfg := range configurations {
		accounts, err := s.credentialEntrypointProviders(cfg, clientIDs...)
		if err != nil {
			return adapter.Dependencies{}, err
		}
		if len(accounts) == 0 {
			continue
		}
		path, err := s.CredentialEntrypointPath()
		if err != nil {
			return adapter.Dependencies{}, err
		}
		executable = path
		break
	}
	return adapter.Dependencies{
		Secrets:                   s.Secrets,
		Runner:                    s.Runner,
		Discovery:                 s.Discovery,
		Host:                      s.Host,
		AIGWExecutable:            executable,
		AuthorizedSelectionClient: s.AuthorizedSelectionClient,
	}, nil
}

// credentialReadyClients excludes default-Token consumers only when their
// selected Account has no Token that AIGW can use: none, an empty one, a
// Keychain item that macOS refuses AIGW, or one that the store cannot
// observe, as a locked keychain leaves it. Each leaves the client waiting for
// its Token, as status and the local check report it, and none stops the
// other clients: the client's files are not written to name a reader that
// would return no Token. A preview presumes the Token that its command would
// store, which its store answers for itself. Disabled and external-credential
// clients remain eligible for withdrawal or independent convergence.
func (s Synchronizer) credentialReadyClients(cfg domain.Config, clientIDs ...string) ([]string, error) {
	if len(clientIDs) == 0 {
		clientIDs = s.ClientIDs()
	}
	projectable := make([]string, 0, len(clientIDs))
	for _, clientID := range clientIDs {
		accounts, err := s.credentialEntrypointProviders(cfg, clientID)
		if err != nil {
			return nil, err
		}
		if s.Secrets == nil {
			projectable = append(projectable, clientID)
			continue
		}
		if !slices.ContainsFunc(accounts, func(account string) bool { return !secret.ObserveToken(s.Secrets, account).Usable() }) {
			projectable = append(projectable, clientID)
		}
	}
	return projectable, nil
}

func (s Synchronizer) credentialEntrypointProviders(cfg domain.Config, clientIDs ...string) ([]string, error) {
	if s.ResolveCredentialPath == nil {
		return nil, nil
	}
	if len(clientIDs) == 0 {
		clientIDs = s.ClientIDs()
	}
	var accounts []string
	for _, clientID := range clientIDs {
		if !cfg.Clients[clientID].Enabled {
			continue
		}
		runtime, err := cfg.ResolveRuntime(clientID, domain.ModelRef{})
		if err != nil {
			return nil, err
		}
		if runtime.UsesAIGWCredentialStore() && !slices.Contains(accounts, runtime.ProviderID) {
			accounts = append(accounts, runtime.ProviderID)
		}
	}
	return accounts, nil
}

// CredentialEntrypointAction names the one filesystem effect required by the
// complete desired Client Binding set. An empty action means no change.
type CredentialEntrypointAction string

const (
	// CredentialEntrypointUnchanged means the desired helper is already aligned.
	CredentialEntrypointUnchanged CredentialEntrypointAction = ""
	// CredentialEntrypointInstall creates the helper for a default Token consumer.
	CredentialEntrypointInstall CredentialEntrypointAction = "install"
)

// CredentialEntrypointPlan prepares the current version only for clients that
// can project now. A deferred client does not prove that cached or rollback
// callers have stopped using an earlier command.
func (s Synchronizer) CredentialEntrypointPlan(cfg domain.Config, clientIDs ...string) (CredentialEntrypointAction, error) {
	if s.ResolveCredentialPath == nil {
		return CredentialEntrypointUnchanged, nil
	}
	if len(clientIDs) == 0 {
		ready, err := s.credentialReadyClients(cfg)
		if err != nil {
			return CredentialEntrypointUnchanged, err
		}
		if len(ready) == 0 {
			return CredentialEntrypointUnchanged, nil
		}
		clientIDs = ready
	}
	accounts, err := s.credentialEntrypointProviders(cfg, clientIDs...)
	if err != nil {
		return CredentialEntrypointUnchanged, err
	}
	if len(accounts) == 0 {
		return CredentialEntrypointUnchanged, nil
	}
	path, err := s.CredentialEntrypointPath()
	if err != nil {
		return CredentialEntrypointUnchanged, err
	}
	missing, err := secret.EntrypointNeededFrom(s.Files, path)
	if err != nil {
		return CredentialEntrypointUnchanged, err
	}
	if missing {
		return CredentialEntrypointInstall, nil
	}
	return CredentialEntrypointUnchanged, nil
}

// discoveredResult observes the named clients, or every client when none is
// named.
func (s Synchronizer) discoveredResult(clientIDs ...string) (discovery.Result, error) {
	if s.Discovery == nil {
		return discovery.Result{}, fmt.Errorf("client discovery is unavailable")
	}
	return s.Discovery.Discover(clientIDs...), nil
}
