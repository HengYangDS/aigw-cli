//go:build native_resource_acceptance

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/secret"
	"aigw-cli/tools/release/identity"
)

// resourceCaseClient tells a child of TestNativeVerificationResources which
// client's cases it runs. Each journey changes the process's working
// directory, so the cases of two clients cannot share a process; one child per
// client lets their deadline cases, which wait for the product's real 60 s
// deadline, run at the same time.
const resourceCaseClient = "AIGW_TEST_RESOURCE_CASE_CLIENT"

func TestNativeVerificationResources(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	version, err := identity.ReadProductVersion(root)
	if err != nil {
		t.Fatal(err)
	}
	program, _, _ := nativeReleaseCandidate(t, root, version)
	if client := os.Getenv(resourceCaseClient); client != "" {
		for _, mode := range []string{"success", "failure", "parent-exit", "interrupt", "deadline"} {
			t.Run(mode, func(t *testing.T) { runNativeResourceCase(t, program, client, mode) })
		}
		return
	}
	// The parent changes no working directory, so its subtests can run in
	// parallel; each starts the child that runs one client's cases.
	for _, client := range []string{hermes.ID, codex.ID} {
		t.Run(client, func(t *testing.T) {
			t.Parallel()
			output, err := runResourceCaseChild(t.Context(), root, program, client)
			if err != nil {
				t.Fatalf("resource cases of %s: %v\n%s", client, err, output)
			}
			t.Logf("resource cases of %s:\n%s", client, output)
		})
	}
}

func TestResourceCaseChildReportsAFailingCase(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	version, err := identity.ReadProductVersion(root)
	if err != nil {
		t.Fatal(err)
	}
	program, _, _ := nativeReleaseCandidate(t, root, version)
	// AIGW knows no such client, so the child's first case fails.
	output, err := runResourceCaseChild(t.Context(), root, program, "unknown-client")
	if err == nil || !bytes.Contains(output, []byte("--- FAIL: TestNativeVerificationResources/success")) {
		t.Fatalf("a failing child passed: %v\n%s", err, output)
	}
}

// runResourceCaseChild runs client's resource cases in a child of the test
// program with the candidate already built, and returns its output and a
// failure when the child did not pass.
func runResourceCaseChild(parent context.Context, root, program, client string) ([]byte, error) {
	selected, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, selectedFixtureHangBound+15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, selected, "-test.run=^TestNativeVerificationResources$", "-test.count=1",
		"-test.failfast", "-test.timeout="+selectedFixtureHangBound.String(), "-test.v")
	command.WaitDelay = 2 * time.Second
	command.Dir = filepath.Join(root, "tools", "release")
	command.Env = environmentWith(os.Environ(), map[string]string{
		resourceCaseClient:        client,
		"AIGW_ACCEPTANCE_RELEASE": filepath.Dir(filepath.Dir(program)),
	})
	output, err := command.CombinedOutput()
	switch {
	case ctx.Err() != nil:
		return output, ctx.Err()
	case err != nil:
		return output, err
	case !bytes.Contains(output, []byte("--- PASS: TestNativeVerificationResources (")):
		return output, errors.New("the child reported no pass")
	}
	return output, nil
}

func runNativeResourceCase(t *testing.T, program, client, mode string) {
	t.Helper()
	// check reaches a session through the endpoint and model depths.
	server := newNativeJourneyServer(t)
	journey := newNativeJourney(t, program, server.URL+"/v1", false)
	t.Cleanup(journey.uninstallAndRequireInstallationRemoved)
	journey.installClientFixture(client)
	if client == hermes.ID {
		hermesHome := filepath.Join(journey.root, "home", ".hermes")
		journey.setEnvironment("HERMES_HOME", hermesHome)
		if err := os.MkdirAll(filepath.Join(hermesHome, "profiles"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	temporary := filepath.Join(journey.root, "temporary")
	if err := os.Mkdir(temporary, 0o700); err != nil {
		t.Fatal(err)
	}
	journey.setEnvironment("TMPDIR", temporary)
	journey.setEnvironment(secret.EnvironmentKey("native-system-keyring-probe"), "native-resource-token")
	if err := os.WriteFile(journey.manifest, []byte(nativeResourceManifest(journey.firstProgramSchema, client, journey.endpoint)), 0o600); err != nil {
		t.Fatal(err)
	}
	journey.run("setup", "--from", journey.manifest)
	verifyNativeResourceCase(t, journey, temporary, client, mode)
}

// nativeResourceManifest is the resource journey's team file for client in
// schema, the schema of the program that applies it.
func nativeResourceManifest(schema int, client, endpoint string) string {
	protocol, capabilities := "chat", `["text"]`
	if client == codex.ID {
		protocol, capabilities = "responses", "[]"
	}
	return fmt.Sprintf(`version = %[5]d

[[providers]]
id = "native-system-keyring-probe"
label = "Native Resource Probe"
endpoints = {%[2]s = %[4]q}

[[providers.models]]
id = "native-resource-model"
family = "native-resource-model"
label = "Native Resource Route"
protocols = {%[2]s = %[3]s}

[[families]]
id = "native-resource-model"
label = "Native Resource Model"

[recommendations.%[1]s]
primary = {model = "native-system-keyring-probe/native-resource-model"}
`, client, protocol, capabilities, endpoint, schema)
}

func TestVerificationResourceCleanupStopsOwnedFixture(t *testing.T) {
	control := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(executable)
	command.Env = environmentWith(os.Environ(), map[string]string{
		"AIGW_TEST_RESOURCE_ROLE":    "child",
		"AIGW_TEST_RESOURCE_CONTROL": control,
	})
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	completed := make(chan error, 1)
	go func() { completed <- command.Wait() }()
	t.Cleanup(func() { _ = command.Process.Kill() })
	if err := awaitVerificationFile(filepath.Join(control, "child.json")); err != nil {
		t.Fatal(err)
	}
	t.Run("owned assertion cleanup", func(t *testing.T) {
		alive := observeVerificationProcess(t, command.Process.Pid, control, "child")
		if !alive() {
			t.Fatal("owned fixture did not reach the assertion boundary")
		}
	})
	select {
	case err := <-completed:
		// Reclamation terminates the fixture, so Wait may only report its exit status.
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatalf("owned fixture wait failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("native process observation did not reclaim its owned fixture")
	}
}

// verificationResourceFile is the state of one entry of a protected tree: its
// mode, a regular file's digest and modification time, and a link's own
// target and time, which the inventory records without following the link.
type verificationResourceFile struct {
	Mode   fs.FileMode
	Digest [sha256.Size]byte
	Mtime  time.Time
	Link   string
}

func verificationInventory(t *testing.T, root string) map[string]verificationResourceFile {
	t.Helper()
	files := make(map[string]verificationResourceFile)
	physicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == filepath.Join(root, "control") {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		file := verificationResourceFile{Mode: info.Mode()}
		switch {
		case info.Mode().IsRegular():
			file.Digest = sha256.Sum256(readFile(t, path))
			file.Mtime = info.ModTime()
		case info.Mode()&os.ModeSymlink != 0:
			// A link that left the root would hide what it reaches from the
			// inventory, so the inventory refuses it.
			reached, err := filepath.EvalSymlinks(path)
			if err != nil {
				return err
			}
			if relative, err := filepath.Rel(physicalRoot, reached); err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
				return fmt.Errorf("resource fixture contains a link out of its root: %s", path)
			}
			if file.Link, err = os.Readlink(path); err != nil {
				return err
			}
			file.Mtime = info.ModTime()
		}
		files[name] = file
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func verifyNativeResourceCase(t *testing.T, journey *journeyFixture, temporary, client, mode string) {
	t.Helper()
	control := filepath.Join(journey.root, "control")
	if err := os.Mkdir(control, 0o700); err != nil {
		t.Fatal(err)
	}
	environment := environmentWith(journey.environment, map[string]string{
		"AIGW_TEST_RESOURCE_CONTROL": control,
		"AIGW_TEST_RESOURCE_CASE":    mode,
	})
	unrelatedAlive := startVerificationSentinel(t, environment, control)
	beforeHome := verificationInventory(t, journey.root)
	beforeTemporary := verificationInventory(t, temporary)
	beforeProgram := sha256.Sum256(readFile(t, journey.binary))
	ctx, cancel := context.WithTimeout(t.Context(), 70*time.Second)
	command := exec.CommandContext(ctx, journey.binary, "check", client, "--depth", "client")
	// check reads the provider's Token before it starts a session; the
	// fixture's own processes still run without it, as environmentWith
	// leaves them.
	command.Env = environmentWith(environment, map[string]string{secret.EnvironmentKey("native-system-keyring-probe"): "native-resource-token"})
	command.Dir = journey.root
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	started := time.Now()
	if err := command.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	completed := make(chan struct{})
	var runErr error
	go func() { runErr = command.Wait(); close(completed) }()
	defer func() {
		finishVerificationCommand(t, command, completed)
		cancel()
	}()
	if err := awaitVerificationFile(filepath.Join(control, "parent.json")); err != nil {
		finishVerificationCommand(t, command, completed)
		t.Fatalf("public verification did not invoke controlled client: %v\n%s\n%s", err, &stdout, &stderr)
	}
	var parent, child verificationResourceProcess
	for name, target := range map[string]*verificationResourceProcess{"parent": &parent, "child": &child} {
		if err := json.Unmarshal(readFile(t, filepath.Join(control, name+".json")), target); err != nil {
			t.Fatal(err)
		}
	}
	parentAlive := observeVerificationProcess(t, parent.PID, control, "parent")
	childAlive := observeVerificationProcess(t, child.PID, control, "child")
	if !parentAlive() || !childAlive() || !unrelatedAlive() || parent.Home == "" || child.Home != parent.Home {
		t.Fatal("resource fixture did not establish live owned and unrelated processes")
	}
	if err := os.WriteFile(filepath.Join(control, "release"), []byte("release"), 0o600); err != nil {
		t.Fatal(err)
	}
	if mode == "interrupt" {
		if err := command.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
	}
	<-completed
	requireVerificationOutcome(t, mode, runErr, ctx, started, &stdout, &stderr)
	requireVerificationProcessesReclaimed(t, parentAlive, childAlive, unrelatedAlive)
	if _, err := os.Lstat(parent.Home); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("verification home remains: %s: %v", parent.Home, err)
	}
	if !reflect.DeepEqual(beforeHome, verificationInventory(t, journey.root)) ||
		!reflect.DeepEqual(beforeTemporary, verificationInventory(t, temporary)) ||
		beforeProgram != sha256.Sum256(readFile(t, journey.binary)) || stderr.Len() != 0 {
		t.Fatalf("verification changed protected inventory or emitted stderr: %s", &stderr)
	}
	t.Logf("case=%s candidate_sha256=%x owned_parent=%d owned_child=%d elapsed=%s resource_inventory=unchanged", mode, beforeProgram, parent.PID, child.PID, time.Since(started))
}

func finishVerificationCommand(t *testing.T, command *exec.Cmd, completed <-chan struct{}) {
	t.Helper()
	select {
	case <-completed:
		return
	default:
	}
	_ = command.Process.Signal(syscall.SIGTERM)
	select {
	case <-completed:
	case <-time.After(5 * time.Second):
		_ = command.Process.Kill()
		<-completed
		t.Error("resource fixture required forced owned-command cleanup")
	}
}

func requireVerificationOutcome(t *testing.T, mode string, runErr error, ctx context.Context, started time.Time, stdout, stderr *bytes.Buffer) {
	t.Helper()
	var exit *exec.ExitError
	if mode == "success" && runErr != nil || mode != "success" && (!errors.As(runErr, &exit) || exit.ExitCode() != 1) {
		t.Fatalf("public %s exit: %v\n%s\n%s", mode, runErr, stdout, stderr)
	}
	if ctx.Err() != nil || mode == "deadline" && time.Since(started) < 59*time.Second {
		t.Fatal("outer cancellation substituted for the product's actual deadline")
	}
}

func startVerificationSentinel(t *testing.T, environment []string, control string) func() bool {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(executable)
	command.Env = environmentWith(environment, map[string]string{"AIGW_TEST_RESOURCE_ROLE": "unrelated"})
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill(); _ = command.Wait() })
	if err := awaitVerificationFile(filepath.Join(control, "unrelated.json")); err != nil {
		t.Fatal(err)
	}
	return observeVerificationProcess(t, command.Process.Pid, control, "unrelated")
}

func requireVerificationProcessesReclaimed(t *testing.T, parent, child, unrelated func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for (parent() || child()) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if parent() || child() || !unrelated() {
		t.Fatal("public verification left an owned process or stopped the unrelated process")
	}
}
