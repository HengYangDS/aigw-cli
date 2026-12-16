package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/creack/pty"
)

// TestMainProcess runs the program's entry point in a process of its own: the
// aigw command that TestMain installs, which runs main without the script
// harness's setup.
func TestMainProcess(t *testing.T) {
	setAIGWTestEnvironment(t)
	program, err := exec.LookPath("aigw")
	if err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(program, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("main subprocess: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "0.1.0-dev") {
		t.Fatalf("main subprocess output = %q, want version", output)
	}
}

func TestRunAIGWVersion(t *testing.T) {
	setAIGWTestEnvironment(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "0.1.0-dev") {
		t.Fatalf("run() stdout = %q, want version", stdout.String())
	}
}

func TestRunAIGWRendersCommandError(t *testing.T) {
	setAIGWTestEnvironment(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"not-a-command"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), `unknown command "not-a-command"`) {
		t.Fatalf("run() stdout = %q, want unknown-command diagnostic", stdout.String())
	}
}

func TestRunAIGWReportsInitializationFailure(t *testing.T) {
	setAIGWTestEnvironment(t)
	const canary = "private-token-fragment"
	t.Setenv("AIGW_SECRET_BACKEND", canary)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if strings.Contains(stderr.String(), canary) || !strings.Contains(stderr.String(), "AIGW") {
		t.Fatalf("run() stderr = %q, want safe initialization diagnostic", stderr.String())
	}
}

func TestRunCredentialFailureKeepsStandardOutputEmpty(t *testing.T) {
	setAIGWTestEnvironment(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"credential", "unsupported"}, &stdout, &stderr); code != 1 {
		t.Fatalf("credential exit code=%d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("credential failure contaminated token output: %s", &stdout)
	}
	if !strings.Contains(stderr.String(), "credential") || !strings.Contains(stderr.String(), "aigw sync") {
		t.Fatalf("credential failure lacks recovery guidance: %q", stderr.String())
	}
}

// The credential command refuses the stdout that run is given when it is a
// terminal, and only then: a buffer gets the command's own answer.
func TestRunRefusesACredentialReadOnTheGivenTerminal(t *testing.T) {
	setAIGWTestEnvironment(t)
	controller, terminalSide, err := pty.Open()
	if err != nil {
		t.Skip("no pseudo-terminal:", err)
	}
	t.Cleanup(func() { _ = terminalSide.Close(); _ = controller.Close() })
	for name, stdout := range map[string]interface {
		Write([]byte) (int, error)
	}{"terminal": terminalSide, "buffer": &bytes.Buffer{}} {
		var stderr bytes.Buffer
		if code := run([]string{"credential", "codex", "projection"}, stdout, &stderr); code != 1 {
			t.Fatalf("%s: exit code = %d", name, code)
		}
		if refused := strings.Contains(stderr.String(), "writes no Token to a terminal"); refused != (name == "terminal") {
			t.Fatalf("%s: refusal = %t, stderr = %q", name, refused, stderr.String())
		}
	}
}

func TestRunCredentialInitializationFailureRedactsInput(t *testing.T) {
	setAIGWTestEnvironment(t)
	const canary = "private-backend-input"
	t.Setenv("AIGW_SECRET_BACKEND", canary)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"credential", "codex", "projection"}, &stdout, &stderr); code != 1 {
		t.Fatalf("credential initialization exit code=%d", code)
	}
	if stdout.Len() != 0 || strings.Contains(stderr.String(), canary) || !strings.Contains(stderr.String(), "backend") {
		t.Fatalf("unsafe initialization result: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestNativeCredentialSubprocessRejectsForeignServiceBeforeInitialization(t *testing.T) {
	setAIGWTestEnvironment(t)
	t.Setenv("AIGW_SECRET_BACKEND", "must-not-be-initialized")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"__aigw-native-credential-read", "foreign-service", "team"}, &stdout, &stderr); code == 0 {
		t.Fatal("invalid credential subprocess invocation succeeded")
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("credential subprocess leaked application or credential diagnostics")
	}
}

func setAIGWTestEnvironment(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_DATA_HOME", home)
	t.Setenv("AIGW_SECRET_BACKEND", "env")
	t.Setenv("NO_COLOR", "1")
}
