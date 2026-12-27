package codex

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
)

// ExecutableIdentity identifies the exact Codex executable used for a probe.
type ExecutableIdentity struct {
	Version string
	SHA256  string
}

func (identity ExecutableIdentity) known() bool {
	return identity.Version != "" && identity.SHA256 != ""
}

func (identity ExecutableIdentity) same(other ExecutableIdentity) bool {
	return identity.known() && identity == other
}

// IdentifyExecutable measures a Codex executable through its public version
// command and the bytes at the configured path.
func IdentifyExecutable(ctx context.Context, runner process.VerificationRunner, executable, codexHome, temporary string) (ExecutableIdentity, error) {
	if strings.TrimSpace(executable) == "" {
		return ExecutableIdentity{}, fmt.Errorf("Codex executable is not configured")
	}
	if runner == nil {
		return ExecutableIdentity{}, fmt.Errorf("Codex capture runner is unavailable")
	}
	digest, err := fileSHA256(executable)
	if err != nil {
		return ExecutableIdentity{}, probeSetupError{fmt.Errorf("read Codex executable: %w", err)}
	}
	output, diagnostic, err := runner.RunCaptureStreams(ctx, process.Plan{
		Executable: executable,
		Args:       []string{"--version"},
		Env:        codexEnvironment(codexHome, temporary),
	})
	if err != nil {
		return ExecutableIdentity{}, fmt.Errorf("inspect Codex version: %w", err)
	}
	if process.DiagnosticFailure(diagnostic) {
		return ExecutableIdentity{}, fmt.Errorf("Codex version probe emitted a native-client warning or error; executable identity is unqualified")
	}
	version := strings.TrimSpace(string(output))
	if version == "" {
		return ExecutableIdentity{}, fmt.Errorf("Codex reported no version")
	}
	return ExecutableIdentity{Version: version, SHA256: digest}, nil
}

var verificationSessionID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// VerificationPlan builds one native turn in an operation-owned Codex home.
// An exact session ID resumes that home's synthetic history, never the newest
// operator session. JSON events and the private final file are separate evidence.
func VerificationPlan(executable, configPath, outputPath string, runtime domain.Runtime, prompt, sessionID string) (process.Plan, error) {
	if strings.TrimSpace(executable) == "" {
		return process.Plan{}, fmt.Errorf("Codex executable is not configured")
	}
	if strings.TrimSpace(configPath) == "" {
		return process.Plan{}, fmt.Errorf("Codex configuration target is not configured")
	}
	if strings.TrimSpace(runtime.UpstreamModel) == "" {
		return process.Plan{}, fmt.Errorf("Codex has no model name for %q", runtime.Model)
	}
	if strings.TrimSpace(outputPath) == "" {
		return process.Plan{}, fmt.Errorf("Codex verification output path is not configured")
	}
	if strings.TrimSpace(prompt) == "" {
		return process.Plan{}, fmt.Errorf("Codex verification prompt is missing")
	}
	if sessionID != "" && !verificationSessionID.MatchString(sessionID) {
		return process.Plan{}, fmt.Errorf("Codex verification session identity is invalid")
	}
	args := []string{"exec", "--sandbox", "read-only", "--color", "never", "--cd", filepath.Dir(outputPath),
		"-c", "sqlite_home=" + strconv.Quote(filepath.Join(filepath.Dir(configPath), "state")),
		"-c", "log_dir=" + strconv.Quote(filepath.Join(filepath.Dir(configPath), "log")),
		// A new home starts Codex's memory work on another model; the session
		// sends requests for the checked model only.
		"-c", "features.memories=false",
		// An approval policy that asks a person makes codex exec warn that it
		// rejects every approval request; the check's read-only turn needs none.
		"-c", "approval_policy=" + strconv.Quote("never"),
	}
	if sessionID != "" {
		args = append(args, "resume")
	}
	args = append(args, "--ignore-rules", "--skip-git-repo-check", "--strict-config", "--json", "--output-last-message", outputPath, "--model", runtime.UpstreamModel)
	if sessionID != "" {
		args = append(args, sessionID)
	}
	args = append(args, prompt)
	return process.Plan{
		Executable: executable,
		Args:       args,
		Env:        codexEnvironment(filepath.Dir(configPath), filepath.Join(filepath.Dir(configPath), "tmp")),
	}, nil
}

func runCodexReadOnly(ctx context.Context, runner process.VerificationRunner, executable, codexHome, temporary string, args ...string) ([]byte, error) {
	if runner == nil {
		return nil, fmt.Errorf("Codex capture runner is unavailable")
	}
	output, diagnostic, err := runner.RunCaptureStreams(ctx, process.Plan{
		Executable: executable,
		Args:       args,
		Env:        codexEnvironment(codexHome, temporary),
	})
	if err != nil {
		return nil, fmt.Errorf("run %s %s: %w", filepath.Base(executable), strings.Join(args, " "), err)
	}
	if process.DiagnosticFailure(diagnostic) {
		return nil, fmt.Errorf("Codex catalog probe emitted a native-client warning or error; catalog identity is unqualified")
	}
	return output, nil
}

// parentSessionVariables are the variables through which a parent Codex
// session configures its own client: its thread, tool call and sandbox, its
// execution server and originator, the credentials that it passes, and its
// state folder. A check verifies the configuration file that AIGW wrote, so
// Codex must not take any of them from the process that runs the check. The
// home, proxies, locale and CODEX_CA_CERTIFICATE stay.
var parentSessionVariables = []string{
	"CODEX_THREAD_ID", "CODEX_TOOL_CALL_ID", "CODEX_SANDBOX", "CODEX_SANDBOX_NETWORK_DISABLED",
	"CODEX_EXEC_SERVER_URL", "CODEX_INTERNAL_ORIGINATOR_OVERRIDE", "CODEX_API_KEY", "CODEX_ACCESS_TOKEN", "CODEX_SQLITE_HOME",
}

// WithoutParentSession returns env without parentSessionVariables, in any
// case, and never nil, since a nil Env starts a process with the whole
// environment of its parent. A check and the release journey start Codex with
// this rule.
func WithoutParentSession(env []string) []string {
	return slices.DeleteFunc(append(make([]string, 0, len(env)), env...), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains(parentSessionVariables, strings.ToUpper(key))
	})
}

func codexEnvironment(home, temporary string) []string {
	environment := slices.DeleteFunc(WithoutParentSession(os.Environ()), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		return key == "CODEX_HOME" || temporary != "" && slices.Contains([]string{"TMPDIR", "TMP", "TEMP"}, key)
	})
	if home != "" {
		environment = append(environment, "CODEX_HOME="+home)
	}
	if temporary != "" {
		for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
			environment = append(environment, key+"="+temporary)
		}
	}
	return environment
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read Codex executable: %w", err)
	}
	defer func() { _ = file.Close() }()
	digest, err := platform.ReadSHA256(file)
	if err != nil {
		return "", fmt.Errorf("hash Codex executable: %w", err)
	}
	return digest, nil
}
