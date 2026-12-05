package hermes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/platform/process"
)

// auxiliaryProbeProgram makes one request through Hermes's auxiliary client
// and prints where Hermes routed it (design D1, D4 and D6 of the Change
// hermes-aux-verification, D3 of check-client-report). The program is a constant, not a tracked Python
// file: the repository's carrier policy governs every tracked carrier, and
// no gate checks Python source.
const auxiliaryProbeProgram = `"""AIGW's probe of one Hermes auxiliary slot.

AIGW's Hermes verification runs this program as "<interpreter> -I -c <program>" in its disposable home, with
AIGW_HERMES_AUXILIARY_PROBE holding the checkout and the task as JSON. The input travels in the environment because
Hermes's start-up reads the arguments as a Hermes command and may re-execute the process. The program starts as
Hermes's entry points start, makes one request through Hermes's auxiliary client in the shape of smart approval's,
and prints one JSON line in UTF-8: the start of the answer and of an exception's text, which AIGW keeps only as the
report of a failed slot and redacts before it cuts them, the route that served the request, whether a fallback
answered, Hermes's reason for it, whether the answer carries the marker, and the class of an exception. It prints no
credential of its own.
"""

import json
import os
import sys

MARKER = "AIGW_AUX_OK"

probe = json.loads(os.environ["AIGW_HERMES_AUXILIARY_PROBE"])
for name in ("PYTHONHOME", "PYTHONPATH", "VIRTUAL_ENV"):
    os.environ.pop(name, None)
sys.path.insert(0, probe["checkout"])

import hermes_bootstrap  # noqa: F401  Hermes's start-up, as every entry point runs it
from agent.auxiliary_client import call_llm
from agent.auxiliary_task_config import _get_auxiliary_task_config


def reasoning(task):
    """Thinking off, as smart approval sets it, unless the operator set reasoning for the task."""
    config = _get_auxiliary_task_config(task)
    extra_body = config.get("extra_body")
    if config.get("reasoning_effort") not in (None, "") or (
        isinstance(extra_body, dict) and "reasoning" in extra_body
    ):
        return None
    return {"enabled": False}


route = {}
report = {"answer": "", "detail": "", "answered": False, "error": ""}
try:
    response = call_llm(
        task=probe["task"],
        temperature=0,
        max_tokens=16,
        reasoning_config=reasoning(probe["task"]),
        route_info=route,
        messages=[
            {"role": "system", "content": "You answer verification requests."},
            {"role": "user", "content": "Reply with exactly " + MARKER + "."},
        ],
    )
    content = response.choices[0].message.content or ""
    report["answer"] = str(content)[:2000]
    report["answered"] = MARKER in content
except Exception as exc:  # noqa: BLE001  AIGW judges the class; the text is only its report
    report["error"] = type(exc).__name__
    report["detail"] = str(exc)[:2000]
report.update(
    provider=str(route.get("provider") or ""),
    model=str(route.get("model") or ""),
    fell_back=bool(route.get("fallback_label")),
    reason=str(route.get("failure") or "").split(":", 1)[0].strip(),
)
sys.stdout.buffer.write((json.dumps(report, ensure_ascii=False) + "\n").encode("utf-8"))
sys.stdout.flush()
`

// auxiliaryProbeVariable carries a probe's checkout and task across Hermes's
// start-up, which reads the process arguments as a Hermes command and may
// re-execute the process (design D2).
const auxiliaryProbeVariable = "AIGW_HERMES_AUXILIARY_PROBE"

// hermesAuxiliaryProbeWait bounds each slot's probe as the chat probe is
// bounded (design D3).
var hermesAuxiliaryProbeWait = clientverification.ProtocolTimeout

// auxiliaryProbe is one slot that verification proves: its task and the route
// that the verification configuration gives it.
type auxiliaryProbe struct {
	task  string
	route Selection
}

// auxiliaryProbes are the slots named in written, the plan's Written status,
// each with the route that data, the verification configuration, gives it as
// Hermes reads it, in Hermes' task order.
func auxiliaryProbes(data []byte, written []string) ([]auxiliaryProbe, error) {
	if len(written) == 0 {
		return nil, nil
	}
	root, err := parse(data)
	if err != nil {
		return nil, err
	}
	probes := []auxiliaryProbe{}
	for _, task := range auxiliaryTasks {
		if !slices.Contains(written, auxiliarySlotKey(task)) {
			continue
		}
		block := readSlot(root, task).block
		route := Selection{Provider: hermesText(field(block, "provider")), Model: hermesText(field(block, "model"))}
		if route.Provider == "" || route.Model == "" {
			return nil, fmt.Errorf("the Hermes verification configuration gives %s no provider and model", auxiliarySlotKey(task))
		}
		probes = append(probes, auxiliaryProbe{task: task, route: route})
	}
	return probes, nil
}

// auxiliaryProbePlan runs the probe program for task on the home's copy of
// the dependency environment, in the form of the launcher's own command, with
// environment and the probe's input.
func auxiliaryProbePlan(home VerificationHome, environment []string, task string) process.Plan {
	input, _ := json.Marshal(map[string]string{"checkout": home.command.checkout, "task": task})
	return process.Plan{
		Executable: home.python, Directory: home.Path,
		Env:  append(slices.Clone(environment), auxiliaryProbeVariable+"="+string(input)),
		Args: []string{"-I", "-c", auxiliaryProbeProgram},
	}
}

// auxiliaryReport is the line that the probe program prints.
type auxiliaryReport struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	FellBack bool   `json:"fell_back"`
	Reason   string `json:"reason"`
	Answered bool   `json:"answered"`
	Error    string `json:"error"`
}

var (
	// reportWord admits Hermes' reason for a fallback or an exception's class
	// into an error; any other text stays out.
	reportWord = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_. -]{0,39}$`)
	// routeWord admits a provider or model name that Hermes reported.
	routeWord = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:@+-]{0,127}$`)
)

// proveAuxiliarySlot runs plan, the probe of one slot, within its own bound
// and judges its report: the first of no report, a fallback, a route other
// than the one AIGW wrote, an exception, a missing marker and a native warning
// decides (design D4). Each judgement keeps what the probe printed, its report
// line first, as the failure's report (D2 of check-client-report).
func proveAuxiliarySlot(ctx context.Context, runner process.VerificationRunner, plan process.Plan, probe auxiliaryProbe, declared clientverification.Declaration) (notice *clientverification.Notice, failure error) {
	slot, wrote := auxiliarySlotKey(probe.task), probe.route.Provider+"/"+probe.route.Model
	probeCtx, cancel := context.WithTimeout(ctx, hermesAuxiliaryProbeWait)
	defer cancel()
	output, diagnostic, err := runner.RunCaptureStreams(probeCtx, plan)
	switch {
	case err != nil && ctx.Err() != nil:
		return nil, fmt.Errorf("hermes %s probe interrupted", slot)
	case err != nil && errors.Is(probeCtx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("hermes %s did not answer within verification's bound of %s", slot, hermesAuxiliaryProbeWait)
	case err != nil:
		return nil, fmt.Errorf("hermes %s probe failed; diagnostics suppressed", slot)
	}
	report, line := reportedLine(output)
	failed := func(format string, args ...any) error {
		return clientverification.Reported(fmt.Sprintf(format, args...), line, output, diagnostic)
	}
	switch {
	case line == nil:
		return nil, failed("hermes %s probe printed no report", slot)
	case report.FellBack:
		return nil, failed("hermes %s did not answer on %s%s; Hermes fell back to another route", slot, wrote, after(report.Reason))
	case report.Provider == "" && report.Model == "":
		// Hermes raised before it recorded a route: the exception's class is
		// the cause and there is no route to compare (design D4).
		if report.Error != "" {
			return nil, failed("hermes %s request failed on %s%s", slot, wrote, after(report.Error))
		}
		return nil, failed("hermes %s request recorded no route", slot)
	case report.Provider != probe.route.Provider || report.Model != probe.route.Model:
		return nil, failed("hermes routes %s to %s, not to %s that AIGW wrote", slot, reportedRoute(report), wrote)
	case report.Error != "":
		return nil, failed("hermes %s request failed on %s%s", slot, wrote, after(report.Error))
	case !report.Answered:
		return nil, failed("hermes %s answer on %s did not return the expected AIGW_AUX_OK verification marker", slot, wrote)
	case process.DiagnosticFailure(diagnostic):
		// The same rule as the session's own probe: a warning that names
		// configuration AIGW writes is AIGW's to repair, and any other is a
		// notice that leaves the slot's answer deciding. An owned one keeps the
		// probe's own report line behind AIGW's message, as the other failures
		// here do.
		notice, owned := clientverification.Diagnostic(declared, diagnostic)
		if owned != nil {
			return nil, clientverification.Reported(owned.Error(), line, output, diagnostic)
		}
		return notice, nil
	}
	return nil, nil
}

// reportedLine is the last line of output that parses as the probe's report,
// after anything that Hermes printed at start-up or shutdown, and that line;
// the line is nil when none parses.
func reportedLine(output []byte) (auxiliaryReport, []byte) {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	for index := range slices.Backward(lines) {
		line := bytes.TrimSpace(lines[index])
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil {
			continue
		}
		if _, found := fields["answered"]; !found {
			continue
		}
		var report auxiliaryReport
		if json.Unmarshal(line, &report) != nil {
			continue
		}
		return report, line
	}
	return auxiliaryReport{}, nil
}

// after names cause, a reason or an exception's class, when it is a word.
func after(cause string) string {
	if !reportWord.MatchString(cause) {
		return ""
	}
	return " (" + cause + ")"
}

// reportedRoute names the route that Hermes reported, or says that it was
// another when either name is not a plain name.
func reportedRoute(report auxiliaryReport) string {
	if !routeWord.MatchString(report.Provider) || !routeWord.MatchString(report.Model) {
		return "another route"
	}
	return report.Provider + "/" + report.Model
}

// verificationScope is what a successful verification proved: the chat's
// text response and each auxiliary slot that answered on AIGW's route.
func verificationScope(probes []auxiliaryProbe) string {
	if len(probes) == 0 {
		return "Native text response; tools and continuation are not probed"
	}
	slots := make([]string, len(probes))
	for index, probe := range probes {
		slots[index] = auxiliarySlotKey(probe.task)
	}
	return "Native text response and answers on " + strings.Join(slots, ", ") + "; tools and continuation are not probed"
}
