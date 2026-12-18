package codex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/platform/process"
)

// A turn that fails must not lose what it had already read: the notices it
// collected come back with the error, so the check still shows the client's
// own lines under --verbose.
func TestCodexNativeEvidenceKeepsItsNoticesWhenItFails(t *testing.T) {
	_, selected := configuredCodexVerification(t, filepath.Join(t.TempDir(), "config.toml"))
	item := fmt.Sprintf("{\"type\":\"item.completed\",\"item\":{\"id\":\"item_0\",\"type\":\"error\",\"message\":%q}}",
		"Native capability failed "+codexPrivate)
	for name, test := range map[string]struct{ events, want string }{
		"turn failed":         {strings.Join([]string{codexSession, item, `{"type":"turn.failed","error":{"message":"stream closed"}}`}, "\n"), "turn failed"},
		"evidence incomplete": {strings.Join([]string{codexSession, item}, "\n"), "evidence is incomplete"},
	} {
		t.Run(name, func(t *testing.T) {
			_, notices, err := turnEvidence([]byte(test.events), "", "challenge", declaration(selected))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
			if len(notices) != 1 || strings.Contains(notices[0].Message(), codexPrivate) {
				t.Fatalf("a failed turn dropped its notice: %v", notices)
			}
		})
	}
}

// nativeNoticeRunner answers one turn with a fixed event stream and writes the
// final response file only when response is not nil.
type nativeNoticeRunner struct {
	output   []byte
	response []byte
}

func (runner nativeNoticeRunner) RunCapture(context.Context, process.Plan) ([]byte, error) {
	return runner.output, nil
}

func (runner nativeNoticeRunner) RunCaptureStreams(_ context.Context, plan process.Plan) ([]byte, []byte, error) {
	if runner.response != nil {
		if err := os.WriteFile(finalMessagePath(plan.Args), runner.response, 0o600); err != nil {
			return nil, nil, err
		}
	}
	return runner.output, nil, nil
}

// An error item in the event stream is classified before the final response
// is checked: an owned one fails the turn under its own name, and a notice is
// returned beside a missing or wrong response.
func TestCodexItemErrorNoticesPrecedeResponseChecks(t *testing.T) {
	_, selected := configuredCodexVerification(t, filepath.Join(t.TempDir(), "config.toml"))
	declared := declaration(selected)
	item := func(message string) []byte {
		return []byte(fmt.Sprintf("{\"type\":\"item.completed\",\"item\":{\"id\":\"item_0\",\"type\":\"error\",\"message\":%q}}\n", message))
	}
	run := func(output, response []byte) ([]*clientverification.Notice, error) {
		outputPath := filepath.Join(t.TempDir(), "response.txt")
		plan := process.Plan{Args: []string{"--output-last-message", outputPath}}
		_, notices, err := turn{plan: plan, outputPath: outputPath, marker: "challenge", declared: declared}.run(t.Context(), nativeNoticeRunner{output: output, response: response})
		return notices, err
	}
	owned := item("Model metadata for " + selected.UpstreamModel + " not found. Defaulting to fallback metadata; " + codexPrivate)
	if _, err := run(owned, []byte("wrong\n")); err == nil || !strings.Contains(err.Error(), "model-metadata warning") || strings.Contains(err.Error(), "final response") {
		t.Fatalf("an owned item error was not reported before the response: %v", err)
	}
	notice := item("Native capability failed " + codexPrivate)
	for name, response := range map[string][]byte{"wrong": []byte("wrong\n"), "missing": nil} {
		t.Run(name, func(t *testing.T) {
			notices, err := run(notice, response)
			if err == nil || !strings.Contains(err.Error(), "final response") {
				t.Fatalf("a notice item let the response pass: %v", err)
			}
			if len(notices) != 1 || strings.Contains(notices[0].Message(), codexPrivate) {
				t.Fatalf("notices = %v", notices)
			}
		})
	}
}

// failingStreamRunner serves one stream that reports a native item and then
// fails the process, as a Codex turn that exits nonzero after an error item.
type failingStreamRunner struct {
	output, diagnostic []byte
	err                error
}

func (runner failingStreamRunner) RunCapture(context.Context, process.Plan) ([]byte, error) {
	return runner.output, runner.err
}

func (runner failingStreamRunner) RunCaptureStreams(context.Context, process.Plan) ([]byte, []byte, error) {
	return runner.output, runner.diagnostic, runner.err
}

// A failed turn still reports the native error items its stream printed.
func TestFailedCodexTurnKeepsNativeItemNotices(t *testing.T) {
	_, selected := configuredCodexVerification(t, filepath.Join(t.TempDir(), "config.toml"))
	item := fmt.Sprintf("{\"type\":\"item.completed\",\"item\":{\"id\":\"item_0\",\"type\":\"error\",\"message\":%q}}", "Native capability failed "+codexPrivate)
	failed := `{"type":"turn.failed","error":{"message":"turn failed"}}`
	runner := failingStreamRunner{output: []byte(item + "\n" + failed + "\n"), diagnostic: []byte("fatal: turn failed\n"), err: errors.New("exit status 1")}
	_, notices, err := (turn{plan: process.Plan{Executable: "codex"}, outputPath: filepath.Join(t.TempDir(), "response.txt"), marker: "marker", declared: declaration(selected)}).run(t.Context(), runner)
	if err == nil {
		t.Fatal("a failed turn reported no error")
	}
	if len(notices) != 1 || strings.Contains(notices[0].Message(), codexPrivate) {
		t.Fatalf("notices from a failed turn = %v", notices)
	}
}
