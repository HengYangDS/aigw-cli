package codex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"aigw-cli/internal/adapter"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"

	"github.com/rogpeppe/go-internal/robustio"
)

func (codexAdapter) Verify(ctx context.Context, deps adapter.Dependencies, cfg domain.Config, runtime domain.Runtime, explicitRoute string) (_ adapter.Verification, result error) {
	binding := cfg.Clients[ID]
	program, stop := adapter.ResolveProgram(deps, cfg, ID)
	if stop != nil {
		return adapter.Verification{}, stop
	}
	reader := deps.AIGWExecutable
	if binding.Enabled && len(binding.Targets) > 0 && !binding.Model.IsZero() {
		targets := append([]string(nil), binding.Targets...)
		sort.Strings(targets)
		selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
		if err != nil {
			return adapter.Verification{}, err
		}
		selected, err = retainedRuntime(targets[0], cfg, selected, reader)
		if err != nil {
			return adapter.Verification{}, err
		}
		if selected.CredentialCommand != "" {
			reader = selected.CredentialCommand
		}
	}
	runtime.CredentialCommand = runtime.CredentialExecutable(reader)
	if explicitRoute != "" && binding.Enabled && program.Path != "" && len(binding.Targets) > 0 {
		isolated, workspace, err := isolateProjection(deps.Runner, cfg, runtime, binding, program.Path)
		if err != nil {
			return adapter.Verification{}, err
		}
		defer func() {
			if err := robustio.RemoveAll(workspace); err != nil {
				result = errors.Join(result, fmt.Errorf("remove isolated Codex verification files %s: %w", workspace, err))
			}
		}()
		cfg = isolated
	}
	verifyCtx, cancel := context.WithTimeout(ctx, 3*clientverification.ProtocolTimeout)
	defer cancel()
	runner, external := deps.Runner, cfg.Clients[ID].CredentialCommand != ""
	if external && runner != nil {
		runner = adapter.SuppressExternalCredentialDiagnostics(runner)
	}
	identity, notices, err := VerifyInvocation(verifyCtx, runner, cfg, program.Path, runtime, explicitRoute)
	return adapter.Verification{Version: identity.Version, SHA256: identity.SHA256, Scope: "Native file-tool execution and same-session recall", Notices: notices}, err
}

func retainedRuntime(target string, cfg domain.Config, runtime domain.Runtime, currentReader string) (domain.Runtime, error) {
	if currentReader == "" {
		return runtime, nil
	}
	if cfg.Clients[ID].CredentialCommand != "" {
		runtime.CredentialCommand = runtime.CredentialExecutable(currentReader)
		return runtime, nil
	}
	runtime.CredentialCommand = currentReader
	reader, err := adapter.RetainedDefaultReader(currentReader, false, func() (string, error) {
		return ObservedCredentialCommand(target, runtime)
	})
	if err != nil {
		return runtime, fmt.Errorf("inspect retained Codex credential reader: %w", err)
	}
	runtime.CredentialCommand = reader
	return runtime, nil
}

func isolateProjection(runner process.VerificationRunner, cfg domain.Config, runtime domain.Runtime, binding domain.ClientBinding, program string) (isolated domain.Config, workspace string, result error) {
	workspace, err := os.MkdirTemp("", "aigw-codex-route-verification-")
	if err != nil {
		return domain.Config{}, "", fmt.Errorf("create isolated Codex verification files: %w", err)
	}
	defer func() {
		if result == nil {
			return
		}
		if err := robustio.RemoveAll(workspace); err != nil {
			result = errors.Join(result, fmt.Errorf("remove failed Codex verification files %s: %w", workspace, err))
			return
		}
		workspace = ""
	}()
	selectedTargets := append([]string(nil), binding.Targets...)
	sort.Strings(selectedTargets)
	target := filepath.Join(workspace, "config.toml")
	if err := CopyProjection(selectedTargets[0], target); err != nil {
		return domain.Config{}, workspace, fmt.Errorf("copy Codex verification input: %w", err)
	}
	before := HomeTarget(target)
	after := before
	after.Executable = program
	after.CreateIfAbsent = true
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		return domain.Config{}, workspace, fmt.Errorf("resolve selected Codex client files: %w", err)
	}
	selected.CredentialCommand = selected.CredentialExecutable(runtime.CredentialCommand)
	if _, err := reconcileConfigs(runner, []TargetRef{before}, []TargetRef{after}, selected, runtime, true); err != nil {
		return domain.Config{}, workspace, fmt.Errorf("prepare isolated Codex verification files: %w", err)
	}
	isolated = cfg.Clone()
	binding.Targets = []string{target}
	isolated.Clients[ID] = binding
	return isolated, workspace, nil
}
