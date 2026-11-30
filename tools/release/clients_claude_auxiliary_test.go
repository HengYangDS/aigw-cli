//go:build client_acceptance

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"aigw-cli/internal/adapter/claude"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"

	"github.com/creack/pty"
)

// auxiliaryModelID is the upstream ID of the auxiliary model that the shipped
// team file gives client's selection, empty when it gives none.
func (p nativeClientJourneyPlan) auxiliaryModelID(t *testing.T, client string, selected domain.ModelRef, protocol domain.EndpointProtocol) string {
	t.Helper()
	runtime, err := p.manifest.ResolveModelProtocol(client, selected, protocol)
	if err != nil {
		t.Fatal(err)
	}
	return runtime.Auxiliary.ID
}

// runClaudeAuxiliaryModel runs the installed Claude Code interactively,
// through a pseudo-terminal, with AIGW's projected settings, for one turn.
// Claude Code names its title request, which declares no tools, with the
// auxiliary model that AIGW projects, and the turn, which declares its tools,
// with the selected model. Only an interactive session sends the title
// request, so the client-depth check, which runs Claude Code in print mode,
// cannot show it.
func (p nativeClientJourneyPlan) runClaudeAuxiliaryModel(t *testing.T) {
	t.Helper()
	executable, err := requiredClientInput("AIGW_ACCEPTANCE_CLAUDE", false)
	if err != nil {
		t.Fatal(err)
	}
	selection := p.manifest.Recommendations[claude.ID].Primary
	route := p.manifest.Models[selection.Model]
	protocol := selection.Protocol
	if protocol == "" {
		spec, _ := clients.Admission().Spec(claude.ID)
		protocol = spec.EndpointProtocols[0]
	}
	auxiliary := p.auxiliaryModelID(t, claude.ID, selection.Model, protocol)
	if auxiliary == "" {
		t.Fatalf("the team file gives Claude Code's recommendation %s no auxiliary model", selection.Model)
	}
	const token = "native-claude-auxiliary-token"
	var completions atomic.Int64
	// The turn's effort is not this journey's subject: Claude Code 2.1.332
	// sent `medium` in an interactive session whose settings name `high`;
	// the client-depth check, which runs it in print mode with the same
	// settings, is held to `high` by the lifecycle journey.
	models := newClientModels(protocol, clientResponseHandler(protocol, map[string]*atomic.Int64{route.ID: &completions}, token, ""), auxiliary, token)
	server := httptest.NewServer(models)
	t.Cleanup(server.Close)
	journey := newNativeJourney(t, p.candidate, server.URL+"/v1", false)
	if err := journey.prepareNativeClient(claude.ID, executable, p.team); err != nil {
		t.Fatal(err)
	}
	journey.setEnvironment(secret.EnvironmentKey(route.Provider), token)
	journey.run("setup", "--from", journey.manifest)
	journey.enableNativeClient(claude.ID, executable)
	journey.requireClaudeAuxiliaryModel(auxiliary)
	// Claude Code reads the CLAUDE.md files of every directory above its own
	// and asks before it follows their imports. A developer's TMPDIR can lie
	// below a home that holds them, so the session runs in a directory of its
	// own under /tmp, whose ancestors hold none.
	workspace, err := os.MkdirTemp("/tmp", "aigw-claude-session-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(workspace) })
	journey.trustClaudeWorkspace(workspace)
	version := strings.TrimSpace(string(journey.runWith(executable, "--version")))
	journey.runClaudeTurn(executable, workspace, &completions, models, auxiliary)
	requests := models.Requests()
	t.Logf("Claude Code %s sent %v", version, requests)
	if !slices.ContainsFunc(requests, func(request clientModelRequest) bool { return request.Tools == 0 && request.Model == auxiliary }) {
		t.Fatalf("Claude Code %s sent no request without tools on the auxiliary model %s: %v", version, auxiliary, requests)
	}
	if !slices.ContainsFunc(requests, func(request clientModelRequest) bool { return request.Tools > 0 && request.Model == route.ID }) {
		t.Fatalf("Claude Code %s sent no turn on the selected model %s: %v", version, route.ID, requests)
	}
}

// trustClaudeWorkspace records in the journey's own Claude Code state that its
// first run is over and that workspace is trusted, which an interactive
// session otherwise asks before its first turn.
func (j *journeyFixture) trustClaudeWorkspace(workspace string) {
	j.testing.Helper()
	projects := map[string]any{workspace: map[string]bool{"hasTrustDialogAccepted": true}}
	if resolved, err := filepath.EvalSymlinks(workspace); err == nil {
		projects[resolved] = map[string]bool{"hasTrustDialogAccepted": true}
	}
	state, err := json.Marshal(map[string]any{"hasCompletedOnboarding": true, "projects": projects})
	if err != nil {
		j.testing.Fatal(err)
	}
	path := filepath.Join(environmentValues(j.environment)["CLAUDE_CONFIG_DIR"], ".claude.json")
	if err := os.WriteFile(path, state, 0o600); err != nil {
		j.testing.Fatal(err)
	}
}

// terminalControl matches the terminal's control sequences, which the
// diagnosis of a failed session leaves out.
var terminalControl = regexp.MustCompile(`\x1b(\[[0-9;?]*[\x20-\x2f]*[\x40-\x7e]|\][^\x07]*\x07|[()][0-9A-Za-z])`)

// runClaudeTurn starts Claude Code in workspace with one prompt, in a
// pseudo-terminal of the journey's environment, waits until the turn has
// streamed and a request has named the auxiliary model, and then ends the
// session. The automatic update, which would replace the program under test,
// stays off.
func (j *journeyFixture) runClaudeTurn(executable, workspace string, completions *atomic.Int64, models *clientModels, auxiliary string) {
	j.testing.Helper()
	ctx, cancel := context.WithTimeout(j.testing.Context(), 2*clientverification.ProtocolTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "Reply with ok.")
	command.Dir = workspace
	// environmentWith would drop the journey's Token, which AIGW's credential
	// helper reads from the environment.
	command.Env = append(environmentWithout(j.environment, "DISABLE_AUTOUPDATER", "TERM"), "DISABLE_AUTOUPDATER=1", "TERM=xterm-256color")
	terminal, err := pty.StartWithSize(command, &pty.Winsize{Rows: 40, Cols: 120})
	if err != nil {
		j.testing.Fatal(err)
	}
	defer func() { _ = terminal.Close() }()
	var screen bytes.Buffer
	var screenMu sync.Mutex
	go func() {
		chunk := make([]byte, 4096)
		for {
			n, err := terminal.Read(chunk)
			screenMu.Lock()
			screen.Write(chunk[:n])
			screenMu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()
	served := func() bool {
		return completions.Load() > 0 && slices.ContainsFunc(models.Requests(), func(request clientModelRequest) bool { return request.Model == auxiliary })
	}
	for !served() {
		select {
		case err := <-exited:
			j.testing.Fatalf("Claude Code ended before its turn and its title request: %v\n%s", err, lastScreen(&screen, &screenMu))
		case <-ctx.Done():
			j.testing.Fatalf("Claude Code sent %v before %s\n%s", models.Requests(), ctx.Err(), lastScreen(&screen, &screenMu))
		case <-time.After(200 * time.Millisecond):
		}
	}
	if _, err := terminal.Write([]byte("/exit\r")); err != nil {
		j.testing.Fatal(err)
	}
	select {
	case err := <-exited:
		if err != nil {
			j.testing.Logf("Claude Code ended after /exit with %v", err)
		}
	case <-time.After(15 * time.Second):
		cancel()
		j.testing.Logf("Claude Code did not end within 15 s of /exit and was stopped: %v", <-exited)
	}
}

// lastScreen is the end of what the session printed, without control
// sequences.
func lastScreen(screen *bytes.Buffer, screenMu *sync.Mutex) string {
	screenMu.Lock()
	defer screenMu.Unlock()
	text := terminalControl.ReplaceAllString(screen.String(), "")
	if len(text) > 2000 {
		text = text[len(text)-2000:]
	}
	return text
}
