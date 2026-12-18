package claude

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
)

type captureRunner struct {
	output []byte
	stderr []byte
	err    error
}

func (runner captureRunner) RunCapture(context.Context, process.Plan) ([]byte, error) {
	return runner.output, runner.err
}

func (runner captureRunner) RunCaptureStreams(context.Context, process.Plan) ([]byte, []byte, error) {
	return runner.output, runner.stderr, runner.err
}

func TestClaudeWarningsDoNotQualifyVerification(t *testing.T) {
	selected := domain.Runtime{Model: domain.NewModelRef("test", "claude-test"), UpstreamModel: "claude-test", CredentialCommand: filepath.Join(t.TempDir(), "aigw")}
	for _, diagnostic := range []string{"warning: native capability incomplete\n", "ERROR client could not initialize\n"} {
		runner := captureRunner{output: []byte("AIGW_OK\n"), stderr: []byte(diagnostic)}
		if _, err := verifyRuntime(t.Context(), runner, "claude", filepath.Join(t.TempDir(), "settings.json"), selected, "", ""); err == nil {
			t.Fatal("Claude diagnostics qualified a successful process")
		}
	}
}

func verificationConfig() domain.Config {
	cfg := domain.NewConfig(testAdmission())
	cfg.Providers["one"] = domain.Provider{Label: "One", Endpoints: domain.Endpoints{
		Responses: "https://one.test/v1",
		Anthropic: "https://one.test",
	}}
	cfg.Models[domain.NewModelRef("one", "gpt-test")] = domain.Model{Label: "Codex", Provider: "one", Family: "gpt-test", ID: "gpt-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolResponses: {}}}
	cfg.Models[domain.NewModelRef("one", "claude-test")] = domain.Model{Label: "Claude", Provider: "one", Family: "claude-test", ID: "claude-test", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.SetSelectedModel(otherClient.ID, domain.NewModelRef("one", "gpt-test"), "")
	cfg.SetSelectedModel(ID, domain.NewModelRef("one", "claude-test"), "")
	return cfg
}

func TestVerifyClaude(t *testing.T) {
	cfg := verificationConfig()
	runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(t.TempDir(), "settings.json")
	runtime.CredentialCommand = filepath.Join(t.TempDir(), "aigw")
	if _, err := ReconcileSettings(settings, false, runtime, runtime.CredentialCommand, runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	if _, err := verifyRuntime(t.Context(), nil, "claude", settings, domain.Runtime{Model: domain.NewModelRef("test", "one")}, "", ""); err == nil || !strings.Contains(err.Error(), "no model name") {
		t.Fatalf("model error = %v", err)
	}
	if _, err := verifyRuntime(t.Context(), nil, "", settings, runtime, "", ""); err == nil || !strings.Contains(err.Error(), "executable is not configured") {
		t.Fatalf("plan error = %v", err)
	}
	if _, err := verifyRuntime(t.Context(), nil, "claude", settings, runtime, "", ""); err == nil || !strings.Contains(err.Error(), "runner is unavailable") {
		t.Fatalf("runner error = %v", err)
	}
	cause := errors.New("launch /Users/operator/private/claude: exit status 1")
	compatibility := `{"type":"result","is_error":true,"result":"API Error: 400 context_management: Extra inputs are not permitted; token=must-not-leak; /Users/operator/private"}`
	for _, test := range []struct {
		name, output, diagnostic, want string
		cause                          error
		// report is the client's own lines that the failure keeps, when it keeps any.
		report []string
	}{
		{"native result", "{\"type\":\"system\",\"subtype\":\"init\"}\n{\"type\":\"result\",\"is_error\":false,\"result\":\" AIGW_OK \\n\"}", "", "", nil, nil},
		{"missing result", `{"type":"assistant","message":"AIGW_OK"}`, "", "expected AIGW_OK", nil, []string{`{"type":"assistant","message":"AIGW_OK"}`}},
		{"wrong result", `{"type":"result","is_error":false,"result":"wrong"}`, "note: answered once\n", "expected AIGW_OK", nil, []string{"wrong", "note: answered once"}},
		{"text is not a result", "AIGW_OK\n", "", "invalid native Claude result", nil, nil},
		{"failed result", `{"type":"result","is_error":true,"result":"AIGW_OK"}`, "", "minimal verification request failed", nil, nil},
		{"refusal fallback", "{\"type\":\"system\",\"subtype\":\"model_refusal_fallback\",\"trigger\":\"refusal\",\"scope\":\"session\",\"original_model\":\"claude-test\",\"fallback_model\":\"private-fallback must-not-leak\"}\n{\"type\":\"result\",\"is_error\":false,\"result\":\"AIGW_OK\"}", "", "selected model was not qualified", nil, nil},
		{"private stderr", "", "/Users/operator/private", "minimal verification request failed", cause, nil},
		{"model rejection", "[claude-code:unrecognized_model] claude-next token=must-not-leak request id=secret-request", "", "selected model is unavailable", cause, nil},
		{"context rejection", compatibility, "", "CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1", cause, nil},
		{"authorization before timeout", `{"type":"system","subtype":"api_retry","error_status":403}`, "", "timed out after endpoint HTTP 403", context.DeadlineExceeded, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := captureRunner{output: []byte(test.output), stderr: []byte(test.diagnostic), err: test.cause}
			_, err := verifyRuntime(t.Context(), runner, "claude", settings, runtime, "", "")
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("verification = %v, want %q", err, test.want)
			}
			if test.cause != nil && !errors.Is(err, test.cause) {
				t.Fatalf("native process cause was lost: %v", err)
			}
			if test.report != nil {
				reporter, reported := errors.AsType[interface {
					error
					ClientReport(credential string) []string
				}](err)
				if !reported || !slices.Equal(reporter.ClientReport("session-credential"), test.report) {
					t.Fatalf("report of %v = %t, want %q", err, reported, test.report)
				}
			}
			if err != nil {
				for _, secret := range []string{"must-not-leak", "/Users/operator", "secret-request", "claude-next"} {
					if strings.Contains(err.Error(), secret) {
						t.Fatalf("private native output escaped: %v", err)
					}
				}
			}
		})
	}
}

// A failed session names the caller's ANTHROPIC_CUSTOM_HEADERS, which the
// check left out, and never its value; a passing session, or a caller that
// set none, adds nothing.
func TestAFailedSessionNamesTheLeftOutHeaders(t *testing.T) {
	failure := errors.New("Claude minimal verification request failed: client or endpoint rejected authentication")
	set := []string{"PATH=/bin", "anthropic_custom_headers=X-Tenant: secret-tenant"}
	got := withoutCallerHeaders(failure, set)
	if !strings.Contains(got.Error(), "without the caller's ANTHROPIC_CUSTOM_HEADERS") || strings.Contains(got.Error(), "secret-tenant") || !errors.Is(got, failure) {
		t.Fatalf("failure = %v", got)
	}
	for _, env := range [][]string{{"PATH=/bin"}, {"ANTHROPIC_CUSTOM_HEADERS="}} {
		if got := withoutCallerHeaders(failure, env); got.Error() != failure.Error() {
			t.Fatalf("failure without the header = %v", got)
		}
	}
	if withoutCallerHeaders(nil, set) != nil {
		t.Fatal("a passing session became a failure")
	}
	// The session's own failure carries it.
	t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-Tenant: secret-tenant")
	cfg := verificationConfig()
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	selected.CredentialCommand = filepath.Join(t.TempDir(), "aigw")
	settings := filepath.Join(t.TempDir(), "settings.json")
	if _, err := ReconcileSettings(settings, false, selected, selected.CredentialCommand, selected.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	runner := captureRunner{output: []byte(`{"type":"result","is_error":true,"result":"tenant required"}`)}
	if _, err := verifyRuntime(t.Context(), runner, "claude", settings, selected, "", ""); err == nil || !strings.Contains(err.Error(), "ANTHROPIC_CUSTOM_HEADERS") || strings.Contains(err.Error(), "secret-tenant") {
		t.Fatalf("session failure = %v", err)
	}
}

// The primary route compares the model that the session reports in its
// system/init record with the selected model.
func TestVerifyClaudeComparesTheReportedModel(t *testing.T) {
	cfg := verificationConfig()
	runtime, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil {
		t.Fatal(err)
	}
	runtime.CredentialCommand = filepath.Join(t.TempDir(), "aigw")
	settings := filepath.Join(t.TempDir(), "settings.json")
	if _, err := ReconcileSettings(settings, false, runtime, runtime.CredentialCommand, runtime.UpstreamModel); err != nil {
		t.Fatal(err)
	}
	session := func(model string) string {
		return `{"type":"system","subtype":"init","model":"` + model + `"}` + "\n" + `{"type":"result","is_error":false,"result":"AIGW_OK"}`
	}
	if _, err := verifyRuntime(t.Context(), captureRunner{output: []byte(session(runtime.UpstreamModel))}, "claude", settings, runtime, "", ""); err != nil {
		t.Fatalf("the selected model was refused: %v", err)
	}
	_, err = verifyRuntime(t.Context(), captureRunner{output: []byte(session("claude-other"))}, "claude", settings, runtime, "", "")
	if err == nil || !strings.Contains(err.Error(), `"claude-other"`) || !strings.Contains(err.Error(), `"`+runtime.UpstreamModel+`"`) {
		t.Fatalf("a session reporting another model = %v, want a refusal naming both models", err)
	}
}
