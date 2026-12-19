package main

import (
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/adapter/hermes"
	"aigw-cli/internal/adapter/hermes/hermestest"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform"
	"aigw-cli/internal/platform/process"
	"aigw-cli/internal/secret"

	"aigw-cli/internal/store"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func runInstalledClientFixture(executable string, args []string) (bool, int) {
	if role := os.Getenv("AIGW_TEST_RESOURCE_ROLE"); role != "" {
		return true, runVerificationResourceRole(role)
	}
	client := filepath.Base(executable)
	// The installed Hermes fixture runs Hermes only on an interpreter inside the
	// verification home, HERMES_HOME of every probe, behind the bootstrap that
	// its launcher reported; the launcher itself answers its start-up command
	// and refuses the rest. A probe that ran anywhere else, the operator's own
	// generation included, fails.
	checkout, home := os.Getenv(hermesCheckoutVariable), os.Getenv("HERMES_HOME")
	switch {
	case client == "python":
		probe, ok := hermestest.ProbeArguments(args, checkout)
		if !ok || home == "" || !strings.HasPrefix(executable, home+string(filepath.Separator)) {
			return true, 2
		}
		client, args = hermes.ID, probe
	case client == hermes.ID && hermestest.IsRuntimeQuery(args):
		_, _ = os.Stdout.Write(hermestest.RuntimeCommand(checkout))
		return true, 0
	case client == hermes.ID:
		return true, 2
	}
	if client == hermes.ID {
		if slices.Equal(args, []string{"--version"}) {
			_, _ = fmt.Fprintln(os.Stdout, "hermes 0.0.0-resource-fixture")
			return true, 0
		}
		return true, runVerificationResourceClient(os.Getenv("HERMES_HOME"), func() int {
			_, _ = fmt.Fprintln(os.Stdout, "AIGW_OK")
			return 0
		})
	}
	if client == claude.ID {
		if index := slices.Index(args, "--output-format"); index >= 0 && index+1 < len(args) && args[index+1] == "stream-json" {
			_, _ = fmt.Fprintln(os.Stdout, `{"type":"result","is_error":false,"result":"AIGW_OK"}`)
			return true, 0
		}
		_, _ = fmt.Fprintln(os.Stdout, "AIGW_OK")
		return true, 0
	}
	if client != codex.ID {
		return false, 0
	}
	if slices.Equal(args, []string{"--version"}) {
		_, _ = fmt.Fprintln(os.Stdout, "codex-cli 0.0.0-fixture")
		return true, 0
	}
	for index, argument := range args {
		if argument == "--output-last-message" && index+1 < len(args) {
			if slices.Contains(args, "--json") {
				return true, runCodexVerificationTurn(args, args[index+1])
			}
			if err := os.WriteFile(args[index+1], []byte("AIGW_OK\n"), 0o600); err != nil {
				return true, 3
			}
			return true, 0
		}
	}
	return true, 2
}

// runCodexVerificationTurn answers one Codex turn. A resource case carries the
// owned process tree in the first turn; recall keeps its normal answer.
func runCodexVerificationTurn(args []string, outputPath string) int {
	answer := func() int { return runCodexVerificationFixture(args, outputPath) }
	if os.Getenv("AIGW_TEST_RESOURCE_CASE") == "" || slices.Contains(args, "resume") {
		return answer()
	}
	return runVerificationResourceClient(os.Getenv("CODEX_HOME"), answer)
}

func runCodexVerificationFixture(args []string, outputPath string) int {
	var state struct {
		Session string `json:"session"`
		Marker  string `json:"marker"`
	}
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		return 3
	}
	statePath := filepath.Join(home, "fixture-session.json")
	challengePath := filepath.Join(filepath.Dir(outputPath), "challenge.txt")
	resume := slices.Contains(args, "resume")
	switch {
	case resume:
		data, err := os.ReadFile(statePath)
		if err != nil || json.Unmarshal(data, &state) != nil || len(args) < 2 || args[len(args)-2] != state.Session || state.Marker == "" {
			return 3
		}
		if _, err := os.Stat(challengePath); !os.IsNotExist(err) {
			return 3
		}
	default:
		challenge, err := os.ReadFile(challengePath)
		if err != nil {
			return 3
		}
		state.Session = "00000000-0000-4000-8000-000000000001"
		state.Marker = strings.TrimSpace(string(challenge))
		data, err := json.Marshal(state)
		if err != nil || os.WriteFile(statePath, data, 0o600) != nil {
			return 3
		}
	}
	if err := os.WriteFile(outputPath, []byte(state.Marker+"\n"), 0o600); err != nil {
		return 3
	}
	events := fmt.Appendf(nil, "{\"type\":\"thread.started\",\"thread_id\":%q}\n", state.Session)
	if !resume {
		events = fmt.Appendf(events, "{\"type\":\"item.completed\",\"item\":{\"type\":\"command_execution\",\"status\":\"completed\",\"command\":\"cat challenge.txt\",\"exit_code\":0,\"aggregated_output\":%q}}\n", state.Marker+"\n")
	}
	events = fmt.Appendf(events, "{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":%q}}\n{\"type\":\"turn.completed\"}\n", state.Marker)
	if _, err := os.Stdout.Write(events); err != nil {
		return 3
	}
	return 0
}

func TestCodexFixtureWritesItsFinalResponse(t *testing.T) {
	fixture := &journeyFixture{testing: t, clientBin: t.TempDir()}
	fixture.installClientFixture(codex.ID)
	executable := filepath.Join(fixture.clientBin, codex.ID)
	if version, err := exec.Command(executable, "--version").Output(); err != nil || !strings.Contains(string(version), "codex-cli") {
		t.Fatalf("Codex fixture version = %q, %v", version, err)
	}
	response := filepath.Join(t.TempDir(), "response.txt")
	if output, err := exec.Command(executable, "exec", "--output-last-message", response).Output(); err != nil || len(output) != 0 {
		t.Fatalf("Codex fixture output = %q, %v", output, err)
	}
	if got := strings.TrimSpace(string(readFile(t, response))); got != "AIGW_OK" {
		t.Fatalf("Codex fixture final response = %q", got)
	}
}

func (j *journeyFixture) requireExternalCredentialClient(client, executable, account string, completed func() int64) {
	j.testing.Helper()
	count := completed()
	program, err := os.Executable()
	if err != nil {
		j.testing.Fatal(err)
	}
	helper := filepath.Join(j.root, "credential helper")
	if err := os.WriteFile(helper, readFile(j.testing, program), 0o700); err != nil {
		j.testing.Fatal(err)
	}
	configStore := store.NewStore(j.config, clients.Admission())
	cfg, err := configStore.Load()
	if err != nil {
		j.testing.Fatal(err)
	}
	adapter := cfg.Clients[client]
	adapter.CredentialCommand = helper
	cfg.Clients[client] = adapter
	if err := configStore.Save(cfg); err != nil {
		j.testing.Fatal(err)
	}
	selected, err := cfg.ResolveRuntime(client, domain.ModelRef{})
	if err != nil {
		j.testing.Fatal(err)
	}
	j.environment = environmentWithout(j.environment, secret.EnvironmentKey(account))
	j.setEnvironment("AIGW_TEST_EXTERNAL_CREDENTIAL", "1")
	j.setEnvironment("AIGW_TEST_EXTERNAL_CLIENT", client)
	j.setEnvironment("AIGW_TEST_EXTERNAL_FINGERPRINT", selected.CredentialProjectionFingerprint(client))
	before := readFile(j.testing, j.config)
	j.run("sync", "--dry-run", "--json")
	if !bytes.Equal(before, readFile(j.testing, j.config)) {
		j.testing.Fatal("external helper dry-run changed host configuration")
	}
	j.run("sync")
	j.run("check", "--json")
	j.run("check", client, "--depth", "client")
	j.run("client", "disable", client)
	j.run("sync")
	args := []string{"client", "enable", client, "--program", executable}
	if client == codex.ID {
		args = append(args, "--target", filepath.Join(j.root, "home", ".codex", "config.toml"))
	}
	j.run(args...)
	j.run("sync")
	j.run("check", client, "--depth", "client")
	retained, err := configStore.Load()
	if err != nil || retained.Clients[client].CredentialCommand != helper {
		j.testing.Fatalf("native lifecycle discarded explicit helper: %v", err)
	}
	if completed() < count+2 {
		j.testing.Fatal("external helper did not authenticate both real-client invocations")
	}
}

func (j *journeyFixture) credentialEntrypoint() string {
	j.testing.Helper()
	paths, err := platform.PathsFor(runtime.GOOS, environmentValues(j.environment))
	if err != nil {
		j.testing.Fatal(err)
	}
	path, err := versionedReaderPath(paths.Data, j.binary, paths.InstallName)
	if err != nil {
		j.testing.Fatal(err)
	}
	return path
}

func (j *journeyFixture) requireClaudeCredential(want string) {
	j.testing.Helper()
	j.requireCredential(j.retainedCredential(claude.ID), want)
}

func (j *journeyFixture) requireCredential(plan process.Plan, want string) {
	j.testing.Helper()
	ctx, cancel := context.WithTimeout(j.testing.Context(), 10*time.Second)
	defer cancel()
	stdout, stderr, err := (process.Runner{}).RunCaptureStreams(ctx, plan)
	sensitive := append(slices.Clone(j.sensitiveInputs), want)
	if len(stderr) != 0 {
		j.testing.Logf("retained credential stderr:\n%s", domain.Redact(string(stderr), sensitive...))
	}
	if process.DiagnosticFailure(stderr) {
		err = errors.Join(err, fmt.Errorf("retained credential diagnostics prevent qualification"))
	}
	if err != nil {
		j.testing.Fatalf("execute retained credential command: %v\nstderr:\n%s", err,
			domain.Redact(string(stderr), sensitive...))
	}
	if strings.TrimSpace(string(stdout)) != want {
		j.testing.Fatal("retained credential command returned unexpected content")
	}
}

// requireCredentialBackend reads the credential backend from status and the
// local check, which the baseline and the candidate both report in this shape.
func (j *journeyFixture) requireCredentialBackend(token string, want secret.BackendSelection) {
	j.testing.Helper()
	for _, command := range [][]string{{"status", "--json"}, {"check", "--depth", "local", "--json"}} {
		output := j.run(command...)
		if bytes.Contains(output, []byte(token)) {
			j.testing.Fatalf("%s disclosed the credential", strings.Join(command, " "))
		}
		var result struct {
			CredentialBackend secret.BackendSelection `json:"credential_backend"`
		}
		if err := json.Unmarshal(output, &result); err != nil {
			j.testing.Fatalf("decode %s: %v", strings.Join(command, " "), err)
		}
		if result.CredentialBackend != want {
			j.testing.Fatalf("%s credential backend = %#v, want %#v", strings.Join(command, " "), result.CredentialBackend, want)
		}
	}
}

func runNativeEphemeralCredentials(t *testing.T, artifact string) {
	t.Helper()
	const token = "native-ephemeral-token"
	requests := 0
	endpoint := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests++
		if request.Header.Get("X-Api-Key") != token {
			response.WriteHeader(http.StatusUnauthorized)
			return
		}
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(http.StatusOK)
		_, _ = response.Write([]byte(`{"data":[]}`))
	}))
	t.Cleanup(endpoint.Close)
	journey := newNativeJourney(t, artifact, endpoint.URL, false)
	journey.run("setup", "--from", journey.manifest)
	before := readFile(t, journey.config)
	model := journey.modelName(probeModel)
	output := journey.runWithInput(journey.binary, token+"\r\n", "check", "claude", "--model", model, "--token-stdin", "--depth", "endpoint", "--json")
	var result struct {
		Clients []struct {
			Model string `json:"model"`
			Depth string `json:"depth"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(output, &result); err != nil || len(result.Clients) != 1 || result.Clients[0].Model != model ||
		result.Clients[0].Depth != "endpoint" || bytes.Contains(output, []byte(token)) {
		t.Fatalf("endpoint result lost its evidence or secret boundary: %v", err)
	}
	if requests != 1 || !bytes.Equal(before, readFile(t, journey.config)) {
		t.Fatalf("ephemeral endpoint requests=%d or configuration changed", requests)
	}
	journey.requireNoClaudeProjection()
	journey.uninstallAndRequireInstallationRemoved()
}

func requiredClientInput(key string, directory bool) (string, error) {
	path := os.Getenv(key)
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("%s requires an explicit absolute path", key)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}
	if info.IsDir() != directory || (!directory && !info.Mode().IsRegular()) {
		return "", fmt.Errorf("%s has the wrong input kind", key)
	}
	return path, nil
}

func TestRetainedCredentialFailurePreservesSafeDiagnostics(t *testing.T) {
	const token = "credential-diagnostic-token"
	const marker = "credential-reader-rejected"
	if os.Getenv("AIGW_TEST_CREDENTIAL_DIAGNOSTIC") == "child" {
		if os.Getenv("AIGW_TEST_CREDENTIAL_DIAGNOSTIC_SOURCE") == "reader" {
			_, _ = fmt.Fprintln(os.Stderr, marker, token)
			os.Exit(23)
		}
		program, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		journey := &journeyFixture{testing: t, sensitiveInputs: []string{token}}
		journey.requireCredential(process.Plan{
			Executable: program,
			Args:       []string{"-test.run=^TestRetainedCredentialFailurePreservesSafeDiagnostics$"},
			Env:        append(os.Environ(), "AIGW_TEST_CREDENTIAL_DIAGNOSTIC_SOURCE=reader"),
		}, token)
		return
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := (process.Runner{}).RunCaptureStreams(t.Context(), process.Plan{
		Executable: program,
		Args:       []string{"-test.run=^TestRetainedCredentialFailurePreservesSafeDiagnostics$"},
		Env:        append(os.Environ(), "AIGW_TEST_CREDENTIAL_DIAGNOSTIC=child"),
	})
	if _, failed := errors.AsType[*exec.ExitError](err); !failed {
		t.Fatalf("failing credential fixture did not fail: %v", err)
	}
	diagnostic := string(stdout) + string(stderr)
	if !strings.Contains(diagnostic, marker) || strings.Contains(diagnostic, token) {
		t.Fatalf("credential failure lost its safe cause or leaked its Token: %q", diagnostic)
	}
}

func TestJourneyQualifiesRedactedChildDiagnostics(t *testing.T) {
	const secret = "synthetic-diagnostic-value"
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	switch mode := os.Getenv("AIGW_TEST_JOURNEY_DIAGNOSTIC"); mode {
	case "writer":
		_, _ = fmt.Fprintln(os.Stdout, secret)
		_, _ = fmt.Fprintln(os.Stderr, os.Getenv("AIGW_TEST_JOURNEY_MARKER"), secret)
		os.Exit(0)
	case "journey", "retained":
		journey := &journeyFixture{testing: t, sensitiveInputs: []string{secret}, environment: append(os.Environ(), "AIGW_TEST_JOURNEY_DIAGNOSTIC=writer")}
		args := []string{"-test.run=^TestJourneyQualifiesRedactedChildDiagnostics$"}
		if mode == "retained" {
			journey.sensitiveInputs = nil
			journey.requireCredential(process.Plan{Executable: program, Args: args, Env: journey.environment}, secret)
		} else {
			journey.runWith(program, args...)
		}
		return
	}
	for _, test := range []struct {
		name   string
		mode   string
		marker string
		fails  bool
	}{
		{name: "progress", mode: "journey", marker: "Working: successful-child-canary"},
		{name: "warning", mode: "journey", marker: "Warning: successful-child-canary", fails: true},
		{name: "retained-progress", mode: "retained", marker: "Working: successful-child-canary"},
		{name: "retained-warning", mode: "retained", marker: "Warning: successful-child-canary", fails: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, err := (process.Runner{}).RunCaptureStreams(t.Context(), process.Plan{
				Executable: program, Args: []string{"-test.run=^TestJourneyQualifiesRedactedChildDiagnostics$", "-test.v"},
				Env: append(os.Environ(), "AIGW_TEST_JOURNEY_DIAGNOSTIC="+test.mode, "AIGW_TEST_JOURNEY_MARKER="+test.marker),
			})
			_, failed := errors.AsType[*exec.ExitError](err)
			if failed != test.fails || (err != nil && !failed) || !bytes.Contains(stdout, []byte(test.marker+" [REDACTED]")) || bytes.Contains(stdout, []byte(secret)) || len(stderr) != 0 {
				t.Fatal("journey diagnostic lost qualification or safe redacted evidence")
			}
		})
	}
}
