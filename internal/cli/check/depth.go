package check

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"aigw-cli/internal/adapter"
	clientverification "aigw-cli/internal/adapter/verification"
	"aigw-cli/internal/app"
	"aigw-cli/internal/app/diagnostics"
	domainreadiness "aigw-cli/internal/app/readiness"
	"aigw-cli/internal/domain"
)

// depth is one rung of the ladder of evidence that `aigw check` climbs for
// each client. A check to one depth runs every depth before it.
type depth string

const (
	// depthLocal proves the configuration, the Token's presence, the client
	// files and the environment, without a request.
	depthLocal depth = "local"
	// depthEndpoint proves that the provider answers one authenticated
	// request that names no model.
	depthEndpoint depth = "endpoint"
	// depthModel proves that the selected model answers one bounded inference
	// request.
	depthModel depth = "model"
	// depthClient proves that a real client session completes.
	depthClient depth = "client"
)

// depths are the rungs in the order in which a check climbs them.
var depths = []depth{depthLocal, depthEndpoint, depthModel, depthClient}

// parseDepth returns the depth that text names: model, the default, for no
// text.
func parseDepth(text string) (depth, error) {
	if text == "" {
		return depthModel, nil
	}
	for _, candidate := range depths {
		if string(candidate) == text {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("--depth must be local, endpoint, model or client, not %q; run `aigw check --help`", text)
}

// runs reports whether a check to d runs other.
func (d depth) runs(other depth) bool {
	return slices.Index(depths, other) <= slices.Index(depths, d)
}

// title is the depth as the first word of a sentence.
func (d depth) title() string { return strings.ToUpper(string(d[:1])) + string(d[1:]) }

// skip is a depth that a client cannot run, with the reason. A skip is not a
// failure.
type skip struct {
	Depth  depth  `json:"depth"`
	Reason string `json:"reason"`
}

// failure is the depth at which a client stopped: what happened, the state
// that it leaves the client in, the one fix, and the request that failed, if
// one did.
type failure struct {
	depth   depth
	state   domainreadiness.State
	problem string
	fix     string
	probe   *diagnostics.Result
	// report is the client's own lines behind a failed session, which only
	// --verbose shows.
	report []string
	// cause is the error behind the failure, which no output shows.
	cause error
}

// noticeLines returns the client's own lines behind each notice, for a reader
// who asks for them: bounded, redacted against the session's Token, and with
// the home directory written as ~, as a failed session's report is.
func (r *result) noticeSummary(verbose bool) string {
	if len(r.notices) == 0 {
		return ""
	}
	noun := "notice"
	if len(r.notices) > 1 {
		noun = "notices"
	}
	// A session whose Token an external helper supplies gives AIGW no
	// credential to redact with, so it has no line to show even under
	// --verbose. The client itself is then the only way to the line, and
	// saying so is the only thing this row can say.
	if len(r.noticeLines()) == 0 {
		return fmt.Sprintf("%d %s; run %s itself with the same model to read what it reports", len(r.notices), noun, r.spec.Label)
	}
	if verbose {
		return ""
	}
	return fmt.Sprintf("%d %s; run the same check with --verbose to read what %s reported", len(r.notices), noun, r.spec.Label)
}

func (r *result) noticeLines() []string {
	var lines []string
	for _, notice := range r.notices {
		lines = append(lines, notice.ClientReport(r.token)...)
	}
	return lines
}

// result is one checked client's climb: the model that the check used, the
// deepest depth that it passed, the depths that it skipped, its local checks,
// and its failure, if it stopped at one.
type result struct {
	spec     domain.ClientSpec
	enabled  bool
	runtime  domain.Runtime
	model    string
	resolved bool
	// tried marks a model that --model named, which the client's own
	// selection, if any, keeps.
	tried     bool
	selection string
	reached   depth
	skipped   []skip
	checks    []localCheck
	failure   *failure
	// native marks a Claude Code that keeps its own model preference, whose
	// model AIGW does not choose.
	native bool
	// nativeModel is the model that its settings name.
	nativeModel string
	// auxiliary is the client's auxiliary model as its inspection reports it.
	auxiliary app.AuxiliaryReport
	// session is the identity of the client that a session ran.
	session *adapter.Verification
	// notices are the client's own warnings and errors that name no
	// configuration AIGW writes, which the check reports without failing.
	notices []*clientverification.Notice
	// deeper is the check that proves what this check did not: a client
	// session after a skipped local step, or the model depth after the
	// endpoint passes.
	deeper string
	// token is the provider's Token that the endpoint depth read, which a
	// client's report must not show. No output carries it.
	token string
}

// skipDepth records that the client cannot run d, and why.
func (r *result) skipDepth(d depth, reason string) {
	r.skipped = append(r.skipped, skip{Depth: d, Reason: reason})
}

// fail records that the client stopped at d.
func (r *result) fail(f failure) { r.failure = &f }

// outcome is one check's whole evaluation.
type outcome struct {
	requested depth
	// named marks a check of the clients that its arguments name, which
	// covers them even when they are disabled.
	named   bool
	shared  []localCheck
	clients []result
	// snapshot is what the check did with the verified snapshot, when it
	// writes one.
	snapshot *snapshot
	// unused lists the stored Tokens that no provider uses, for a check that
	// names no client.
	unused *unusedReport
}

// ok is the check's exit rule: a check that covers no client, which happens
// only when it names none and none is enabled, fails, and so does one in
// which a checked client failed, or whose verified snapshot was refused. A
// skipped depth fails nothing.
func (o outcome) ok() bool {
	if len(o.clients) == 0 || o.snapshot != nil && !o.snapshot.written {
		return false
	}
	return !slices.ContainsFunc(o.clients, func(client result) bool { return client.failure != nil })
}

// err is the check's failure for its caller, which wraps the cause of each
// client's failure that has one, and of a refused snapshot; the output
// already said what happened.
func (o outcome) err() error {
	errs := []error{errors.New(o.problem())}
	for _, client := range o.clients {
		if client.failure != nil && client.failure.cause != nil {
			errs = append(errs, client.failure.cause)
		}
	}
	if o.snapshot != nil && o.snapshot.cause != nil {
		errs = append(errs, o.snapshot.cause)
	}
	return errors.Join(errs...)
}

// enabled counts the checked clients that are enabled.
func (o outcome) enabled() int {
	count := 0
	for _, client := range o.clients {
		if client.enabled {
			count++
		}
	}
	return count
}
