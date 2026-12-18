// Package verification holds what every client's live model probe shares: the
// turn deadline, bounded response reads, failure messages and the retry command.
package verification

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/process"

	"github.com/charmbracelet/x/ansi"
)

// ProtocolTimeout bounds each native turn, including cold client startup.
const ProtocolTimeout = time.Minute

// ReadBoundedFile reads a client's response file and refuses one larger than limit.
func ReadBoundedFile(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response exceeds %d bytes", limit)
	}
	return data, nil
}

// A client's report is at most reportLines distinct lines of at most
// reportLineRunes characters.
const (
	reportLines     = 4
	reportLineRunes = 300
)

// reportedError is a verification that a native client's own warning or error
// leaves unqualified. Its message and remedy are AIGW's and carry none of the
// client's sentences; its report is the client's own lines, for a reader who
// holds the session's credential.
type reportedError struct {
	message string
	remedy  string
	// lead and output are the client's text without terminal sequences: lead
	// is shown first, whatever output holds. Neither is redacted: only
	// ClientReport reads them, and redacts what it returns. They stand behind
	// pointers, so that no verb prints them, also not %#v of an error that
	// wraps this one or of a value that holds it.
	lead   *string
	output *string
}

func (failure reportedError) Error() string { return failure.message }

// Remedy says what to change, when AIGW can name it without the client's
// sentences, or nothing.
func (failure reportedError) Remedy() string { return failure.remedy }

// ClientReport returns the client's own lines for a reader: the lead's lines,
// then the output's lines that carry a warning marker, or its first lines when
// none does, each distinct line once, on one line of at most reportLineRunes
// characters, without credential and with the home directory written as ~.
// credential is the session's credential, which the client can print in a
// form that no redaction rule describes; without it there is no report.
func (failure reportedError) ClientReport(credential string) []string {
	if failure.output == nil {
		return nil
	}
	return clientLines(failure.lead, *failure.output, credential)
}

// clientLines is the report of a client's text for a reader who holds
// credential: lead's lines first when one is non-nil, then output's lines that
// carry a warning marker, or its first lines when none does, each distinct
// line once, on one line of at most reportLineRunes characters, without the
// credential and with the home directory written as ~. A missing credential
// yields no report, because the client can print it in a form that no
// redaction rule describes.
func clientLines(lead *string, output, credential string) []string {
	if strings.TrimSpace(credential) == "" {
		return nil
	}
	home, _ := os.UserHomeDir()
	var first, marked, plain []string
	collect := func(text string, classified bool) {
		for line := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == '\n' || r == '\r' }) {
			line = withoutControl(line)
			// The line is classified before its redaction, which can take its marker.
			lines := &first
			if classified {
				lines = &plain
				if process.DiagnosticFailure([]byte(line)) {
					lines = &marked
				}
			}
			if len(*lines) >= reportLines {
				continue
			}
			// One redaction, of one whole line, before it is cut: a second one
			// would miss a credential that the first had cut, a cut one would
			// escape the rule for the whole, and a rule would otherwise reach
			// the next line.
			line = strings.Join(strings.Fields(domain.Redact(line, credential)), " ")
			line = shortenHome(line, home)
			if utf8.RuneCountInString(line) > reportLineRunes {
				line = string([]rune(line)[:reportLineRunes-1]) + "…"
			}
			if line != "" && !slices.Contains(*lines, line) {
				*lines = append(*lines, line)
			}
		}
	}
	if lead != nil {
		collect(*lead, false)
	}
	collect(output, true)
	if len(marked) == 0 {
		marked = plain
	}
	report := slices.Clone(first)
	for _, line := range marked {
		if !slices.Contains(report, line) {
			report = append(report, line)
		}
	}
	return report[:min(len(report), reportLines)]
}

// Reported is an answer of the client that AIGW does not accept: message is
// AIGW's own, and the client's own text is its report, which only
// ClientReport reads: lead, such as the answer, first, then its streams in
// rest. Each is stripped of terminal sequences on its own, so that a sequence
// cut at the end of one cannot take the start of the next.
func Reported(message string, lead []byte, rest ...[]byte) error {
	return reportedValue(message, lead, rest...)
}

func reportedValue(message string, lead []byte, rest ...[]byte) reportedError {
	first := ansi.Strip(string(lead))
	streams := make([]string, 0, len(rest))
	for _, stream := range rest {
		streams = append(streams, ansi.Strip(string(stream)))
	}
	output := strings.Join(streams, "\n")
	return reportedError{message: message, lead: &first, output: &output}
}

// ReportedFrom is Reported with cause's message and, when cause gives one, its
// remedy: a failure that AIGW judged becomes a reported failure that keeps the
// client's lines behind ClientReport.
func ReportedFrom(cause error, lead []byte, rest ...[]byte) error {
	reported := reportedValue(cause.Error(), lead, rest...)
	if remedy, ok := cause.(interface{ Remedy() string }); ok {
		reported.remedy = remedy.Remedy()
	}
	return reported
}

// Diagnostic decides what a native client's warning or error output means for
// a client-depth check. A diagnostic that names configuration AIGW writes —
// a key of declared.Keys, or declared.Model in a model-metadata warning — is a
// failure: AIGW's projection is then wrong and AIGW owns the repair. Any other
// diagnostic is a notice, which the check reports and lets its verdict rest on
// the session's answer.
//
// The failure's message is AIGW's own and carries none of the client's
// sentences; the client's lines stay behind ClientReport, for a reader who
// holds the session's credential.
func Diagnostic(declared Declaration, diagnostic []byte) (notice *Notice, failure error) {
	label := declared.Label
	output := ansi.Strip(string(diagnostic))
	// A key AIGW writes is checked first: a warning about another model in
	// the same output must not turn it into a notice. When the output holds
	// warning or error lines, only those name configuration: a progress line
	// that mentions a key is not a complaint about it. A single unmarked
	// record, such as a native error event, is read whole.
	records := diagnosticRecords(output)
	for _, record := range records {
		if named, owned := declared.Keys.Owns(record); owned {
			reported := reportedError{output: &output}
			reported.message = fmt.Sprintf("%s reports the configuration %s as deprecated or invalid; verification is incomplete", label, named)
			reported.remedy = fmt.Sprintf("Correct %s in %s's configuration, or replace it as %s advises.", named, label, label)
			return nil, reported
		}
	}
	for _, record := range records {
		lower := strings.ToLower(record)
		if strings.Contains(lower, "model metadata") && strings.Contains(lower, "fallback metadata") && declared.namesModel(record) {
			reported := reportedError{output: &output}
			reported.message = fmt.Sprintf("%s emitted a model-metadata warning about %q; native metadata is incomplete and verification is unqualified", label, declared.Model)
			reported.remedy = fmt.Sprintf("Select a model that %s supports, or update %s.", label, label)
			return nil, reported
		}
	}
	return &Notice{label: label, output: &output}, nil
}

// diagnosticRecords returns each warning and error line of a diagnostic
// stream as its own record, or the whole text as one record when no line
// carries a marker.
func diagnosticRecords(output string) []string {
	var marked []string
	for line := range strings.SplitSeq(output, "\n") {
		if process.DiagnosticFailure([]byte(line)) {
			marked = append(marked, line)
		}
	}
	if len(marked) == 0 {
		return []string{output}
	}
	return marked
}

// namesModel reports whether text names declared.Model: a client prints a
// model ID as a run of its characters bounded by something else, so that
// `grok-4.7` does not name `grok-4.70`.
func (declared Declaration) namesModel(text string) bool {
	if declared.Model == "" {
		return false
	}
	for start := 0; start < len(text); {
		at := strings.Index(text[start:], declared.Model)
		if at < 0 {
			return false
		}
		at += start
		end := at + len(declared.Model)
		before := at == 0 || !modelRune(rune(text[at-1]))
		after := end == len(text) || !modelRune(rune(text[end]))
		if before && after {
			return true
		}
		start = at + 1
	}
	return false
}

// modelRune is a character that continues a model ID.
func modelRune(r rune) bool {
	return r == '.' || r == '_' || r == '-' || r == '/' || r == ':' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// withoutControl drops the control and format characters of line, such as a
// bell or a direction override: they change how a terminal shows the
// characters around them, and one inside a credential would hide it from
// redaction. A tab stays, as the space that it is.
func withoutControl(line string) string {
	return strings.Map(func(r rune) rune {
		if r != '\t' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) {
			return -1
		}
		return r
	}, line)
}

// shortenHome writes home as ~ where it stands as a whole path prefix: not
// inside a longer name, such as the home of a user whose name it begins.
func shortenHome(line, home string) string {
	home = filepath.Clean(home)
	if len(home) < 2 {
		return line
	}
	named := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("._-~", r) }
	var shortened strings.Builder
	for {
		at := strings.Index(line, home)
		if at < 0 {
			break
		}
		shortened.WriteString(line[:at])
		before, _ := utf8.DecodeLastRuneInString(shortened.String())
		after, _ := utf8.DecodeRuneInString(line[at+len(home):])
		if (shortened.Len() > 0 && named(before)) || (at+len(home) < len(line) && named(after)) {
			shortened.WriteString(home)
		} else {
			shortened.WriteString("~")
		}
		line = line[at+len(home):]
	}
	shortened.WriteString(line)
	return shortened.String()
}

type requestFailureError struct {
	message string
	cause   error
}

func (failure requestFailureError) Error() string { return failure.message }

func (failure requestFailureError) Unwrap() error { return failure.cause }

// RequestFailure is a verification request failure with a complete message;
// [errors.Is] still finds its cause.
func RequestFailure(message string, cause error) error {
	return requestFailureError{message: message, cause: cause}
}

// Advice is a client's own explanation of one diagnostic: a failed request
// whose lowercased, redacted diagnostic contains every marker is summarized as
// Summary.
type Advice struct {
	Markers []string
	Summary string
}

// Failure is the verification request failure that names its retry command.
// The client's advice explains its known diagnostics after a timeout and
// before the shared model and authentication summaries.
func Failure(label, client, explicitModel string, diagnostic []byte, cause error, advice []Advice) error {
	detail := verificationFailureSummary(diagnostic, cause, advice)
	return requestFailureError{
		message: fmt.Sprintf("%s minimal verification request failed: %s; run `%s`", label, detail, Command(client, explicitModel)),
		cause:   cause,
	}
}

// Command returns the check that runs one client's session again. A model
// that the check named, as provider/model, stays in it: a session of a named
// model takes its own isolated path, so a retry without --model would check
// another model.
func Command(client, explicitModel string) string {
	command := "aigw check " + client
	if explicitModel != "" {
		command += " --model " + explicitModel
	}
	return command + " --depth client"
}

// verificationFailureSummary is one of AIGW's fixed sentences for a failed
// request. It reads its markers in the client's own text: a redaction takes
// the rest of a line after a credential header, and a marker with it.
func verificationFailureSummary(diagnostic []byte, cause error, advice []Advice) string {
	text := strings.ToLower(string(diagnostic))
	if errors.Is(cause, context.DeadlineExceeded) || strings.Contains(text, "deadline exceeded") || strings.Contains(text, "timed out") {
		return "client verification timed out"
	}
	for _, item := range advice {
		if !slices.ContainsFunc(item.Markers, func(marker string) bool { return !strings.Contains(text, marker) }) {
			return item.Summary
		}
	}
	switch {
	case strings.Contains(text, "unrecognized_model"),
		strings.Contains(text, "not support for model"),
		strings.Contains(text, "model id") && strings.Contains(text, "incorrect"),
		strings.Contains(text, "model") && strings.Contains(text, "unavailable"),
		strings.Contains(text, "model") && strings.Contains(text, "status 503"):
		return "selected model is unavailable through the client or endpoint"
	case strings.Contains(text, "provider auth command"),
		strings.Contains(text, "unauthorized"),
		strings.Contains(text, "authentication"),
		strings.Contains(text, "status 401"):
		return "client or endpoint rejected authentication"
	default:
		return "client process rejected the request; diagnostics suppressed"
	}
}
