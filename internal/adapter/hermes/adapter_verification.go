package hermes

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aigw-cli/internal/adapter"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
)

// Bounds for the gateway that the verification chat auto-starts: it exits on
// its own once idle, a native stop is the one fallback, and the home's remover
// keeps the home while the gateway still holds it.
var (
	hermesGatewayIdleWait = 15 * time.Second
	hermesGatewayStopWait = 15 * time.Second
	hermesGatewayPoll     = 250 * time.Millisecond
)

// verificationEnvironment is env as Hermes' verification runs with it:
// WithoutParentSession's result, then the home's own variables.
func verificationEnvironment(env, variables []string) []string {
	return append(WithoutParentSession(env), variables...)
}

// WithoutParentSession returns env without the variables through which a
// parent Hermes session selects its own provider, model, profile, session and
// install-state folder, nor the ones that its launch flags --safe-mode,
// --ignore-user-config, --ignore-rules, --yolo and --accept-hooks export to
// its children (parentSessionVariable), since the check verifies the
// configuration that AIGW wrote. PATH, HOME, proxies, locale and Hermes' other
// settings stay. A check and the release journey start Hermes with this rule.
func WithoutParentSession(env []string) []string {
	environment := []string{}
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if !parentSessionVariable(key) {
			environment = append(environment, entry)
		}
	}
	return environment
}

func parentSessionVariable(key string) bool {
	return strings.HasPrefix(key, "HERMES_SESSION_") || slices.Contains([]string{
		"HERMES_HOME", "HERMES_DISABLE_LAZY_INSTALLS", "HERMES_INSTALL_STATE_DIR", "HERMES_GATEWAY_LOCK_DIR", "HERMES_GATEWAY_SESSION", "HERMES_INTERACTIVE", "HERMES_EXEC_ASK",
		"HERMES_CRON_SESSION", "HERMES_INFERENCE_PROVIDER", "HERMES_INFERENCE_MODEL", "HERMES_MODEL", "HERMES_PROFILE",
		"HERMES_SAFE_MODE", "HERMES_IGNORE_USER_CONFIG", "HERMES_IGNORE_RULES", "HERMES_YOLO_MODE", "HERMES_ACCEPT_HOOKS",
	}, key)
}

// verificationRequest is everything one isolated Hermes verification runs with:
// the adapter's dependencies, the target home its report names, the launcher
// its declaration resolves to, the runtime AIGW selected for it, the provider
// entries that the projection owns, the isolated configuration, and the
// auxiliary slots to probe.
type verificationRequest struct {
	deps     adapter.Dependencies
	target   string
	program  string
	selected domain.Runtime
	provided []string
	data     []byte
	probes   []auxiliaryProbe
}

// verifyIsolated runs the bounded probes from a disposable home that runs a
// private copy of the configured installation's selected dependencies, started
// as the request's program, the launcher that Hermes's declaration resolves
// to, reports, with its target and its configuration file: the version, one
// chat turn, and then one request for each auxiliary slot.
func verifyIsolated(ctx context.Context, request verificationRequest) (_ adapter.Verification, result error) {
	// Building the home and running the probes each have their own bound, so a
	// slow copy is reported as such and does not shorten the probes.
	setupCtx, cancelSetup := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	home, err := CreateVerificationHome(setupCtx, request.deps.Runner, request.target, request.program, os.Environ())
	cancelSetup()
	if err != nil {
		return adapter.Verification{}, err
	}
	probeCtx, cancel := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	defer cancel()
	// notices are the client's own warnings and errors that name no
	// configuration AIGW writes, which leave the verdict to the answer.
	var notices []*clientverification.Notice
	environment := verificationEnvironment(os.Environ(), home.Variables())
	plan := func(args ...string) process.Plan {
		executable, arguments := home.Command(args...)
		return process.Plan{Executable: executable, Directory: home.Path, Env: environment, Args: arguments}
	}
	defer func() {
		releaseVerificationGateway(ctx, request.deps.Runner, plan("gateway", "stop"))
		result = errors.Join(result, home.Remove())
	}()
	if err := os.WriteFile(filepath.Join(home.Path, "config.yaml"), request.data, 0o600); err != nil {
		return adapter.Verification{}, fmt.Errorf("prepare isolated Hermes verification policy: %w", err)
	}
	version, diagnostic, err := request.deps.Runner.RunCaptureStreams(probeCtx, plan("--version"))
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			return adapter.Verification{}, errors.New("hermes version probe timed out")
		case errors.Is(err, context.Canceled):
			return adapter.Verification{}, errors.New("hermes version probe interrupted")
		default:
			return adapter.Verification{}, errors.New("hermes version probe failed")
		}
	}
	if process.DiagnosticFailure(diagnostic) {
		notice, failure := clientverification.Diagnostic(declaration(request.selected, request.provided), diagnostic)
		if failure != nil {
			return adapter.Verification{Notices: notices}, failure
		}
		notices = clientverification.Collect(notices, notice)
	}
	probe := plan("chat", "--quiet", "--query-file", "-", "--oneshot", "--max-turns", "1", "--run-budget", "45", "--ignore-rules", "--source", "tool")
	probe.Stdin = "Reply with exactly AIGW_OK."
	response, diagnostic, err := request.deps.Runner.RunCaptureStreams(probeCtx, probe)
	if err != nil {
		return adapter.Verification{Notices: notices}, errors.Join(errors.New("hermes inference failed; external credential diagnostics suppressed"), probeCtx.Err())
	}
	if process.DiagnosticFailure(diagnostic) {
		notice, failure := clientverification.Diagnostic(declaration(request.selected, request.provided), diagnostic)
		if failure != nil {
			return adapter.Verification{Notices: notices}, failure
		}
		notices = clientverification.Collect(notices, notice)
	}
	if strings.TrimSpace(string(response)) != "AIGW_OK" {
		return adapter.Verification{Notices: notices}, clientverification.Reported("hermes model response did not return the expected AIGW_OK verification marker", response, diagnostic)
	}
	for _, probe := range request.probes {
		notice, err := proveAuxiliarySlot(ctx, request.deps.Runner, auxiliaryProbePlan(home, environment, probe.task), probe, declaration(request.selected, request.provided))
		notices = clientverification.Collect(notices, notice)
		if err != nil {
			return adapter.Verification{Notices: notices}, err
		}
	}
	executable, err := os.ReadFile(request.program)
	if err != nil {
		return adapter.Verification{Notices: notices}, err
	}
	return adapter.Verification{Version: strings.TrimSpace(string(version)), SHA256: fmt.Sprintf("%x", sha256.Sum256(executable)), Scope: verificationScope(request.probes), Notices: notices}, nil
}

// releaseVerificationGateway waits for the verification gateway to exit on
// idle and, when it outlives that bound, asks it once to stop through the
// native command, which refuses an active turn. It never signals the gateway;
// the home's remover decides deletion from GatewayAbsent's records. The stop
// outlives a canceled verification, so an interrupted run still releases its
// home within the bounds.
func releaseVerificationGateway(ctx context.Context, runner process.VerificationRunner, stop process.Plan) {
	if AwaitGatewayAbsence(stop.Directory, hermesGatewayIdleWait, hermesGatewayPoll) {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), clientverification.ProtocolTimeout)
	defer cancel()
	_, _, _ = runner.RunCaptureStreams(ctx, stop)
	AwaitGatewayAbsence(stop.Directory, hermesGatewayStopWait, hermesGatewayPoll)
}
