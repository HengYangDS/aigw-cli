package hermes

import (
	"bytes"
	"context"
	_ "embed"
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
// hermes-aux-verification).
//
//go:embed auxiliary_probe.py
var auxiliaryProbeProgram string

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
// decides (design D4).
func proveAuxiliarySlot(ctx context.Context, runner process.VerificationRunner, plan process.Plan, probe auxiliaryProbe) error {
	slot, wrote := auxiliarySlotKey(probe.task), probe.route.Provider+"/"+probe.route.Model
	probeCtx, cancel := context.WithTimeout(ctx, hermesAuxiliaryProbeWait)
	defer cancel()
	output, diagnostic, err := runner.RunCaptureStreams(probeCtx, plan)
	switch {
	case err != nil && ctx.Err() != nil:
		return fmt.Errorf("hermes %s probe interrupted", slot)
	case err != nil && errors.Is(probeCtx.Err(), context.DeadlineExceeded):
		return fmt.Errorf("hermes %s did not answer within verification's bound of %s", slot, hermesAuxiliaryProbeWait)
	case err != nil:
		return fmt.Errorf("hermes %s probe failed; diagnostics suppressed", slot)
	}
	var report auxiliaryReport
	if json.Unmarshal(lastLine(output), &report) != nil {
		return fmt.Errorf("hermes %s probe printed no report; diagnostics suppressed", slot)
	}
	switch {
	case report.FellBack:
		return fmt.Errorf("hermes %s did not answer on %s%s; Hermes fell back to another route", slot, wrote, after(report.Reason))
	case report.Provider != probe.route.Provider || report.Model != probe.route.Model:
		return fmt.Errorf("hermes routes %s to %s, not to %s that AIGW wrote", slot, reportedRoute(report), wrote)
	case report.Error != "":
		return fmt.Errorf("hermes %s request failed on %s%s; diagnostics suppressed", slot, wrote, after(report.Error))
	case !report.Answered:
		return fmt.Errorf("hermes %s answer on %s did not return the expected AIGW_AUX_OK verification marker", slot, wrote)
	case process.DiagnosticFailure(diagnostic):
		return fmt.Errorf("hermes emitted a native-client warning or error while serving %s; verification is incomplete; diagnostics suppressed", slot)
	}
	return nil
}

// lastLine is the last non-empty line of output, where the probe program
// prints its report after anything that Hermes' start-up printed.
func lastLine(output []byte) []byte {
	output = bytes.TrimSpace(output)
	return output[bytes.LastIndexByte(output, '\n')+1:]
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
