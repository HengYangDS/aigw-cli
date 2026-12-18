package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
)

const responseSentinel = "AIGW_OK"

// failureAdvice explains an endpoint's refusal of Claude Code's pre-release
// context management.
var failureAdvice = []clientverification.Advice{{
	Markers: []string{"context_management", "extra inputs are not permitted"},
	Summary: "endpoint rejects pre-release context management; set CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1 in native Claude settings env and verify again",
}}

// verifyRuntime performs one bounded Claude CLI request and returns what
// Claude Code reported about it. explicitRoute is the provider/model that the
// check named, which its retry advice repeats; alias, when set, is the model
// alias that the request runs on instead of the settings' model.
func verifyRuntime(ctx context.Context, runner process.VerificationRunner, executable, settingsPath string, clientRuntime domain.Runtime, explicitRoute, alias string) (_ claudeResult, failure error) {
	if clientRuntime.UpstreamModel == "" {
		return claudeResult{}, fmt.Errorf("Claude has no model name for %q", clientRuntime.Model)
	}
	plan, err := VerificationPlan(executable, settingsPath, "Reply with exactly: AIGW_OK", os.Environ(), clientRuntime)
	if err != nil {
		return claudeResult{}, err
	}
	if alias != "" {
		// The prompt stays the last argument.
		plan.Args = slices.Insert(plan.Args, len(plan.Args)-1, "--model", alias)
	}
	if runner == nil {
		return claudeResult{}, fmt.Errorf("Claude verification runner is unavailable")
	}
	output, diagnostic, err := runner.RunCaptureStreams(ctx, plan)
	result, resultErr := readClaudeResult(output)
	defer func() { failure = withoutCallerHeaders(failure, os.Environ()) }()
	if err != nil {
		if result.status != 0 && errors.Is(err, context.DeadlineExceeded) {
			return result, clientverification.RequestFailure(fmt.Sprintf("Claude minimal verification request failed: client verification timed out after endpoint HTTP %d; run `%s`", result.status, clientverification.Command(ID, explicitRoute)), err)
		}
		return result, clientverification.Failure("Claude", ID, explicitRoute, bytes.Join([][]byte{diagnostic, output}, []byte("\n")), err, failureAdvice)
	}
	expectedModel := clientRuntime.UpstreamModel
	if alias != "" {
		expectedModel = clientRuntime.Auxiliary.ID
	}
	if process.DiagnosticFailure(diagnostic) {
		if notice, failure := clientverification.Diagnostic(declaration(expectedModel), diagnostic); failure != nil {
			return result, failure
		} else {
			result.notices = clientverification.Collect(result.notices, notice)
		}
	}
	if resultErr != nil {
		return result, resultErr
	}
	if result.failed {
		return result, clientverification.Failure("Claude", ID, explicitRoute, output, errors.New("native Claude result reports an error"), failureAdvice)
	}
	if alias == "" && result.model != "" && result.model != clientRuntime.UpstreamModel {
		return result, clientverification.Reported(fmt.Sprintf("Claude Code requested %q rather than the selected model %q; run `%s`", result.model, clientRuntime.UpstreamModel, clientverification.Command(ID, explicitRoute)), nil, output)
	}
	if strings.TrimSpace(result.response) != responseSentinel {
		return result, clientverification.Reported("Claude model response did not return the expected AIGW_OK verification marker", []byte(result.response), diagnostic)
	}
	return result, nil
}

// withoutCallerHeaders adds to a failed session the one setting of the
// caller's that the check left out on purpose (WithoutParentSession): a
// gateway that routes on ANTHROPIC_CUSTOM_HEADERS refuses the session without
// it, which nothing else in the failure would name. The value stays unread.
func withoutCallerHeaders(failure error, env []string) error {
	if failure == nil || !slices.ContainsFunc(env, func(entry string) bool {
		key, value, _ := strings.Cut(entry, "=")
		return strings.EqualFold(key, "ANTHROPIC_CUSTOM_HEADERS") && value != ""
	}) {
		return failure
	}
	message, retry, _ := strings.Cut(failure.Error(), "; run `")
	message += "; the check started Claude Code without the caller's ANTHROPIC_CUSTOM_HEADERS, which a gateway may need, because it verifies only the settings that AIGW wrote"
	if retry != "" {
		message += "; run `" + retry
	}
	return clientverification.RequestFailure(message, failure)
}

// claudeResult is what Claude Code's stream reports about one request: the
// model that its session requested and its own version, both from the
// session's init event, the reply, and an endpoint status before a retry.
type claudeResult struct {
	model    string
	version  string
	response string
	failed   bool
	status   int
	// notices are the client's own warnings and errors that name no
	// configuration AIGW writes, which leave the verdict to the answer.
	notices []*clientverification.Notice
}

func readClaudeResult(output []byte) (claudeResult, error) {
	decoder := json.NewDecoder(bytes.NewReader(output))
	result := claudeResult{}
	completed := false
	fallback := false
	for {
		var event struct {
			Type        string `json:"type"`
			Subtype     string `json:"subtype"`
			Result      string `json:"result"`
			IsError     *bool  `json:"is_error"`
			ErrorStatus int    `json:"error_status"`
			Model       string `json:"model"`
			Version     string `json:"claude_code_version"`
		}
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return result, errors.New("invalid native Claude result")
		}
		switch {
		case event.Type == "system" && event.Subtype == "init":
			result.model, result.version = event.Model, event.Version
		case event.Type == "system" && event.Subtype == "model_refusal_fallback":
			fallback = true
		case event.Type == "system" && event.Subtype == "api_retry":
			if event.ErrorStatus >= 400 && event.ErrorStatus <= 599 {
				result.status = event.ErrorStatus
			}
		case event.Type == "result":
			if completed || event.IsError == nil {
				return result, errors.New("invalid native Claude result")
			}
			completed = true
			result.response, result.failed = event.Result, *event.IsError
		}
	}
	if !completed {
		return result, clientverification.Reported("Claude model response did not return the expected AIGW_OK verification marker", nil, output)
	}
	if fallback {
		return result, errors.New("Claude selected model was not qualified: native client reported model refusal fallback")
	}
	return result, nil
}
