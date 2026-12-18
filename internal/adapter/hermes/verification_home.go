package hermes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"

	"github.com/rogpeppe/go-internal/robustio"
)

// GatewayAbsent reports whether no Hermes gateway runs for the home: no process
// holds <home>/gateway.lock, Hermes's own authority on a running gateway, the
// gateway process that <home>/gateway_state.json records has exited, and no
// launched gateway is still starting. A gateway releases its lock before it
// writes its exit records and logs into the home, and Hermes keeps the state
// file after the gateway stops, so the free lock alone does not prove that the
// process ended. A launch writes <home>/logs/gateway-stdio.log before the
// gateway takes its lock or records itself, so a home with that log is still
// owned until <home>/state/gateway.lifecycle.json says the gateway exited, or
// names a process that is gone. A home with none of these files never launched
// or recorded a gateway.
func GatewayAbsent(home string) (bool, error) {
	if free, err := gatewayLockFree(home); err != nil || !free {
		return false, err
	}
	if exited, err := recordedGatewayExited(home); err != nil || !exited {
		return false, err
	}
	return launchedGatewayFinished(home)
}

// gatewayEvidentlyRunning reports whether Hermes's own records show a gateway
// still running for the home: a held lock, a live recorded process, or a
// lifecycle record that names a live process. A launch with none of these
// keeps its home owned, but nothing proves that a gateway still runs.
func gatewayEvidentlyRunning(home string) (bool, error) {
	if free, err := gatewayLockFree(home); err != nil || !free {
		return !free, err
	}
	if exited, err := recordedGatewayExited(home); err != nil || !exited {
		return !exited, err
	}
	lifecycle, err := readGatewayLifecycle(home)
	if err != nil || lifecycle.Phase != "running" {
		return false, err
	}
	exited, err := processExited(lifecycle.PID)
	return !exited, err
}

// launchedGatewayFinished reports whether a gateway launched into the home has
// ended, from Hermes's own lifecycle record. A home without a launch log never
// launched one.
func launchedGatewayFinished(home string) (bool, error) {
	if _, err := os.Stat(filepath.Join(home, "logs", "gateway-stdio.log")); errors.Is(err, os.ErrNotExist) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	lifecycle, err := readGatewayLifecycle(home)
	if err != nil {
		return false, err
	}
	switch lifecycle.Phase {
	case "exited":
		return true, nil
	case "running":
		// A running record without a process names none to test: the launch
		// has not proved that it ended. Hermes reads a running record whose
		// process is gone as an unclean exit.
		if lifecycle.PID <= 0 {
			return false, nil
		}
		return processExited(lifecycle.PID)
	default:
		return false, nil
	}
}

// gatewayLifecycle is the record a Hermes gateway keeps in
// <home>/state/gateway.lifecycle.json: phase "running" from boot and "exited"
// on a clean exit. A missing record reads as an empty phase.
type gatewayLifecycle struct {
	Phase string `json:"phase"`
	PID   int    `json:"pid"`
}

func readGatewayLifecycle(home string) (gatewayLifecycle, error) {
	var lifecycle gatewayLifecycle
	data, err := os.ReadFile(filepath.Join(home, "state", "gateway.lifecycle.json"))
	if errors.Is(err, os.ErrNotExist) {
		return lifecycle, nil
	}
	if err != nil {
		return lifecycle, err
	}
	if err := json.Unmarshal(data, &lifecycle); err != nil {
		return lifecycle, fmt.Errorf("read the Hermes gateway lifecycle: %w", err)
	}
	return lifecycle, nil
}

func gatewayLockFree(home string) (bool, error) {
	lock, err := os.Open(filepath.Join(home, "gateway.lock"))
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
}

// recordedGatewayExited reports whether the gateway process that
// gateway_state.json records has exited.
func recordedGatewayExited(home string) (bool, error) {
	data, err := os.ReadFile(filepath.Join(home, "gateway_state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	var state struct {
		PID int `json:"pid"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return false, fmt.Errorf("read the Hermes gateway state: %w", err)
	}
	return processExited(state.PID)
}

// processExited tests a recorded process with signal 0, which delivers nothing
// and only reports whether the process exists. A record without a process
// names none.
func processExited(pid int) (bool, error) {
	if pid <= 0 {
		return true, nil
	}
	switch err := syscall.Kill(pid, 0); {
	case errors.Is(err, syscall.ESRCH):
		return true, nil
	case err == nil, errors.Is(err, syscall.EPERM):
		return false, nil
	default:
		return false, err
	}
}

// removeVerificationHome deletes the home once its gateway is absent. Otherwise
// it retains the home and names it, and it says a gateway still runs only when
// Hermes's own records show one.
func removeVerificationHome(home string) error {
	absent, err := GatewayAbsent(home)
	switch {
	case err != nil:
		return fmt.Errorf("cannot confirm that the Hermes verification gateway exited; retained %s: %w", home, err)
	case absent:
		return robustio.RemoveAll(home)
	}
	if running, err := gatewayEvidentlyRunning(home); err == nil && !running {
		return fmt.Errorf("cannot confirm that the Hermes gateway launched for verification ended; retained %s", home)
	}
	return fmt.Errorf("the Hermes verification gateway is still running; retained %s", home)
}

// VerificationHome is a disposable Hermes home outside the operator's data
// roots. Hermes runs in it on a private copy of the dependency environment that
// the configured installation selects, with a named install-state folder, so it
// repairs, selects, builds and collects nothing of the operator's. AIGW makes no
// link into a native data root; the copy keeps the environment's own link to
// its base interpreter.
type VerificationHome struct {
	// Path is HERMES_HOME for every command started in the home.
	Path    string
	python  string
	command runtimeCommand
}

// Variables are the settings that start Hermes in the home: the home, its
// gateway lock folder, its named install-state folder, and no on-demand
// installation.
func (home VerificationHome) Variables() []string {
	return []string{
		"HERMES_HOME=" + home.Path, "HERMES_DISABLE_LAZY_INSTALLS=1",
		"HERMES_INSTALL_STATE_DIR=" + filepath.Join(home.Path, "install-state"),
		"HERMES_GATEWAY_LOCK_DIR=" + GatewayLockDirectory(home.Path),
	}
}

// Command is the program and arguments that start Hermes with args on the
// home's copy of the dependency environment, as the installed launcher starts
// it on its own.
func (home VerificationHome) Command(args ...string) (string, []string) {
	return home.python, slices.Concat(home.command.arguments, args)
}

// Remove deletes the home once its gateway is absent, and otherwise retains it
// and names it.
func (home VerificationHome) Remove() error { return removeVerificationHome(home.Path) }

// CreateVerificationHome makes the home for the Hermes home whose
// configuration file is target, run by the installed launcher program in
// environment: it asks the launcher for its start-up command once, requires a
// Hermes release that honours the named install-state folder, finds the
// dependency environment that the installation of the launcher's checkout
// selects, and copies it into the home within ctx. It starts no Hermes command
// but the launcher's report, and it refuses, removing the home, when any step
// fails.
func CreateVerificationHome(ctx context.Context, runner process.VerificationRunner, target, program string, environment []string) (VerificationHome, error) {
	root := filepath.Dir(target)
	if filepath.Base(filepath.Dir(root)) == "profiles" {
		root = filepath.Dir(filepath.Dir(root))
	}
	temp, err := filepath.Abs(os.TempDir())
	if err != nil {
		return VerificationHome{}, errors.New("cannot create an isolated Hermes verification home")
	}
	path, err := os.MkdirTemp(temp, "aigw-hermes-verify-")
	if err != nil {
		return VerificationHome{}, errors.New("cannot create an isolated Hermes verification home")
	}
	home := VerificationHome{Path: path}
	fail := func(err error) (VerificationHome, error) {
		return VerificationHome{}, errors.Join(err, home.Remove())
	}
	if err := requireOutsideNativeRoots(path, root); err != nil {
		return fail(err)
	}
	if err := os.Mkdir(filepath.Join(path, "install-state"), 0o700); err != nil {
		return fail(errors.New("cannot create the install-state folder of the Hermes verification home"))
	}
	command, err := reportedRuntimeCommand(ctx, runner, program, path, verificationEnvironment(environment, home.Variables()))
	if err != nil {
		return fail(err)
	}
	if err := requireNamedInstallState(command.checkout); err != nil {
		return fail(err)
	}
	generation, venv, err := selectedGeneration(root, command.checkout)
	if err != nil {
		return fail(err)
	}
	copied := filepath.Join(path, "aigw-environment")
	if err := platform.CloneTree(ctx, generation, copied); err != nil {
		return fail(errors.Join(errors.New("cannot copy the dependency environment that Hermes selected; verification is not started"), ctx.Err()))
	}
	home.python, home.command = filepath.Join(copied, venv, "bin", "python"), command
	return home, nil
}

// requireOutsideNativeRoots refuses a home that lies inside the configured
// Hermes data root or the user's default one, read through their links.
func requireOutsideNativeRoots(home, root string) error {
	physicalHome, err := filepath.EvalSymlinks(home)
	if err != nil {
		return errors.New("cannot resolve the isolated Hermes verification home")
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return errors.New("cannot resolve the native Hermes home for verification")
	}
	for _, nativeRoot := range []string{root, filepath.Join(userHome, ".hermes")} {
		physicalRoot, err := filepath.EvalSymlinks(nativeRoot)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return errors.New("cannot resolve the native Hermes data root")
		}
		if relative, err := filepath.Rel(physicalRoot, physicalHome); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
			return errors.New("Hermes verification requires temporary storage outside its native data root")
		}
	}
	return nil
}
