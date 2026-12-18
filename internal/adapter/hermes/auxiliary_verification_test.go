package hermes

// The tests in this file follow Hermes verification through the auxiliary
// slots that AIGW writes: one probe per written slot after the chat turn, in
// the launcher's form and the home's environment, each judged by the report
// that the probe program prints, and none for a slot of the user's.

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"
)

// auxiliaryVerificationFixture is hermesVerificationFixture with a selection
// whose family declares an auxiliary family served by fast-model, and with
// the Hermes file holding before.
func auxiliaryVerificationFixture(t *testing.T, before string) (domain.Config, domain.Runtime, adapter.Dependencies) {
	t.Helper()
	plain, _, deps := hermesVerificationFixture(t)
	binding := plain.Clients[ID]
	cfg := auxiliaryConfig(t, binding.Targets[0])
	cfg.SetClientActivation(ID, true, binding.Program, binding.Targets)
	if err := os.WriteFile(binding.Targets[0], []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	selected, err := cfg.ResolveRuntime(ID, domain.ModelRef{})
	if err != nil || selected.Auxiliary.ID != "fast-model" {
		t.Fatalf("the fixture's selection = %+v, %v; want the auxiliary model fast-model", selected.Auxiliary, err)
	}
	return cfg, selected, deps
}

// auxiliaryRoute is the route that AIGW writes into every slot of the
// fixture, as Hermes reports it.
func auxiliaryRoute() Selection {
	return Selection{Provider: hermesProviderID("gateway", domain.ProtocolAnthropic), Model: "fast-model"}
}

// slotReport is the line that the probe program prints for a request that
// route served and answered with the marker.
func slotReport(t *testing.T, route Selection) string {
	t.Helper()
	data, err := json.Marshal(auxiliaryReport{Provider: route.Provider, Model: route.Model, Answered: true})
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

// probeTask is the task of a probe plan, read from its input variable.
func probeTask(t *testing.T, plan process.Plan) string {
	t.Helper()
	for _, entry := range plan.Env {
		if value, found := strings.CutPrefix(entry, auxiliaryProbeVariable+"="); found {
			var input struct {
				Checkout string `json:"checkout"`
				Task     string `json:"task"`
			}
			if err := json.Unmarshal([]byte(value), &input); err != nil {
				t.Fatal(err)
			}
			return input.Task
		}
	}
	return ""
}

func TestHermesVerificationProvesEveryWrittenAuxiliarySlot(t *testing.T) {
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	root := filepath.Dir(cfg.Clients[ID].Targets[0])
	environment, before := os.Environ(), nativeTree(t, root)
	report := slotReport(t, auxiliaryRoute())
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", report, report, report)
	runner.observe = func(plan process.Plan) { requireHermesVerificationHome(t, plan, root, environment) }
	deps.Runner = runner
	verification, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(runner.plans) != 6 {
		t.Fatalf("Hermes verification ran %d commands, want the launcher report, the version, the chat and three slots", len(runner.plans))
	}
	home := runner.plans[0].Directory
	for index, task := range auxiliaryTasks {
		plan := runner.plans[3+index]
		if got := probeTask(t, plan); got != task {
			t.Fatalf("probe %d serves %q, want %q", index, got, task)
		}
		if plan.Executable != runner.plans[2].Executable || plan.Directory != home || !slices.Equal(plan.Args, []string{"-I", "-c", auxiliaryProbeProgram}) {
			t.Fatalf("the %s probe is %s %v in %s, not the home's interpreter running the probe program", task, plan.Executable, plan.Args[:3], plan.Directory)
		}
	}
	if slices.Contains(runner.deadlines, false) {
		t.Fatal("a probe ran without a deadline")
	}
	for _, slot := range []string{"auxiliary.approval", "auxiliary.title_generation", "auxiliary.compression"} {
		if !strings.Contains(verification.Scope, slot) {
			t.Fatalf("the verification scope %q does not name %s", verification.Scope, slot)
		}
	}
	requireHermesVerificationCleanup(t, home, root, before)
}

func TestHermesAuxiliaryReportSurvivesLinesHermesPrintsLater(t *testing.T) {
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	report := slotReport(t, auxiliaryRoute()) + "shutting down the client\n"
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", report, report, report)
	deps.Runner = runner
	if _, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, ""); err != nil {
		t.Fatalf("Hermes verification refused a healthy report behind a later line: %v", err)
	}
}

func TestHermesVerificationProbesNoSlotOfTheUsers(t *testing.T) {
	cfg, selected, deps := auxiliaryVerificationFixture(t, "auxiliary:\n  title_generation:\n    provider: custom:ollama\n    model: llama-local\n")
	report := slotReport(t, auxiliaryRoute())
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", report, report)
	deps.Runner = runner
	verification, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []string
	for _, plan := range runner.plans[3:] {
		tasks = append(tasks, probeTask(t, plan))
	}
	if !slices.Equal(tasks, []string{"approval", "compression"}) || strings.Contains(verification.Scope, "title_generation") {
		t.Fatalf("probes %v with scope %q; want approval and compression, and no claim on the user's slot", tasks, verification.Scope)
	}
}

func TestHermesVerificationWithoutAuxiliaryModelClaimsNoSlot(t *testing.T) {
	cfg, selected, deps := hermesVerificationFixture(t)
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	deps.Runner = runner
	verification, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(runner.plans) != 3 || verification.Scope != "Native text response; tools and continuation are not probed" {
		t.Fatalf("%d commands with scope %q; want no probe and the chat's scope alone", len(runner.plans), verification.Scope)
	}
}

// fallbackReport is the route that Hermes v0.23.5 recorded on 2026-12-03 when
// a compression request to DMXAPI's Haiku timed out and the main model
// answered (hermes-aux-latency-20261202/group-b), as the probe program
// reports it.
const fallbackReport = `{"provider": "aigw-gateway-anthropic", "model": "main-model", "fell_back": true, "reason": "request timed out", "answered": true, "error": ""}`

func TestHermesAuxiliarySlotFailuresNameTheSlotAndHideTheRest(t *testing.T) {
	route := auxiliaryRoute()
	answered := func(provider, model, errorClass string, marker bool) string {
		data, _ := json.Marshal(auxiliaryReport{Provider: provider, Model: model, Answered: marker, Error: errorClass})
		return string(data)
	}
	for _, test := range []struct {
		name, report, diagnostic, want string
		cause                          error
	}{
		{name: "fallback", report: fallbackReport, want: "auxiliary.approval did not answer on " + route.Provider + "/fast-model (request timed out); Hermes fell back"},
		{name: "elsewhere", report: answered("custom", "other-model", "", true), want: "routes auxiliary.approval to custom/other-model, not to " + route.Provider + "/fast-model"},
		{name: "unnamed-route", report: answered("must-not-leak secret", "x", "", true), want: "routes auxiliary.approval to another route"},
		{name: "exception", report: answered(route.Provider, route.Model, "APITimeoutError", false), want: "auxiliary.approval request failed on " + route.Provider + "/fast-model (APITimeoutError)"},
		{name: "unnamed-exception", report: answered(route.Provider, route.Model, "must-not-leak: sk-secret", false), want: "auxiliary.approval request failed on " + route.Provider + "/fast-model"},
		{name: "exception-before-route", report: answered("", "", "AuxiliaryClientUnavailable", false), want: "auxiliary.approval request failed on " + route.Provider + "/fast-model (AuxiliaryClientUnavailable)"},
		{name: "no-route", report: answered("", "", "", true), want: "auxiliary.approval request recorded no route"},
		{name: "missing-marker", report: answered(route.Provider, route.Model, "", false), want: "auxiliary.approval answer on " + route.Provider + "/fast-model did not return the expected AIGW_AUX_OK"},
		// A warning about a key AIGW writes is AIGW's to repair; any other is a
		// notice the slot's answer carries past, which the test below reads.
		{name: "owned-warning", report: answered(route.Provider, route.Model, "", true), diagnostic: "⚠ `model.default` is deprecated", want: "reports the configuration model.default as deprecated or invalid"},
		{name: "missing-marker-beside-a-warning", report: answered(route.Provider, route.Model, "", false), diagnostic: "WARNING agent.auxiliary_client: retried must-not-leak", want: "did not return the expected AIGW_AUX_OK"},
		{name: "no-report", report: "Traceback must-not-leak", want: "auxiliary.approval probe printed no report"},
		{name: "process-failure", cause: os.ErrPermission, diagnostic: "must-not-leak", want: "auxiliary.approval probe failed; diagnostics suppressed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
			root := filepath.Dir(cfg.Clients[ID].Targets[0])
			before := nativeTree(t, root)
			runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", test.report+"\n")
			runner.observe = func(process.Plan) {
				if runner.calls+1 == 4 {
					runner.err, runner.stderr = test.cause, []byte(test.diagnostic)
				}
			}
			deps.Runner = runner
			_, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
			if err == nil || !strings.Contains(err.Error(), test.want) || strings.Contains(err.Error(), "must-not-leak") || strings.Contains(err.Error(), "sk-") {
				t.Fatalf("Hermes refusal = %v, want %q without the planted text", err, test.want)
			}
			if runner.calls != 4 {
				t.Fatalf("verification ran %d commands, want it to stop at the first slot", runner.calls)
			}
			// What the probe printed is the failure's report, its report line
			// first, also beside a native warning; the message no longer says that
			// diagnostics were suppressed. A process that failed reports nothing.
			report, failed := clientReport(err), test.cause != nil
			if failed && report != nil || !failed && (len(report) == 0 || report[0] != test.report) {
				t.Fatalf("report of %v = %q, want it to begin with %q", err, report, test.report)
			}
			if strings.Contains(err.Error(), "diagnostics suppressed") != failed {
				t.Fatalf("Hermes refusal = %v; diagnostics are suppressed only for a failed process", err)
			}
			requireHermesVerificationCleanup(t, runner.plans[0].Directory, root, before)
		})
	}
}

// A warning while a slot is served that names no configuration AIGW writes
// leaves the slot's answer deciding, as it does in the session's own probe: the
// check keeps the notice and the verification passes.
func TestHermesAuxiliarySlotWarningThatNamesNoOwnedKeyIsANotice(t *testing.T) {
	route := auxiliaryRoute()
	data, _ := json.Marshal(auxiliaryReport{Provider: route.Provider, Model: route.Model, Answered: true})
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	// Both slots answer, and both print the same warning: the check keeps one
	// notice for it.
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n",
		string(data)+"\n", string(data)+"\n", string(data)+"\n", string(data)+"\n")
	runner.observe = func(process.Plan) {
		if runner.calls+1 >= 4 {
			runner.stderr = []byte("⚠ capability degraded for the auxiliary slot")
		}
	}
	deps.Runner = runner
	verification, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err != nil {
		t.Fatalf("a slot warning that names no owned key failed verification: %v", err)
	}
	if len(verification.Notices) != 1 || !strings.Contains(verification.Notices[0].Message(), "names no configuration AIGW writes") {
		t.Fatalf("notices = %v", verification.Notices)
	}
}

// The probe's report line carries the start of the answer and of an
// exception's text; the report redacts the session's credential in them
// before it cuts the line, and AIGW's message carries neither.
func TestHermesAuxiliaryReportShowsTheAnswerAndTheExceptionRedacted(t *testing.T) {
	route := auxiliaryRoute()
	line := `{"answer": "", "detail": "` + strings.Repeat("ä", 150) + ` invalid key session-credential", "answered": false, "error": "AuthenticationError", "provider": "` + route.Provider + `", "model": "` + route.Model + `", "fell_back": false, "reason": ""}`
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", line+"\n")
	deps.Runner = runner
	_, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err == nil || !strings.Contains(err.Error(), "request failed on "+route.Provider+"/fast-model (AuthenticationError)") || strings.Contains(err.Error(), "invalid key") {
		t.Fatalf("Hermes refusal = %v", err)
	}
	report := clientReport(err)
	if len(report) == 0 || !strings.Contains(report[0], strings.Repeat("ä", 150)+" invalid key [REDACTED]") || strings.Contains(strings.Join(report, "\n"), "session-credential") {
		t.Fatalf("report = %q", report)
	}
}

// blockingProbeRunner is captureAdapterRunner whose auxiliary probes run until
// their context ends.
type blockingProbeRunner struct{ *captureAdapterRunner }

func (runner blockingProbeRunner) RunCaptureStreams(ctx context.Context, plan process.Plan) ([]byte, []byte, error) {
	if !slices.Contains(plan.Args, auxiliaryProbeProgram) {
		return runner.captureAdapterRunner.RunCaptureStreams(ctx, plan)
	}
	runner.plans = append(runner.plans, plan)
	runner.calls++
	<-ctx.Done()
	return nil, nil, ctx.Err()
}

func TestHermesAuxiliarySlotThatOutlivesItsBoundFails(t *testing.T) {
	wait := hermesAuxiliaryProbeWait
	hermesAuxiliaryProbeWait = 20 * time.Millisecond
	t.Cleanup(func() { hermesAuxiliaryProbeWait = wait })
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	root := filepath.Dir(cfg.Clients[ID].Targets[0])
	before := nativeTree(t, root)
	runner := blockingProbeRunner{launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")}
	deps.Runner = runner
	_, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err == nil || !strings.Contains(err.Error(), "auxiliary.approval did not answer within verification's bound of 20ms") {
		t.Fatalf("Hermes refusal = %v, want the slot and the bound", err)
	}
	requireHermesVerificationCleanup(t, runner.plans[0].Directory, root, before)
}

func TestHermesAuxiliaryProbeInterruptedByItsCaller(t *testing.T) {
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	ctx, cancel := context.WithCancel(t.Context())
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n")
	runner.observe = func(process.Plan) {
		if runner.calls+1 == 4 {
			cancel()
			runner.err = context.Canceled
		}
	}
	deps.Runner = runner
	_, err := (hermesAdapter{}).Verify(ctx, deps, cfg, selected, "")
	if err == nil || !strings.Contains(err.Error(), "auxiliary.approval probe interrupted") {
		t.Fatalf("Hermes refusal = %v, want the interrupted slot", err)
	}
}

func TestAuxiliaryProbesRefuseASlotWithoutRoute(t *testing.T) {
	_, err := auxiliaryProbes([]byte("auxiliary:\n  approval:\n    provider: aigw-gateway-anthropic\n"), []string{"auxiliary.approval"})
	if err == nil || !strings.Contains(err.Error(), "gives auxiliary.approval no provider and model") {
		t.Fatalf("auxiliaryProbes = %v, want a refusal that names the slot", err)
	}
}

// An owned warning on a slot keeps the remedy that the diagnostic names with
// its message.
func TestHermesOwnedAuxiliaryDiagnosticKeepsItsRemedy(t *testing.T) {
	route := auxiliaryRoute()
	data, _ := json.Marshal(auxiliaryReport{Provider: route.Provider, Model: route.Model, Answered: true})
	cfg, selected, deps := auxiliaryVerificationFixture(t, "{}\n")
	runner := launcherRunner(fixtureCheckout(cfg), "Hermes Agent v1\n", "AIGW_OK\n", string(data)+"\n")
	runner.observe = func(process.Plan) {
		if runner.calls+1 == 4 {
			runner.stderr = []byte("⚠ `model.default` is deprecated")
		}
	}
	deps.Runner = runner
	_, err := (hermesAdapter{}).Verify(t.Context(), deps, cfg, selected, "")
	if err == nil {
		t.Fatal("an owned auxiliary warning passed verification")
	}
	reported, ok := errors.AsType[interface {
		error
		Remedy() string
	}](err)
	if !ok || !strings.Contains(reported.Remedy(), "model.default") {
		t.Fatalf("remedy of %v = %q, want it to name model.default", err, reported.Remedy())
	}
}
