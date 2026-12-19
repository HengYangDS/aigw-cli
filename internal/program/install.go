package program

import (
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/program/artifact"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/rogpeppe/go-internal/robustio"
)

// ErrRollbackConfiguration means the retained program cannot read the current configuration.
var ErrRollbackConfiguration = errors.New("retained program cannot read the current configuration")

// ErrProgramStartupVerification means a staged program could not prove it can run.
var ErrProgramStartupVerification = errors.New("staged program failed startup verification; active program is unchanged")

// installPortableArchive verifies and extracts a portable archive, then
// installs the contained binary using one cross-platform recoverable replacement
// owner. Startup and version verification precede any installation mutation.
func (u Updater) installPortableArchive(ctx context.Context, archivePath, checksumsPath, version string) (bool, error) {
	binary, err := (artifact.Target{OS: u.GOOS, Arch: u.GOARCH}).ReadProgram(archivePath, checksumsPath, version)
	if err != nil {
		return false, err
	}
	if _, err := u.verifyProgram(ctx, binary, version, nil); err != nil {
		return false, err
	}
	return u.replacePortableBinary(ctx, binary)
}

// verifyProgram runs a staged program's version check and, with config, its
// configuration export. It returns the version the program reports.
func (u Updater) verifyProgram(ctx context.Context, binary []byte, version string, config []byte) (reported string, result error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	directory, err := os.MkdirTemp(filepath.Dir(u.Executable), ".aigw-verify-")
	if err != nil {
		return "", fmt.Errorf("prepare candidate verification: %w", err)
	}
	defer func() { result = errors.Join(result, robustio.RemoveAll(directory)) }()
	program := filepath.Join(directory, filepath.Base(u.Executable))
	if err := os.WriteFile(program, binary, 0o700); err != nil {
		return "", fmt.Errorf("stage candidate verification: %w", err)
	}
	if u.Runner == nil {
		u.Runner = process.Runner{}
	}
	home := filepath.Join(directory, "home")
	environment := map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": home, "XDG_DATA_HOME": home,
	}
	plan := process.Plan{Executable: program, Args: []string{"--version"}, Env: []string{
		"PATH=", "AIGW_SECRET_BACKEND=env", "NO_COLOR=1",
		"TMPDIR=" + directory, "TMP=" + directory, "TEMP=" + directory,
	}}
	for name, value := range environment {
		plan.Env = append(plan.Env, name+"="+value)
	}
	verificationContext, cancel := context.WithTimeout(ctx, releaseRequestTimeout)
	defer cancel()
	output, err := u.captureReleaseCommand(verificationContext, plan)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrProgramStartupVerification, err)
	}
	reported, found := strings.CutPrefix(strings.TrimSpace(string(output)), "aigw version ")
	parsed, parseErr := parseVersion(reported)
	if !found || parseErr != nil || parsed == nil {
		return "", errors.New("program did not report a valid version; installed program is unchanged")
	}
	if version != "" && reported != version {
		return "", fmt.Errorf("candidate program did not report expected version %s; installed program is unchanged", version)
	}
	if config == nil {
		return reported, ctx.Err()
	}
	path, err := platform.ConfigPathFor(runtime.GOOS, environment)
	if err != nil {
		return "", err
	}
	if err := platform.WriteFileAtomicExactMode(path, config, 0o600); err != nil {
		return "", fmt.Errorf("stage configuration verification: %w", err)
	}
	plan.Args = []string{"config", "export"}
	output, runErr := u.Runner.RunCapture(verificationContext, plan)
	if runErr != nil {
		if exit, ok := errors.AsType[*exec.ExitError](runErr); ok && exit.ProcessState != nil && exit.Exited() && exit.ExitCode() > 0 && verificationContext.Err() == nil {
			return "", fmt.Errorf("%w: retained configuration export failed: %w", ErrRollbackConfiguration, runErr)
		}
		return "", fmt.Errorf("verify configuration export with program: %w", runErr)
	}
	// A program of an earlier release reads no aigw.toml, so it exports
	// its own empty configuration in its own schema: only an export in the
	// schema of the configuration that it was given shows that it read it.
	// That is the file's own version, not this program's, so that a file
	// restored from before an upgrade that moved the schema goes back to the
	// release that wrote it.
	var given, manifest struct {
		Version int `toml:"version"`
	}
	if err := toml.Unmarshal(config, &given); err != nil || given.Version == 0 {
		return "", ErrRollbackConfiguration
	}
	parseErr = toml.Unmarshal(output, &manifest)
	if parseErr != nil || manifest.Version != given.Version {
		return "", ErrRollbackConfiguration
	}
	return reported, ctx.Err()
}

func (u Updater) replacePortableBinary(ctx context.Context, binary []byte) (activated bool, resultErr error) {
	if err := RequirePortableOwnership(u.Executable); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if strings.TrimSpace(u.Executable) == "" {
		return false, errors.New("AIGW executable path is empty")
	}
	previous, err := RollbackPath(u.Executable)
	if err != nil {
		return false, err
	}
	if err := refuseRollbackDirectory(previous); err != nil {
		return false, err
	}
	information, err := os.Stat(u.Executable)
	if err != nil {
		return false, fmt.Errorf("inspect current AIGW executable: %w", err)
	}
	directory, err := os.MkdirTemp(filepath.Dir(u.Executable), ".aigw-replace-")
	if err != nil {
		return false, fmt.Errorf("prepare AIGW replacement: %w", err)
	}
	defer func() { resultErr = errors.Join(resultErr, robustio.RemoveAll(directory)) }()
	candidate := filepath.Join(directory, filepath.Base(u.Executable))
	if err := platform.WriteFileAtomicExactMode(candidate, binary, information.Mode().Perm()); err != nil {
		return false, fmt.Errorf("stage AIGW replacement: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := commitProgramReplacement(candidate, u.Executable, previous, robustio.Rename); err != nil {
		return false, err
	}
	return true, nil
}

// commitProgramReplacement activates candidate over current and then keeps the
// replaced program at previous. The replaced program is linked beside the
// candidate first, so current stays in place until activation and an existing
// previous copy survives a failed activation.
func commitProgramReplacement(candidate, current, previous string, rename func(string, string) error) error {
	staged := previous + ".replaced"
	// A staged copy left by an interrupted rotation is replaced, so the next
	// replacement uses the same path.
	if err := os.Remove(staged); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("replace AIGW executable: clear staged program: %w", err)
	}
	if err := os.Link(current, staged); err != nil {
		return fmt.Errorf("replace AIGW executable: stage replaced program: %w", err)
	}
	if err := rename(candidate, current); err != nil {
		_ = os.Remove(staged)
		return fmt.Errorf("replace AIGW executable: %w", err)
	}
	if err := rename(staged, previous); err != nil {
		return fmt.Errorf("replace AIGW executable: keep the replaced program at %s: %w", staged, err)
	}
	return nil
}

// Rollback restores the immediately preceding portable AIGW executable without
// accessing the network. It swaps the current and previous binaries so the
// action itself remains reversible and never creates an unbounded chain. It
// moves no credential.
func (u Updater) Rollback(ctx context.Context, config []byte) (Transition, error) {
	if err := RequirePortableOwnership(u.Executable); err != nil {
		return Transition{}, err
	}
	if err := ctx.Err(); err != nil {
		return Transition{}, err
	}
	if strings.TrimSpace(u.Executable) == "" {
		return Transition{}, errors.New("AIGW executable path is empty")
	}
	backup, err := RollbackPath(u.Executable)
	if err != nil {
		return Transition{}, err
	}
	info, err := os.Stat(backup)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Transition{}, fmt.Errorf("no previous portable AIGW binary is available")
		}
		return Transition{}, fmt.Errorf("read previous AIGW executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Transition{}, fmt.Errorf("read previous AIGW executable %s: not a regular file", backup)
	}
	previous, err := os.ReadFile(backup)
	if err != nil {
		return Transition{}, fmt.Errorf("read previous AIGW executable: %w", err)
	}
	if _, err := os.Stat(u.Executable); err != nil {
		return Transition{}, fmt.Errorf("inspect current AIGW executable: %w", err)
	}
	version, err := u.verifyProgram(ctx, previous, "", config)
	if err != nil {
		return Transition{}, err
	}
	activated, err := u.replacePortableBinary(ctx, previous)
	if !activated {
		return Transition{}, fmt.Errorf("restore previous AIGW executable: %w", err)
	}
	// The summary names no command: the restored program may be a release
	// whose commands differ from this one's.
	return Transition{State: TransitionRestored, Version: normalizeVersion(version),
		Summary: "restored the previous program version and retained the replaced program."}, err
}

// RollbackPath derives the sibling backup path for executable, keeping the
// operator's spelling of its folder. A path without a folder has no sibling
// folder, so it refuses rather than place the copy in the working directory.
func RollbackPath(executable string) (string, error) {
	index := strings.LastIndexAny(executable, `/\`)
	if index < 0 {
		return "", noFolderError{path: executable}
	}
	return executable[:index+1] + ".aigw.previous", nil
}

// noFolderError is a program path without a folder, beside which AIGW cannot
// place its rollback copy.
type noFolderError struct{ path string }

func (e noFolderError) Error() string {
	return fmt.Sprintf("program path %s has no folder; name the program file with its folder, such as ./%s", e.path, e.path)
}

// NextAction is the step after which the command succeeds.
func (e noFolderError) NextAction() string {
	return "Name the program file with its folder, such as ./" + e.path + ", then run the same command again."
}
