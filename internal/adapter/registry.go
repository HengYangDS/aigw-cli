// Package adapter owns the operational contract and admission-ordered registry
// for the adapter of every admitted local client. Client-specific formats
// remain in their own packages; shared workflows depend only on this contract.
package adapter

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"aigw-cli/internal/adapter/discovery"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"
)

// DiscoverySource is the bounded, client-neutral host observation surface used
// by adapters: executable and file lookups, and the observed platform from
// which each adapter derives its own native paths. It contains no mutation
// capability.
type DiscoverySource interface {
	Executable(name string) string
	Executables(name string) []string
	Runnable(path string) bool
	FilePresent(path string) bool
	Platform() discovery.Host
}

// Dependencies are the shared capabilities supplied to one adapter operation.
// Host is the observed platform from which adapters derive their native paths.
type Dependencies struct {
	Secrets                   secret.Store
	Runner                    process.VerificationRunner
	Discovery                 discovery.Discoverer
	Host                      discovery.Host
	AIGWExecutable            string
	AuthorizedSelectionClient string
	// RecordOnly names the clients of which Plan and Apply write AIGW's
	// record alone, through their SelectionRecorder.
	RecordOnly []string
	// WithdrawOnly names the clients of which Plan and Apply restore the files
	// that the transition drops and write no file that it keeps: a file that a
	// client no longer has cannot keep AIGW's settings, and its withdrawal
	// needs no Token, unlike the files that wait for one.
	WithdrawOnly []string
}

// ProjectionPlan is a side-effect-free description of one owned projection
// effect. Surface is the identity of the host surface that owns the target.
// Effects lists every file that applying the plan may write or remove: the
// target itself when it is a file, its ownership state and any companion
// files. ChangesState identifies whether applying the plan changes one of them.
type ProjectionPlan struct {
	Client       string   `json:"client"`
	Target       string   `json:"target"`
	Action       string   `json:"action"`
	Surface      string   `json:"-"`
	Effects      []string `json:"-"`
	ChangesState bool     `json:"-"`
}

// ProjectionReceipt can compensate an applied client projection while its
// owned postimage remains unchanged.
type ProjectionReceipt interface {
	Rollback() error
}

// ErrProjectionRollbackFailed means an adapter may still consume its projected
// credential entrypoint after a failed multi-client operation.
var ErrProjectionRollbackFailed = errors.New("client file rollback failed")

// Status is one adapter's read-only local readiness observation.
type Status struct {
	Ready               bool
	NativeModelOverride bool
	// NativeModel is the model that the client's own settings name in place
	// of AIGW's selection, when NativeModelOverride holds and they name one.
	NativeModel  string
	Issue        string
	RepairAction string
	Checks       []Check
	// Auxiliary is what the client's files say about the settings of its
	// auxiliary model that AIGW leaves alone.
	Auxiliary AuxiliaryStatus
}

// AuxiliaryStatus names the settings of a client's auxiliary model as its
// files hold them: each slot that AIGW writes, each slot that the user set,
// which AIGW leaves, and each slot that AIGW withholds, with the numbers that
// decided it. Pending names each slot that the next `aigw sync` changes: one
// of AIGW's that holds an earlier value, such as after a model chosen in the
// client, or one whose value the user removed. It trails the selection
// without making the client unready.
type AuxiliaryStatus struct {
	Written   []string
	UserSlots []string
	Withheld  []WithheldSlot
	Pending   []string
}

// WithheldSlot is an auxiliary slot that AIGW does not write because the
// auxiliary model's window is below the threshold that the slot needs, both
// in tokens.
type WithheldSlot struct {
	Slot      string
	Window    int
	Threshold int
}

// NativeModelNote says, after product's name, that the client keeps a model
// preference of its own, with the model that its settings name.
func (status Status) NativeModelNote(verb string) string {
	note := verb + " model preference"
	if status.NativeModel != "" {
		note += ", " + status.NativeModel
	}
	return note
}

// Check is one adapter-owned, read-only diagnostic observation. Target names
// the native file the observation inspected, when it concerns one. Detail is
// the problem of an observation that is not ready, and what a ready one states
// of its own; a ready observation without one says that its file matches the
// selection.
type Check struct {
	ID           string
	Ready        bool
	Detail       string
	RepairAction string
	Target       string
}

// Verification is the non-sensitive result of one explicit live client probe.
//
// Notices are the client's own warnings and errors that name no configuration
// key AIGW writes for it. They leave the probe's verdict alone and are reported
// with the check, their text only to a reader who asks for it.
type Verification struct {
	Scope   string
	Version string
	SHA256  string
	Notices []*clientverification.Notice
}

// Adapter is the complete operational boundary for one admitted client.
type Adapter interface {
	Spec() domain.ClientSpec
	Discover(source DiscoverySource) discovery.Result
	Converge(deps Dependencies, cfg *domain.Config, discovered discovery.Result) error
	// Plan completely describes Apply's owned projection effects at observation
	// time. Nil or empty plans mean no projection effects; ChangesState covers
	// every effect that would alter the current native state.
	Plan(deps Dependencies, before, after domain.Config) ([]ProjectionPlan, error)
	// Apply writes the projection that Plan described. It may return a receipt
	// beside an error, for the writes that already landed; the caller then
	// compensates them together with the earlier clients' receipts, so a
	// failure in a later step of the same client leaves nothing behind.
	Apply(ctx context.Context, deps Dependencies, before, after domain.Config) (ProjectionReceipt, error)
	ProjectionChanged(before, after domain.Config) bool
	Inspect(ctx context.Context, deps Dependencies, cfg domain.Config, runtime domain.Runtime) Status
	Verify(ctx context.Context, deps Dependencies, cfg domain.Config, runtime domain.Runtime, prompt string) (Verification, error)
	// AdoptSelection records the client's own selection inside AIGW's projected
	// catalog as its Client Binding and returns the adopted model, or the zero
	// reference when the client shows its bound selection or adopts nothing.
	AdoptSelection(deps Dependencies, cfg *domain.Config) (domain.ModelRef, error)
	Withdraw(cfg *domain.Config)
}

// TargetValidator is implemented by an adapter whose configuration targets the
// operator names explicitly: it refuses a path that is not one of its targets.
type TargetValidator interface {
	ValidateTarget(discovered discovery.Result, path string) error
}

// DefaultTargeter is implemented by an adapter that can name the client files
// it withdraws from when no configuration names them: the files its client
// keeps at its default or discovered location. An empty list means the adapter
// cannot name them on this host.
type DefaultTargeter interface {
	DefaultTargets(deps Dependencies) ([]string, error)
}

// HostValidator is implemented by an adapter whose native paths every AIGW
// process derives: it refuses a host on which they cannot be derived, and AIGW
// then does not start.
type HostValidator interface {
	ValidateHost(host discovery.Host) error
}

// ToolSearcher is implemented by an adapter whose client enables a host tool
// search only while every model that its configuration lists declares the
// capability: it reports whether cfg enables it, and the listed models that
// do not declare it.
type ToolSearcher interface {
	ToolSearch(cfg domain.Config) (enabled bool, lacking []domain.ModelRef)
}

// ToolSearchLoss is a client whose host tool search a change turns off, and
// the models that the client lists afterwards without the capability, in its
// list's order.
type ToolSearchLoss struct {
	Client string
	Models []domain.ModelRef
}

// Registry is the sole ordered operational registry for admitted clients.
type Registry struct {
	byID      map[string]Adapter
	ids       []string
	admission domain.Admission
}

// NewRegistry registers the operational adapters in the given order. Each
// adapter's Spec is its client's admission record, and that order is the
// admission order of every configuration that the registry serves.
func NewRegistry(adapters ...Adapter) (Registry, error) {
	byID := make(map[string]Adapter, len(adapters))
	ids := make([]string, 0, len(adapters))
	specs := make([]domain.ClientSpec, 0, len(adapters))
	for _, adapter := range adapters {
		if adapter == nil {
			return Registry{}, fmt.Errorf("client adapter is nil")
		}
		spec := adapter.Spec()
		if err := spec.Validate(); err != nil {
			return Registry{}, fmt.Errorf("client adapter: %w", err)
		}
		if _, exists := byID[spec.ID]; exists {
			return Registry{}, fmt.Errorf("client adapter %q is registered more than once", spec.ID)
		}
		byID[spec.ID] = adapter
		ids = append(ids, spec.ID)
		specs = append(specs, spec)
	}
	return Registry{byID: byID, ids: ids, admission: domain.NewAdmission(specs...)}, nil
}

// Admission returns the admitted clients' specifications in admission order,
// the client set that every configuration of this program admits.
func (registry Registry) Admission() domain.Admission { return registry.admission }

// Discover observes the named clients through their adapters, or every
// admitted client when none is named. An unknown client is observed as absent.
// No adapter finds a program inside an installed version of its client's
// extension (see outsideExtension).
func (registry Registry) Discover(source DiscoverySource, clients ...string) discovery.Result {
	result := discovery.Result{Executables: make(map[string]string)}
	for _, id := range registry.ids {
		if len(clients) > 0 && !slices.Contains(clients, id) {
			continue
		}
		adapter := registry.byID[id]
		observed := adapter.Discover(outsideExtension{DiscoverySource: source, spec: adapter.Spec()})
		maps.Copy(result.Executables, observed.Executables)
		result.Surfaces = append(result.Surfaces, observed.Surfaces...)
	}
	return result
}

// Converge derives adapter configuration for the requested clients. An empty
// list means every admitted adapter.
func (registry Registry) Converge(deps Dependencies, before domain.Config, discovered discovery.Result, clients ...string) (domain.Config, error) {
	after := before.Clone()
	adapters, err := registry.selectAdapters(clients)
	if err != nil {
		return domain.Config{}, err
	}
	for _, adapter := range adapters {
		if err := adapter.Converge(deps, &after, discovered); err != nil {
			return domain.Config{}, err
		}
	}
	return after, nil
}

// Plan prepares requested adapters before any projection is written. An empty
// client list selects every admitted adapter. A client that stops (see
// PlanStopping) refuses the plan with its StopError.
func (registry Registry) Plan(deps Dependencies, before, after domain.Config, clientIDs ...string) ([]ProjectionPlan, error) {
	plans, stops, err := registry.PlanStopping(deps, before, after, clientIDs...)
	if err == nil && len(stops) > 0 {
		return nil, stops[0]
	}
	return plans, err
}

// PlanStopping prepares the requested adapters as Plan does, and decides,
// once for the operation, which clients stop: an enabled client whose
// declared program cannot be used, or whose adapter cannot produce what its
// files are to hold. A stopped client gets no plan and is returned among
// stops, and the other clients are planned as they would be without it. An
// enabled client that declares no program and of which discovery finds none
// is not installed: it gets no plan, and its files wait for it, as activation
// reports. A client that the dependencies mark withdraw-only needs no program
// and never stops.
func (registry Registry) PlanStopping(deps Dependencies, before, after domain.Config, clientIDs ...string) ([]ProjectionPlan, []*StopError, error) {
	plans, stops, _, err := registry.planning(deps, before, after, clientIDs)
	return plans, stops, err
}

// PlanWaiting is PlanStopping that also returns the clients whose files wait
// for their program, in admission order: an enabled client that declares no
// program and of which discovery finds none gets no plan and is returned
// among waiting.
func (registry Registry) PlanWaiting(deps Dependencies, before, after domain.Config, clientIDs ...string) ([]ProjectionPlan, []*StopError, []string, error) {
	return registry.planning(deps, before, after, clientIDs)
}

// planning is PlanStopping that also returns the clients whose files wait
// for their program, which Apply then leaves alone.
func (registry Registry) planning(deps Dependencies, before, after domain.Config, clientIDs []string) ([]ProjectionPlan, []*StopError, []string, error) {
	adapters, err := registry.selectAdapters(clientIDs)
	if err != nil {
		return nil, nil, nil, err
	}
	plans := make([]ProjectionPlan, 0)
	var stops []*StopError
	var waiting []string
	for _, adapter := range adapters {
		id := adapter.Spec().ID
		withdrawing := slices.Contains(deps.WithdrawOnly, id)
		if after.Clients[id].Enabled && !withdrawing {
			program, stop := ResolveProgram(deps, after, id)
			if stop != nil {
				stops = append(stops, stop)
				continue
			}
			if program.Path == "" {
				waiting = append(waiting, id)
				continue
			}
		}
		adapterPlans, err := planClient(deps, adapter, before, after)
		if stop, stopped := errors.AsType[*StopError](err); stopped && !withdrawing {
			stops = append(stops, stop)
			continue
		}
		if err != nil {
			return nil, nil, nil, namedTarget(adapter.Spec(), deps.Host.Home, unfollowed(deps, before, adapter, err))
		}
		plans = append(plans, adapterPlans...)
	}
	return plans, stops, waiting, nil
}

// Apply rechecks current plans and skips converged, unchanged configurations
// and the clients whose files wait for their program. On success it reports
// native state changes and returns one compensation receipt. On failure it
// compensates every receipt that arrived, including the steps that the failing
// client completed before it failed.
func (registry Registry) Apply(ctx context.Context, deps Dependencies, before, after domain.Config, clientIDs ...string) (resultReceipt ProjectionReceipt, projectionChanged bool, resultErr error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	adapters, err := registry.selectAdapters(clientIDs)
	if err != nil {
		return nil, false, err
	}
	plans, stops, waiting, err := registry.planning(deps, before, after, clientIDs)
	if err == nil && len(stops) > 0 {
		err = stops[0]
	}
	if err != nil {
		return nil, false, err
	}
	changed := slices.ContainsFunc(plans, func(plan ProjectionPlan) bool { return plan.ChangesState })
	if len(plans) > 0 && reflect.DeepEqual(before, after) && !changed {
		return ProjectionReceipts{}, false, ctx.Err()
	}
	receipts := make(ProjectionReceipts, 0, len(adapters))
	var failing ClientLabel
	defer func() {
		if resultErr == nil {
			return
		}
		failure := resultErr
		restored := receipts.Restore()
		switch rollbackErr := restored.Err(); {
		case rollbackErr != nil:
			resultErr = fmt.Errorf("%w: client files failed: %w; rollback also failed: %w", ErrProjectionRollbackFailed, resultErr, rollbackErr)
		case errors.Is(resultErr, platform.ErrCompensationIncomplete):
			// The failing adapter could not undo its own writes, which may still
			// reference the projected credential reader.
			resultErr = fmt.Errorf("%w: %w", ErrProjectionRollbackFailed, resultErr)
		default:
			resultErr = fmt.Errorf("client files failed and prior adapters were rolled back: %w", resultErr)
		}
		resultErr = applyFailure(failing, deps.Host.Home, failure, resultErr, restored)
	}()
	for _, adapter := range adapters {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		if slices.Contains(waiting, adapter.Spec().ID) {
			continue
		}
		failing = ClientLabel(adapter.Spec().Label)
		receipt, err := applyClient(ctx, deps, adapter, before, after)
		if receipt != nil {
			receipts = append(receipts, receipt)
		}
		if err != nil {
			return nil, false, err
		}
	}
	return receipts, changed, nil
}

// ProjectionReceipts compensates projections applied one after another.
type ProjectionReceipts []ProjectionReceipt

// Rollback compensates every receipt in reverse order and joins their failures.
func (receipts ProjectionReceipts) Rollback() error {
	return receipts.Restore().Err()
}

// ChangedClients returns clients whose persistent projection changes, in
// admission order: those whose adapter reports a change, and each enabled
// client that declares another program, which decides whether its files are
// written at all, as when a client whose files waited adopts its program.
func (registry Registry) ChangedClients(before, after domain.Config) []string {
	var changed []string
	for _, id := range registry.ids {
		adapter := registry.byID[id]
		previous, current := before.Clients[id], after.Clients[id]
		redeclared := current.Enabled && (previous.Program != current.Program || previous.Extensions != current.Extensions)
		if redeclared || adapter.ProjectionChanged(before, after) {
			changed = append(changed, id)
		}
	}
	return changed
}

// Inspect observes one client without mutating it. Unknown clients are reported
// as an unavailable status so read-only callers need no parallel error path.
// An enabled client whose declared program cannot be used is reported as
// that, with its one fix, before its files are inspected.
func (registry Registry) Inspect(ctx context.Context, deps Dependencies, cfg domain.Config, clientID string, runtime domain.Runtime) Status {
	adapter, ok := registry.byID[clientID]
	if !ok {
		return Status{Issue: fmt.Sprintf("client %q has no admitted operational adapter", clientID), RepairAction: "aigw sync"}
	}
	if stop := stoppedProgram(cfg, clientID, deps.Host); stop != nil {
		return Status{Issue: stop.Error(), RepairAction: stop.NextAction()}
	}
	status := adapter.Inspect(ctx, deps, cfg, runtime)
	if status.Ready {
		return status
	}
	// A file whose own selection AIGW does not follow is reported as that,
	// with the step that restores the recorded selection.
	if refusal := unfollowedSelection(deps, cfg, adapter); refusal != nil {
		status.Issue, status.RepairAction = refusal.Error(), refusal.NextAction()
		for index := range status.Checks {
			if !status.Checks[index].Ready {
				status.Checks[index].Detail, status.Checks[index].RepairAction = refusal.Error(), refusal.NextAction()
			}
		}
	}
	return status
}

// unfollowedSelection is the refusal of the client's own selection in cfg,
// when its file's only difference from AIGW's record is a selection that AIGW
// does not follow. The configuration is not changed.
func unfollowedSelection(deps Dependencies, cfg domain.Config, client Adapter) *SelectionError {
	probe := cfg.Clone()
	_, err := client.AdoptSelection(deps, &probe)
	refusal, _ := errors.AsType[*SelectionError](err)
	return refusal
}

// unfollowed returns, in place of a conflict that it explains, the refusal of
// the client's own selection: such a file is refused with the step that
// restores the recorded selection, not as an outside edit to undo.
func unfollowed(deps Dependencies, cfg domain.Config, client Adapter, err error) error {
	if _, conflict := errors.AsType[*ConflictError](err); !conflict {
		return err
	}
	if refusal := unfollowedSelection(deps, cfg, client); refusal != nil {
		return refusal
	}
	return err
}

// Verify runs one explicit live verification through the admitted adapter.
func (registry Registry) Verify(ctx context.Context, deps Dependencies, cfg domain.Config, clientID string, runtime domain.Runtime, explicitRoute string) (Verification, error) {
	adapter, err := registry.adapter(clientID)
	if err != nil {
		return Verification{}, err
	}
	return adapter.Verify(ctx, deps, cfg, runtime, explicitRoute)
}

// Withdraw removes the selected adapter from desired configuration. The
// synchronization transaction then uses the same adapter to remove owned state.
func (registry Registry) Withdraw(cfg *domain.Config, clientID string) error {
	adapter, err := registry.adapter(clientID)
	if err != nil {
		return err
	}
	adapter.Withdraw(cfg)
	return nil
}

// Follow records the named client's own selection as its Client Binding. It
// returns the selection that the client had before and the followed one;
// followed is false when the client shows its bound selection.
func (registry Registry) Follow(deps Dependencies, cfg *domain.Config, clientID string) (earlier, now RecordedSelection, followed bool, err error) {
	client, err := registry.adapter(clientID)
	if err != nil {
		return RecordedSelection{}, RecordedSelection{}, false, err
	}
	before, err := cfg.ResolveRuntime(clientID, domain.ModelRef{})
	if err != nil {
		// A client without a selection has nothing to follow from.
		return RecordedSelection{}, RecordedSelection{}, false, nil
	}
	ref, err := client.AdoptSelection(deps, cfg)
	if err != nil {
		return RecordedSelection{}, RecordedSelection{}, false, namedTarget(client.Spec(), deps.Host.Home, err)
	}
	after, err := cfg.ResolveRuntime(clientID, domain.ModelRef{})
	if ref.IsZero() || err != nil {
		return RecordedSelection{}, RecordedSelection{}, false, err
	}
	return Recorded(client.Spec(), before), Recorded(client.Spec(), after), true, nil
}

// DefaultTargets returns the client files that the client's adapter can
// withdraw from without a configuration. A client whose adapter cannot name
// them has none.
func (registry Registry) DefaultTargets(deps Dependencies, clientID string) ([]string, error) {
	client, err := registry.adapter(clientID)
	if err != nil {
		return nil, err
	}
	targeter, ok := client.(DefaultTargeter)
	if !ok {
		return nil, nil
	}
	return targeter.DefaultTargets(deps)
}

// ValidatesTargets reports whether the client's adapter validates explicit
// configuration targets.
func (registry Registry) ValidatesTargets(clientID string) bool {
	_, validates := registry.byID[clientID].(TargetValidator)
	return validates
}

// ValidateTarget refuses a path that the client's adapter does not accept as
// a configuration target.
func (registry Registry) ValidateTarget(clientID string, discovered discovery.Result, path string) error {
	adapter, err := registry.adapter(clientID)
	if err != nil {
		return err
	}
	if validator, validates := adapter.(TargetValidator); validates {
		return validator.ValidateTarget(discovered, path)
	}
	return nil
}

// ValidateHost refuses a host on which an admitted client cannot derive its
// native paths, with the first refusal in admission order.
func (registry Registry) ValidateHost(host discovery.Host) error {
	for _, id := range registry.ids {
		if validator, validates := registry.byID[id].(HostValidator); validates {
			if err := validator.ValidateHost(host); err != nil {
				return err
			}
		}
	}
	return nil
}

// ToolSearchLost returns, in admission order, each client whose host tool
// search before enables and after does not, with the models that turn it off.
// A search that before already leaves off is not lost by the change.
func (registry Registry) ToolSearchLost(before, after domain.Config) []ToolSearchLoss {
	var lost []ToolSearchLoss
	for _, id := range registry.ids {
		searcher, searches := registry.byID[id].(ToolSearcher)
		if !searches {
			continue
		}
		if enabled, _ := searcher.ToolSearch(before); !enabled {
			continue
		}
		if enabled, lacking := searcher.ToolSearch(after); !enabled {
			lost = append(lost, ToolSearchLoss{Client: id, Models: lacking})
		}
	}
	return lost
}

// IDs returns admitted clients in the registry's stable order.
func (registry Registry) IDs() []string {
	return slices.Clone(registry.ids)
}

// Empty reports whether the registry has no admitted adapters.
func (registry Registry) Empty() bool { return len(registry.ids) == 0 }

func (registry Registry) selectAdapters(clientIDs []string) ([]Adapter, error) {
	if len(clientIDs) == 0 {
		clientIDs = registry.ids
	}
	selected := make([]Adapter, 0, len(clientIDs))
	for _, clientID := range clientIDs {
		adapter, err := registry.adapter(clientID)
		if err != nil {
			return nil, err
		}
		selected = append(selected, adapter)
	}
	return selected, nil
}

func (registry Registry) adapter(clientID string) (Adapter, error) {
	adapter, ok := registry.byID[clientID]
	if !ok {
		return nil, fmt.Errorf("client %q has no admitted operational adapter", clientID)
	}
	return adapter, nil
}

// RecordPending reports whether AIGW's record of the named client's files is
// behind the selection that the files show and can be brought to it without
// writing those files. A client that keeps no such record has none pending.
func (registry Registry) RecordPending(deps Dependencies, followed domain.Config, clientID string) bool {
	records, keeps := registry.byID[clientID].(SelectionRecorder)
	return keeps && records.RecordPending(deps, followed)
}
