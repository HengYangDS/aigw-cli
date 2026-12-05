package claude

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"aigw-cli/internal/adapter"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"

	"github.com/rogpeppe/go-internal/robustio"
)

func retainedExecutable(path string, cfg domain.Config, runtime domain.Runtime, currentReader string) (string, error) {
	reader, err := adapter.RetainedDefaultReader(currentReader, cfg.Clients[ID].CredentialCommand != "", func() (string, error) {
		return ObservedCredentialExecutable(path, runtime)
	})
	if err != nil {
		return "", fmt.Errorf("inspect retained Claude credential reader: %w", err)
	}
	return runtime.CredentialExecutable(reader), nil
}

func (claudeAdapter) Verify(ctx context.Context, deps adapter.Dependencies, cfg domain.Config, runtime domain.Runtime, explicitRoute string) (_ adapter.Verification, result error) {
	clientAdapter := cfg.Clients[ID]
	if clientAdapter.CredentialCommand == "" {
		if deps.Secrets == nil {
			return adapter.Verification{}, fmt.Errorf("Token for provider %q is unavailable: secret store is unavailable", runtime.ProviderID)
		}
		// The client reads the Token itself; a missing one is named before a session starts.
		if _, err := deps.Secrets.Get(runtime.ProviderID); err != nil {
			instruction, _ := secret.TokenRecovery(deps.Secrets, runtime.ProviderID)
			return adapter.Verification{}, fmt.Errorf("Token for provider %q is unavailable: %w; %s", runtime.ProviderID, err, instruction)
		}
	}
	if !clientAdapter.Enabled {
		return adapter.Verification{}, fmt.Errorf("claude adapter is disabled; run `aigw sync`")
	}
	program, stop := adapter.ResolveProgram(deps, cfg, ID)
	if stop != nil {
		return adapter.Verification{}, stop
	}
	if program.Path == "" {
		return adapter.Verification{}, adapter.ProgramNotFound(cfg, ID)
	}
	settings, err := SettingsPath(deps.Host)
	if err != nil {
		return adapter.Verification{}, err
	}
	verifyCtx, cancel := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	defer cancel()
	reader := deps.AIGWExecutable
	if !clientAdapter.Model.IsZero() {
		selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
		if err != nil {
			return adapter.Verification{}, err
		}
		reader, err = retainedExecutable(settings, cfg, selected, reader)
		if err != nil {
			return adapter.Verification{}, err
		}
	}
	runtime.CredentialCommand = runtime.CredentialExecutable(reader)
	settingsPath := settings
	if explicitRoute != "" {
		isolated, workspace, err := isolateProjection(cfg, runtime, settings)
		if err != nil {
			return adapter.Verification{}, err
		}
		defer func() {
			if err := robustio.RemoveAll(workspace); err != nil {
				result = errors.Join(result, fmt.Errorf("remove isolated Claude verification files %s: %w", workspace, err))
			}
		}()
		settingsPath = isolated
	}
	runner, external := deps.Runner, clientAdapter.CredentialCommand != ""
	if external && runner != nil {
		runner = adapter.SuppressExternalCredentialDiagnostics(runner)
	}
	reported, err := verifyRuntime(verifyCtx, runner, program.Path, settingsPath, runtime, explicitRoute, "")
	verification := adapter.Verification{Version: reported.version, Scope: "Native text response; tools and continuation are not probed", Notices: reported.notices}
	if err != nil || !runtime.Auxiliary.Present() {
		return verification, err
	}
	named, err := settingsNameAuxiliaryModel(settingsPath, runtime)
	if err != nil {
		return verification, err
	}
	if !named {
		verification.Scope += "; the haiku alias is not run, because the settings name another model for it"
		return verification, nil
	}
	auxiliaryNotices, err := verifyAuxiliaryModel(ctx, runner, program.Path, settingsPath, runtime, explicitRoute)
	verification.Notices = clientverification.Collect(verification.Notices, auxiliaryNotices...)
	return verification, err
}

// settingsNameAuxiliaryModel reports whether the settings at path, which the
// session reads, name the auxiliary model for the haiku alias. A value that
// the user set, or an earlier one of AIGW's that the next synchronization
// replaces, is the inspection's to report (decisions D4 and D6), so the check
// does not run the alias against it.
func settingsNameAuxiliaryModel(path string, runtime domain.Runtime) (bool, error) {
	snapshot, err := captureSnapshot(path)
	if err != nil {
		return false, fmt.Errorf("read Claude settings: %w", err)
	}
	document, err := decodeSettings(snapshot)
	if err != nil {
		return false, err
	}
	environment, _ := decodeEnvironment(document)
	return adapter.SameJSON(environment[auxiliaryModelVariable], adapter.RawJSON(runtime.Auxiliary.ID)), nil
}

// auxiliaryAlias is the alias through which Claude Code runs its background
// work, and which the auxiliary model's variable names.
const auxiliaryAlias = "haiku"

// verifyAuxiliaryModel runs Claude Code once more, on its auxiliary alias, in
// a bound of its own, and passes only when the session that Claude Code
// reports requested the auxiliary model.
func verifyAuxiliaryModel(ctx context.Context, runner process.VerificationRunner, executable, settingsPath string, runtime domain.Runtime, explicitRoute string) ([]*clientverification.Notice, error) {
	auxiliaryCtx, cancel := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	defer cancel()
	result, err := verifyRuntime(auxiliaryCtx, runner, executable, settingsPath, runtime, explicitRoute, auxiliaryAlias)
	if err != nil {
		return result.notices, fmt.Errorf("Claude Code on its %s alias: %w", auxiliaryAlias, err)
	}
	if result.model != runtime.Auxiliary.ID {
		return result.notices, fmt.Errorf("Claude Code's %s alias requested %q rather than the auxiliary model %q; run `aigw sync`", auxiliaryAlias, result.model, runtime.Auxiliary.ID)
	}
	return result.notices, nil
}

func isolateProjection(cfg domain.Config, runtime domain.Runtime, source string) (settingsPath, workspace string, result error) {
	workspace, err := os.MkdirTemp("", "aigw-claude-route-verification-")
	if err != nil {
		return "", "", fmt.Errorf("create isolated Claude verification files: %w", err)
	}
	defer func() {
		if result == nil {
			return
		}
		if err := robustio.RemoveAll(workspace); err != nil {
			result = errors.Join(result, fmt.Errorf("remove failed Claude verification files %s: %w", workspace, err))
			return
		}
		workspace = ""
	}()
	settingsPath = filepath.Join(workspace, "settings.json")
	if err := CopyProjection(source, settingsPath); err != nil {
		return "", workspace, fmt.Errorf("copy Claude verification files: %w", err)
	}
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		return "", workspace, fmt.Errorf("resolve selected Claude client files: %w", err)
	}
	if _, err := ReconcileSettings(settingsPath, false, runtime, runtime.CredentialCommand, selected.UpstreamModel); err != nil {
		return "", workspace, fmt.Errorf("prepare isolated Claude verification files: %w", err)
	}
	return settingsPath, workspace, nil
}
