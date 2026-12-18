package codex

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"aigw-cli/internal/adapter"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"

	"github.com/rogpeppe/go-internal/robustio"
)

var removeVerificationWorkspace = robustio.RemoveAll

// VerifyInvocation proves a native file-reading tool and exact-session recall
// with the selected projection in a disposable, operation-owned home, by
// running program, the one that Codex's declaration resolves to.
// explicitRoute is the provider/model that the check named, which its retry
// advice repeats.
func VerifyInvocation(ctx context.Context, runner process.VerificationRunner, cfg domain.Config, program string, clientRuntime domain.Runtime, explicitRoute string) (_ ExecutableIdentity, notices []*clientverification.Notice, result error) {
	binding := cfg.Clients[ID]
	if !binding.Enabled {
		return ExecutableIdentity{}, nil, fmt.Errorf("Codex adapter is disabled; run `aigw sync`")
	}
	if program == "" {
		return ExecutableIdentity{}, nil, adapter.ProgramNotFound(cfg, ID)
	}
	if len(binding.Targets) == 0 {
		return ExecutableIdentity{}, nil, fmt.Errorf("Codex configuration target is missing; run `aigw sync`")
	}
	if clientRuntime.UpstreamModel == "" {
		return ExecutableIdentity{}, nil, fmt.Errorf("Codex has no model name for %q", clientRuntime.Model)
	}
	targets := append([]string(nil), binding.Targets...)
	sort.Strings(targets)
	// The client runs on a copy of the first file. After Codex's own choice
	// in another file, that is the first file that shows the choice; a file
	// that still holds what AIGW last wrote is passed over.
	target := targets[0]
	err := showsSelection(cfg, clientRuntime, target)
	for _, candidate := range targets[1:] {
		if err == nil || !awaitsRecord(cfg, clientRuntime, target) {
			break
		}
		target = candidate
		err = showsSelection(cfg, clientRuntime, target)
	}
	if err != nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("Codex configuration target is not synchronized: %w; run `aigw sync`", err)
	}
	if runner == nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("Codex verification capture runner is unavailable")
	}
	workspace, err := os.MkdirTemp("", "aigw-codex-verification-")
	if err != nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("create Codex verification workspace: %w", err)
	}
	defer func() {
		if err := removeVerificationWorkspace(workspace); err != nil {
			result = errors.Join(result, fmt.Errorf("remove Codex verification workspace %s: %w", workspace, err))
		}
	}()
	isolated := filepath.Join(workspace, "home", "config.toml")
	if err := CopyProjection(target, isolated); err != nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("copy Codex verification files: %w", err)
	}
	identityCtx, cancel := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	identity, err := IdentifyExecutable(identityCtx, runner, program, filepath.Dir(isolated), filepath.Join(filepath.Dir(isolated), "tmp"))
	cancel()
	if err != nil {
		return ExecutableIdentity{}, nil, err
	}
	challenge := filepath.Join(workspace, "challenge.txt")
	value := make([]byte, 24)
	if _, err := rand.Read(value); err != nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("create Codex verification challenge: %w", err)
	}
	marker := hex.EncodeToString(value)
	if err := os.WriteFile(challenge, []byte(marker+"\n"), 0o600); err != nil {
		return ExecutableIdentity{}, nil, fmt.Errorf("write Codex verification challenge: %w", err)
	}
	session := ""
	for index, prompt := range []string{
		"Use a shell tool to read challenge.txt in the current directory. Reply with exactly its contents.",
		"Without reading files or using tools again, reply with exactly the contents of the file you read in the previous turn.",
	} {
		if index == 1 {
			if err := os.Remove(challenge); err != nil {
				return ExecutableIdentity{}, notices, fmt.Errorf("remove Codex verification challenge before recall: %w", err)
			}
		}
		outputPath := filepath.Join(workspace, "response.txt")
		plan, err := VerificationPlan(program, isolated, outputPath, clientRuntime, prompt, session)
		if err != nil {
			return ExecutableIdentity{}, notices, err
		}
		var turnNotices []*clientverification.Notice
		session, turnNotices, err = turn{plan: plan, outputPath: outputPath, session: session, marker: marker, route: explicitRoute, declared: declaration(clientRuntime)}.run(ctx, runner)
		// A turn that fails still reports what it already read from Codex: a
		// notice says that a line is not AIGW's to repair, which the reader
		// needs whether the answer passed or not.
		notices = clientverification.Collect(notices, turnNotices...)
		if err != nil {
			return ExecutableIdentity{}, notices, err
		}
	}
	return identity, notices, nil
}

// turn is one native turn of a Codex verification: its plan, the file the
// answer is written to, the session that it continues, the marker that the
// answer must carry, the route a failure's advice names, and what the
// adapter declared it wrote.
type turn struct {
	plan       process.Plan
	outputPath string
	session    string
	marker     string
	route      string
	declared   clientverification.Declaration
}

func (turn turn) run(ctx context.Context, runner process.VerificationRunner) (string, []*clientverification.Notice, error) {
	outputPath, sessionID, marker, declared := turn.outputPath, turn.session, turn.marker, turn.declared
	if err := os.Remove(outputPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", nil, fmt.Errorf("remove preceding Codex final response: %w", err)
	}
	var collected []*clientverification.Notice
	turnCtx, cancel := context.WithTimeout(ctx, clientverification.ProtocolTimeout)
	defer cancel()
	output, diagnostic, err := runner.RunCaptureStreams(turnCtx, turn.plan)
	// Item errors the event stream reports are notices or failures the reader
	// needs even when the answer itself is not accepted, the process having
	// exited nonzero included.
	eventNotices, eventFailure := nativeItemNotices(output, declared)
	collected = clientverification.Collect(collected, eventNotices...)
	if err != nil {
		decoder := json.NewDecoder(bytes.NewReader(output))
		for {
			var event nativeEvent
			if decoder.Decode(&event) != nil {
				break
			}
			if event.Type == "error" || event.Type == "turn.failed" {
				diagnostic = fmt.Appendf(diagnostic, "\n%s\n%s", event.Message, event.Error.Message)
			}
		}
		return "", collected, clientverification.Failure("Codex", ID, turn.route, diagnostic, err, nil)
	}
	if process.DiagnosticFailure(diagnostic) {
		notice, failure := clientverification.Diagnostic(declared, diagnostic)
		if failure != nil {
			return "", collected, failure
		}
		collected = clientverification.Collect(collected, notice)
	}
	if eventFailure != nil {
		return "", collected, eventFailure
	}
	finalMessage, err := clientverification.ReadBoundedFile(outputPath, finalResponseLimit)
	if err != nil {
		return "", collected, fmt.Errorf("read Codex final response: %w", err)
	}
	if strings.TrimSpace(string(finalMessage)) != marker {
		return "", collected, clientverification.Reported("Codex final response did not return the private verification challenge", finalMessage)
	}
	evidence, turnNotices, err := turnEvidence(output, sessionID, marker, declared)
	return evidence, clientverification.Collect(collected, turnNotices...), err
}

// nativeItemNotices classifies the error items of a native event stream.
func nativeItemNotices(output []byte, declared clientverification.Declaration) ([]*clientverification.Notice, error) {
	decoder := json.NewDecoder(bytes.NewReader(output))
	var notices []*clientverification.Notice
	for {
		var event nativeEvent
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			// A malformed stream is reported by the evidence check with the
			// answer's verdict; there is nothing to classify here.
			break
		}
		if event.Item.Type != "error" {
			continue
		}
		notice, failure := clientverification.Diagnostic(declared, []byte(event.Item.Message))
		if failure != nil {
			return notices, failure
		}
		notices = clientverification.Collect(notices, notice)
	}
	return notices, nil
}

// finalResponseLimit bounds the final response that verification reads: the
// challenge fits many times over, and a wrong answer of a few sentences stays
// whole for its report.
const finalResponseLimit = 2048

type nativeEvent struct {
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	Message  string `json:"message"`
	Error    struct {
		Message string `json:"message"`
	} `json:"error"`
	Item struct {
		Type     string `json:"type"`
		Message  string `json:"message"`
		Status   string `json:"status"`
		Command  string `json:"command"`
		Output   string `json:"aggregated_output"`
		Text     string `json:"text"`
		ExitCode *int   `json:"exit_code"`
	} `json:"item"`
}

func (event nativeEvent) challengeEvidence(marker, expectedSession string, declared clientverification.Declaration) (tool, message bool, notice *clientverification.Notice, err error) {
	switch event.Item.Type {
	case "error":
		notice, failure := clientverification.Diagnostic(declared, []byte(event.Item.Message))
		if failure != nil {
			return false, false, nil, failure
		}
		// A notice leaves the event evidence unqualified no further than an
		// ordinary event does: the answer's marker still decides.
		return false, false, notice, nil
	case "agent_message", "reasoning":
	default:
		if expectedSession != "" {
			return false, false, nil, fmt.Errorf("Codex continuation used a tool instead of recalling the previous turn")
		}
	}
	if event.Type != "item.completed" {
		return false, false, nil, nil
	}
	switch event.Item.Type {
	case "command_execution":
		return event.Item.Status == "completed" && event.Item.ExitCode != nil && *event.Item.ExitCode == 0 &&
			strings.Contains(event.Item.Command, "challenge.txt") && strings.TrimSpace(event.Item.Output) == marker, false, nil, nil
	case "agent_message":
		return false, strings.TrimSpace(event.Item.Text) == marker, nil, nil
	default:
		return false, false, nil, nil
	}
}

func turnEvidence(output []byte, expectedSession, marker string, declared clientverification.Declaration) (string, []*clientverification.Notice, error) {
	decoder := json.NewDecoder(bytes.NewReader(output))
	var session string
	var notices []*clientverification.Notice
	var finalMessage, completed bool
	toolPending := expectedSession == ""
	for {
		var event nativeEvent
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return "", notices, fmt.Errorf("Codex native event evidence is malformed")
		}
		if completed || session == "" && event.Type != "thread.started" {
			return "", notices, fmt.Errorf("Codex native evidence is outside its owned session or completed turn")
		}
		switch event.Type {
		case "thread.started":
			if session != "" || event.ThreadID == "" || expectedSession != "" && event.ThreadID != expectedSession {
				return "", notices, fmt.Errorf("Codex native session identity is missing or changed")
			}
			session = event.ThreadID
		case "item.started", "item.updated", "item.completed":
			tool, message, notice, err := event.challengeEvidence(marker, expectedSession, declared)
			if err != nil {
				return "", notices, err
			}
			notices = clientverification.Collect(notices, notice)
			if message && toolPending {
				return "", notices, fmt.Errorf("Codex native reply preceded its challenge tool read")
			}
			toolPending, finalMessage = toolPending && !tool, finalMessage || message
		case "turn.completed":
			completed = true
		case "error", "turn.failed":
			return "", notices, fmt.Errorf("Codex native turn failed; diagnostics suppressed")
		}
	}
	if !completed || !finalMessage || toolPending {
		return "", notices, fmt.Errorf("Codex native tool/continuation evidence is incomplete")
	}
	return session, notices, nil
}
