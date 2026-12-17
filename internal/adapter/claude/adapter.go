package claude

import (
	"context"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/discovery"
	surfaceidentity "aigw-cli/internal/adapter/surface"
	"aigw-cli/internal/domain"
)

// ID identifies the admitted Claude Code client.
const ID = "claude"

// SettingsSurface identifies Claude Code's user settings file.
const SettingsSurface surfaceidentity.ID = "claude-settings"

// claudeAdapter is the Claude Code client adapter behind the client seam.
type claudeAdapter struct{}

// New returns the Claude Code adapter for the composition root to register.
func New() adapter.Adapter { return claudeAdapter{} }

func (claudeAdapter) Spec() domain.ClientSpec {
	return domain.ClientSpec{
		ID: ID, Label: "Claude", EndpointProtocols: []domain.EndpointProtocol{domain.ProtocolAnthropic},
		ProductName: "Claude Code", ModelDiscoveryOptional: true, AuxiliaryModel: true,
		Extension: domain.ClientExtension{ID: "anthropic.claude-code", Program: "resources/native-binary/claude"},
	}
}

func (claudeAdapter) Discover(source adapter.DiscoverySource) discovery.Result {
	return discovery.Result{Executables: map[string]string{ID: source.Executable(ID)}}
}

func (claudeAdapter) Converge(deps adapter.Dependencies, cfg *domain.Config, discovered discovery.Result) error {
	binding, program, ready, err := adapter.ConvergeBinding(deps, cfg, discovered, ID)
	if err != nil || !ready {
		return err
	}
	cfg.SetClientActivation(ID, true, program, binding.Targets)
	return nil
}

func (claudeAdapter) Plan(deps adapter.Dependencies, before, after domain.Config) ([]adapter.ProjectionPlan, error) {
	if !projectionRequired(before, after) {
		return nil, nil
	}
	disabled, runtime, err := projectionInput(after)
	if err != nil {
		return nil, err
	}
	previous, _ := before.ResolveRuntime(ID, domain.ModelRef{})
	settings, err := SettingsPath(deps.Host)
	if err != nil {
		return nil, err
	}
	plan, err := PlanSettings(settings, disabled, runtime, runtime.CredentialExecutable(deps.AIGWExecutable), previous.UpstreamModel)
	if err != nil {
		return nil, err
	}
	return []adapter.ProjectionPlan{{Client: ID, Target: plan.Target, Action: string(plan.Action), Surface: string(SettingsSurface), Effects: plan.Effects(), ChangesState: plan.ChangesState()}}, nil
}

func (claudeAdapter) Apply(_ context.Context, deps adapter.Dependencies, before, after domain.Config) (adapter.ProjectionReceipt, error) {
	if !projectionRequired(before, after) {
		return nil, nil
	}
	disabled, runtime, err := projectionInput(after)
	if err != nil {
		return nil, err
	}
	previous, _ := before.ResolveRuntime(ID, domain.ModelRef{})
	settings, err := SettingsPath(deps.Host)
	if err != nil {
		return nil, err
	}
	return ReconcileSettings(settings, disabled, runtime, runtime.CredentialExecutable(deps.AIGWExecutable), previous.UpstreamModel)
}

func (claudeAdapter) ProjectionChanged(before, after domain.Config) bool {
	beforeAdapter := before.Clients[ID]
	afterAdapter := after.Clients[ID]
	if beforeAdapter.Enabled != afterAdapter.Enabled || beforeAdapter.CredentialCommand != afterAdapter.CredentialCommand {
		return true
	}
	if !afterAdapter.Enabled {
		return false
	}
	beforeRuntime, beforeErr := before.ResolveRuntime(ID, domain.ModelRef{})
	afterRuntime, afterErr := after.ResolveRuntime(ID, domain.ModelRef{})
	if beforeErr != nil || afterErr != nil {
		return true
	}
	if !beforeRuntime.SameUpstream(afterRuntime) || beforeRuntime.Endpoint != afterRuntime.Endpoint || beforeRuntime.UpstreamModel != afterRuntime.UpstreamModel {
		return true
	}
	// Each setting of the record changes with the value that the selection
	// needs for it: the model map and the auxiliary model (decision D1).
	for _, setting := range ownedSettings {
		if !adapter.SameJSON(setting.desired(beforeRuntime), setting.desired(afterRuntime)) {
			return true
		}
	}
	return false
}

func (claudeAdapter) Inspect(_ context.Context, deps adapter.Dependencies, cfg domain.Config, runtime domain.Runtime) adapter.Status {
	clientAdapter := cfg.Clients[ID]
	if !clientAdapter.Enabled {
		return adapter.Status{Issue: "Claude adapter is disabled", RepairAction: "aigw sync"}
	}
	// A declared program that cannot be used is the registry's to report,
	// with its own fix, before the client's files are inspected.
	settings, err := SettingsPath(deps.Host)
	if err != nil {
		return adapter.Status{Issue: "Claude settings are not synchronized with the selected model", RepairAction: "aigw sync"}
	}
	reader, err := retainedExecutable(settings, cfg, runtime, deps.AIGWExecutable)
	if err != nil {
		return unsynchronized("Claude credential reader is not synchronized with the selected model", settings, deps.Host.Home, runtime)
	}
	inspection, err := InspectSettings(settings, runtime, reader)
	if err != nil {
		return unsynchronized("Claude settings are not synchronized with the selected model", settings, deps.Host.Home, runtime)
	}
	return adapter.Status{
		Ready: true, NativeModelOverride: inspection.NativeModelOverride, NativeModel: inspection.NativeModel,
		Auxiliary: inspection.Auxiliary,
	}
}

// AdoptSelection adopts nothing: Claude Code has no native selection that AIGW
// records as its Client Binding.
func (claudeAdapter) AdoptSelection(adapter.Dependencies, *domain.Config) (domain.ModelRef, error) {
	return domain.ModelRef{}, nil
}

func (claudeAdapter) Withdraw(cfg *domain.Config) {
	delete(cfg.Clients, ID)
}

// DefaultTargets returns Claude Code's settings file on the observed host.
func (claudeAdapter) DefaultTargets(deps adapter.Dependencies) ([]string, error) {
	path, err := SettingsPath(deps.Host)
	if err != nil || path == "" {
		return nil, err
	}
	return []string{path}, nil
}

// projectionRequired reports whether either side of a transition enables
// Claude Code, so that its settings are written or withdrawn. Whether its
// program is there is the registry's to decide (see Registry.PlanStopping).
func projectionRequired(before, after domain.Config) bool {
	return before.Clients[ID].Enabled || after.Clients[ID].Enabled
}

func projectionInput(cfg domain.Config) (bool, domain.Runtime, error) {
	disabled := !cfg.Clients[ID].Enabled
	if disabled {
		return true, domain.Runtime{}, nil
	}
	runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	return false, runtime, err
}
