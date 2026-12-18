package verification

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestProtocolTimeoutAllowsColdClientStartup(t *testing.T) {
	if ProtocolTimeout < time.Minute {
		t.Fatalf("ProtocolTimeout = %s, want at least %s", ProtocolTimeout, time.Minute)
	}
}

// A client's advice explains its own diagnostics; another client's failure
// with the same diagnostic gets only the shared summary, and a timeout still
// wins over the advice.
func TestFailureAppliesOnlyTheCallersAdvice(t *testing.T) {
	cause := errors.New("launch /Users/operator/private/client: exit status 1")
	diagnostic := []byte(`{"result":"API Error: 400 Tier_Gate: extra inputs are not permitted; token=must-not-leak; /Users/operator/private"}`)
	advice := []Advice{{Markers: []string{"tier_gate", "extra inputs are not permitted"}, Summary: "endpoint rejects the tier gate; disable it and verify again"}}
	if err := Failure("Other", "other", "", diagnostic, cause, nil); strings.Contains(err.Error(), "tier gate") {
		t.Fatalf("a failure without advice applied another client's advice: %v", err)
	}
	err := Failure("Client", "client", "", diagnostic, cause, advice)
	if !strings.Contains(err.Error(), "Client minimal verification request failed: endpoint rejects the tier gate; disable it and verify again; run `aigw check client --depth client`") || !errors.Is(err, cause) {
		t.Fatalf("the caller's advice or cause was lost: %v", err)
	}
	if err := Failure("Client", "client", "", diagnostic, context.DeadlineExceeded, advice); !strings.Contains(err.Error(), "client verification timed out") {
		t.Fatalf("advice outranked a timeout: %v", err)
	}
}

// The summary reads its markers in the client's own text. A redaction would
// take the rest of a line after a header, and the marker with it; the summary
// itself is one of AIGW's fixed sentences and carries none of that text.
func TestFailureReadsItsMarkersBehindACredentialHeader(t *testing.T) {
	cause := errors.New("exit status 1")
	for diagnostic, want := range map[string]string{
		"Authorization: Bearer must-not-leak; request timed out":                         "client verification timed out",
		`error: Authorization: Bearer must-not-leak; body {"code":"unrecognized_model"}`: "selected model is unavailable through the client or endpoint",
		"Proxy-Authorization: Basic must-not-leak model x status 503":                    "selected model is unavailable through the client or endpoint",
		`cookie: session=must-not-leak {"error":"unauthorized"}`:                         "client or endpoint rejected authentication",
		"Authorization: Bearer must-not-leak; nothing that AIGW knows":                   "client process rejected the request; diagnostics suppressed",
	} {
		err := Failure("Client", "client", "", []byte(diagnostic), cause, nil)
		if !strings.Contains(err.Error(), ": "+want+"; run") || strings.Contains(err.Error(), "must-not-leak") {
			t.Errorf("Failure(%q) = %v, want %q", diagnostic, err, want)
		}
	}
}

// A client's diagnostic fails verification only when it names a configuration
// key that the adapter writes for it. AIGW's message and remedy are its own
// and carry none of the client's sentences; every other diagnostic is a
// notice that keeps the client's lines behind the report's door.
func TestDiagnosticFailsOnlyForConfigurationAIGWWrites(t *testing.T) {
	const private = "token=must-not-leak /Users/operator/private"
	declared := Declaration{Label: "Client", Model: "grok-4.7", Keys: OwnedKeys{
		"features.multi_agent", "model", "env.ANTHROPIC_BASE_URL", "ANTHROPIC_BASE_URL",
		"model_providers.aigw.base_url", "model_providers.aigw.wire_api",
	}}
	for name, test := range map[string]struct {
		diagnostic, message, remedy string
		owned                       bool
	}{
		"owned table path": {"`[features].multi_agent` is deprecated. It still controls the V1 fallback. " + private,
			"Client reports the configuration features.multi_agent as deprecated or invalid; verification is incomplete",
			"Correct features.multi_agent in Client's configuration, or replace it as Client advises.", true},
		"owned path in colour": {"\x1b[33m`[features].multi_agent`\x1b[0m is deprecated.",
			"Client reports the configuration features.multi_agent as deprecated or invalid; verification is incomplete",
			"Correct features.multi_agent in Client's configuration, or replace it as Client advises.", true},
		"owned settings key": {"warning: `model` was ignored " + private,
			"Client reports the configuration model as deprecated or invalid; verification is incomplete",
			"Correct model in Client's configuration, or replace it as Client advises.", true},
		// A client names a settings variable by the variable alone, so the
		// declaration carries that form beside the settings path.
		"owned environment variable under its variable name": {"warning: `ANTHROPIC_BASE_URL` is set twice",
			"Client reports the configuration ANTHROPIC_BASE_URL as deprecated or invalid; verification is incomplete",
			"Correct ANTHROPIC_BASE_URL in Client's configuration, or replace it as Client advises.", true},
		"owned environment variable under its settings path": {"warning: `[env].ANTHROPIC_BASE_URL` is set twice",
			"Client reports the configuration env.ANTHROPIC_BASE_URL as deprecated or invalid; verification is incomplete",
			"Correct env.ANTHROPIC_BASE_URL in Client's configuration, or replace it as Client advises.", true},
		"owned provider field": {"warning: `[model_providers.aigw].base_url` is deprecated",
			"Client reports the configuration model_providers.aigw.base_url as deprecated or invalid; verification is incomplete",
			"Correct model_providers.aigw.base_url in Client's configuration, or replace it as Client advises.", true},
		"owned provider request field": {"warning: `[model_providers.aigw].wire_api` is deprecated " + private,
			"Client reports the configuration model_providers.aigw.wire_api as deprecated or invalid; verification is incomplete",
			"Correct model_providers.aigw.wire_api in Client's configuration, or replace it as Client advises.", true},
		"metadata warning on the selected model": {"Model metadata for grok-4.7 not found. Defaulting to fallback metadata; " + private,
			"Client emitted a model-metadata warning about the selected model; native metadata is incomplete and verification is unqualified",
			"Select a model that Client supports, or update Client.", true},
		// Nothing here names a key AIGW writes or the model it selected: each is a notice.
		"general":       {"warning: capability failed " + private, "", "", false},
		"unowned key":   {"`[features].multi_agent_v2` is deprecated " + private, "", "", false},
		"key as prefix": {"warning: `model_provider` is deprecated " + private, "", "", false},
		// A provider request field, or another provider's table, is not a key
		// AIGW writes: the check must not answer for a fault it cannot repair.
		"provider request field alone": {"warning: `wire_api` is set to chat " + private, "", "", false},
		"provider field name alone":    {"warning: `base_url` is deprecated " + private, "", "", false},
		"another provider's table":     {"warning: `[model_providers.native].base_url` is deprecated " + private, "", "", false},
		"prose":                        {"warning: the model stopped responding " + private, "", "", false},
		"value":                        {"API key `sk-live-0123456789abcdef` is deprecated " + private, "", "", false},
		"sentence":                     {"`rm -rf $HOME; echo` is deprecated " + private, "", "", false},
		"outside ticks":                {"warning: model is deprecated " + private, "", "", false},
		"metadata of another":          {"Model metadata for grok-4.70 not found. Defaulting to fallback metadata; " + private, "", "", false},
		"owned key after another model's metadata warning": {"Model metadata for grok-4.70 not found. Defaulting to fallback metadata; " + private + "\nwarning: `model` was ignored",
			"Client reports the configuration model as deprecated or invalid; verification is incomplete",
			"Correct model in Client's configuration, or replace it as Client advises.", true},
		// A progress line that mentions a key is not a complaint about it.
		"progress line naming a key beside a warning": {"warning: Model metadata for grok-4.70 not found. Defaulting to fallback metadata; " + private + "\nINFO: loaded setting `model_provider`",
			"", "", false},
		"ordinary note": {"session_id: 1", "", "", false},
		// The model-metadata warning is judged on the record that carries it.
		"selected model in another record": {"warning: Model metadata for grok-4.70 not found. Defaulting to fallback metadata " + private + "\nwarning: model grok-4.7 cache ready",
			"", "", false},
		"owned warning follows another model's warning": {"warning: Model metadata for grok-4.70 not found. Defaulting to fallback metadata " + private + "\nwarning: `model` was ignored",
			"Client reports the configuration model as deprecated or invalid; verification is incomplete",
			"Correct model in Client's configuration, or replace it as Client advises.", true},
		"descendant of an owned key": {"warning: `env.ANTHROPIC_BASE_URL.path` is deprecated",
			"Client reports the configuration env.ANTHROPIC_BASE_URL as deprecated or invalid; verification is incomplete",
			"Correct env.ANTHROPIC_BASE_URL in Client's configuration, or replace it as Client advises.", true},
	} {
		t.Run(name, func(t *testing.T) {
			notice, failure := Diagnostic(declared, []byte(test.diagnostic))
			if !test.owned {
				if failure != nil {
					t.Fatalf("an unowned diagnostic failed verification: %v", failure)
				}
				if notice == nil || strings.Contains(notice.Message(), "must-not-leak") || strings.Contains(notice.Message(), "token=") {
					t.Fatalf("notice = %v", notice)
				}
				if got := notice.ClientReport(""); got != nil {
					t.Fatalf("a notice without a credential: %q", got)
				}
				return
			}
			if notice != nil {
				t.Fatalf("an owned diagnostic became a notice: %v", notice)
			}
			reported, ok := errors.AsType[reportedError](failure)
			if !ok || reported.Error() != test.message || reported.Remedy() != test.remedy {
				t.Fatalf("message = %q, remedy = %q; want %q, %q", failure, reported.Remedy(), test.message, test.remedy)
			}
		})
	}
}

// One warning that a client prints on every turn is one notice, even when the
// client stamps each print differently, and a check keeps at most NoticeLimit
// of them, so that a verbose client cannot grow the document without bound.
func TestCollectKeepsOneNoticePerWarningAndStopsAtItsLimit(t *testing.T) {
	line := "warning: `vendor_hint` is deprecated"
	notices := Collect(nil,
		&Notice{label: "Codex", output: &line},
		&Notice{label: "Codex", output: new(line)},
		&Notice{label: "Codex", output: new("warning: `vendor_hint` is unrelated to the endpoint")},
	)
	if len(notices) != 2 {
		t.Fatalf("one warning printed twice beside another = %d notices, want 2", len(notices))
	}
	if kept := notices[0].ClientReport(credential); !slices.Equal(kept, []string{line}) {
		t.Fatalf("the notice keeps its own line: %q", kept)
	}
	// A client's own label distinguishes its notices from another client's.
	if mixed := Collect(notices, &Notice{label: "Claude", output: new(line)}); len(mixed) != 3 {
		t.Fatalf("two clients' identical lines = %d notices, want 3", len(mixed))
	}

	var many []*Notice
	for index := range NoticeLimit + 2 {
		many = append(many, &Notice{label: "Codex", output: new(fmt.Sprintf("warning %d differs", index))})
	}
	if kept := Collect(nil, many...); len(kept) != NoticeLimit {
		t.Fatalf("a client with %d warnings kept %d notices, want %d", len(many), len(kept), NoticeLimit)
	}
}

// The declaration matches whole segments, so a client warning about
// `model_provider` does not name the owned `model`, and one that writes a
// bracketed table path names the dotted path.
func TestOwnedKeysMatchWholeSegments(t *testing.T) {
	keys := OwnedKeys{"model", "features.multi_agent"}
	for text, want := range map[string]string{
		"`model` was set":                 "model",
		"`[features].multi_agent` is odd": "features.multi_agent",
		"`model_provider` is deprecated":  "",
		"`models` was listed":             "",
		"`x.model` is deprecated":         "",
		"model was set without backticks": "",
		"`[features]` alone":              "",
	} {
		got, owned := keys.Owns(text)
		if got != want || owned != (want != "") {
			t.Fatalf("Owns(%q) = %q, %v; want %q", text, got, owned, want)
		}
	}
}

// credential is the session's credential in these tests: a value that no
// redaction rule describes.
const credential = "opaque.credential/0001+x"

// clientReport is the report that a client's own text yields, for a reader who
// holds the session's credential. These tests read the report's bounds and
// redaction, which a diagnostic's verdict does not decide.
func clientReport(t *testing.T, text string) []string {
	t.Helper()
	output := text
	return reportedError{output: &output}.ClientReport(credential)
}

// reportOfText is clientReport's body for a loop that reads it as a helper.
func reportOfText(t *testing.T, text *string) []string {
	t.Helper()
	return reportedError{output: text}.ClientReport(credential)
}

// reportOf returns the client's report that err carries, for a reader who
// holds the session's credential.
func reportOf(t *testing.T, err error) []string {
	t.Helper()
	failure, reported := errors.AsType[reportedError](err)
	if !reported {
		t.Fatalf("%v carries no client report", err)
	}
	return failure.ClientReport(credential)
}

// shortHome makes a short directory the home, so that a line which names it
// stays inside the report's bound on every platform.
func shortHome(t *testing.T) string {
	t.Helper()
	home := filepath.Join(string(filepath.Separator)+"home", "operator")
	t.Setenv("HOME", home)
	return home
}

// The report is the client's own lines, for a reader who asks: only the
// marked lines when there are any, at most four distinct ones of at most 300
// characters, without control sequences, control or format characters,
// without the session's credential and the credential forms, and with the
// home directory shortened.
func TestClientReportIsBoundedAndRedacted(t *testing.T) {
	home := shortHome(t)
	long := "error: " + strings.Repeat("é", 400)
	diagnostic := strings.Join([]string{
		"session_id: 1", "progress one", "progress two", "progress three",
		"\x1b[33mwarning:\x1b[0m api_key=must-not-leak read " + home + "/.config/client.toml\x07",
		"warning: api_key=must-not-leak   read\t" + home + "/.config/client.toml",
		long, long,
		"error: 401 for key " + credential + " and sk-live-\x070123456789abcdef",
		"error: \u202edesrever\u200b fourth", "error: fifth",
	}, "\r\n")
	// The report is read from the client's text itself, which is what a
	// failure and a notice each keep: Reported strips the terminal sequences
	// as each of them does before it classifies a line.
	err := fmt.Errorf("wrapped: %w", Reported("Client diagnostic", nil, []byte(diagnostic)))
	report := reportOf(t, err)
	want := []string{
		"warning: api_key=[REDACTED] read ~/.config/client.toml",
		"error: " + strings.Repeat("é", 292) + "…",
		"error: 401 for key [REDACTED] and [REDACTED]",
		"error: desrever fourth",
	}
	if !slices.Equal(report, want) {
		t.Fatalf("report = %q, want %q", report, want)
	}
	if got := utf8.RuneCountInString(report[1]); got != 300 {
		t.Fatalf("a long line has %d characters, want 300", got)
	}
	// However the error is printed, alone, wrapped, joined or inside a value
	// that holds it, it shows its message and never the client's output.
	holder := struct{ cause error }{cause: err}
	for _, value := range []any{err, errors.Unwrap(err), errors.Join(errors.New("cleanup"), err), holder, &holder} {
		shown := fmt.Sprintf("%v %+v %#v %s", value, value, value, value)
		if strings.Contains(shown, "api_key") || strings.Contains(shown, "must-not-leak") || strings.Contains(shown, "desrever") || strings.Contains(shown, credential) {
			t.Fatalf("the error shows its report: %s", shown)
		}
	}
	// A reader cannot change the error's report.
	reportOf(t, err)[0] = "changed"
	if reportOf(t, err)[0] == "changed" {
		t.Fatal("the report is shared with its readers")
	}
}

// A report is redacted with the session's credential or not given: a client
// can print its credential in a form that no rule describes. A client whose
// Token an external credential helper supplies leaves AIGW none.
func TestClientReportNeedsTheSessionsCredential(t *testing.T) {
	failure := reportedError{output: new("warning: rejected key " + credential)}
	for _, none := range []string{"", " \t"} {
		if got := failure.ClientReport(none); got != nil {
			t.Fatalf("a report without a credential: %q", got)
		}
	}
	if got := failure.ClientReport(" " + credential + "\n"); !slices.Equal(got, []string{"warning: rejected key [REDACTED]"}) {
		t.Fatalf("report = %q", got)
	}
}

// A completed session that AIGW does not accept keeps the client's streams,
// in order, as its report: under the same bounds, redaction and credential
// condition as a warning's, with AIGW's message and no remedy.
func TestReportedKeepsTheClientsStreamsAsItsReport(t *testing.T) {
	shortHome(t)
	const message = "Client model response did not return the expected marker"
	err := fmt.Errorf("wrapped: %w", Reported(message, []byte("Hello \x1b[1mthere\x1b[0m, key "+credential+"\n"), nil, []byte("note: retried once\r\n")))
	failure, reported := errors.AsType[reportedError](err)
	if !reported || failure.Error() != message || failure.Remedy() != "" {
		t.Fatalf("message = %q, remedy = %q", failure.Error(), failure.Remedy())
	}
	if got, want := reportOf(t, err), []string{"Hello there, key [REDACTED]", "note: retried once"}; !slices.Equal(got, want) {
		t.Fatalf("report = %q, want %q", got, want)
	}
	if got := failure.ClientReport(""); got != nil {
		t.Fatalf("a report without a credential: %q", got)
	}
	if shown := fmt.Sprintf("%v %+v %#v", err, err, err); strings.Contains(shown, "Hello") || strings.Contains(shown, credential) {
		t.Fatalf("the error shows its report: %s", shown)
	}
	// The lead comes first although a stream carries a marked line, which then
	// takes the rest's place; a sequence cut at the end of the lead does not
	// take the start of the next stream, so the credential stays whole.
	lead := Reported(message, []byte("the answer\x1b["), []byte(credential+" plain"), []byte("warning: retried"))
	if got, want := reportOf(t, lead), []string{"the answer", "warning: retried"}; !slices.Equal(got, want) {
		t.Fatalf("report = %q, want %q", got, want)
	}
	cut := Reported(message, []byte("the answer\x1b["), []byte(credential+" plain"))
	if got, want := reportOf(t, cut), []string{"the answer", "[REDACTED] plain"}; !slices.Equal(got, want) {
		t.Fatalf("report = %q, want %q", got, want)
	}
}

// The credential is cut out whole, although a rule describes a part of it:
// one redaction sees the client's line as the client wrote it.
func TestClientReportRedactsACredentialThatARuleCutsShort(t *testing.T) {
	for name, test := range map[string]struct{ credential, line, want string }{
		"bare key and more": {"sk-live0000000000000000.tail/part+x", "warning: key sk-live0000000000000000.tail/part+x rejected", "warning: key [REDACTED] rejected"},
		"comma in a field":  {"abc123,def456", "warning: token=abc123,def456 rejected", "warning: token=[REDACTED] rejected"},
		"semicolon, bearer": {"abc123;def456", "warning: sent Bearer abc123;def456 twice", "warning: sent Bearer [REDACTED] twice"},
		"url-escaped":       {"a b/c", "warning: GET /v1?k=a+b%2Fc and /v1/a%20b%2Fc", "warning: GET /v1?k=[REDACTED] and /v1/[REDACTED]"},
	} {
		t.Run(name, func(t *testing.T) {
			failure := reportedError{output: new(test.line)}
			if got := failure.ClientReport(test.credential); !slices.Equal(got, []string{test.want}) {
				t.Fatalf("report = %q, want %q", got, test.want)
			}
		})
	}
}

// The client's own line decides whether it is a marked one, and a redaction
// stays on its line: a marker that a rule takes still marks the line, and a
// header at the end of a line does not take the next line with it.
func TestClientReportSelectsMarkedLinesOrTheFirstOnes(t *testing.T) {
	item := new("`[features].multi_agent` is deprecated. It still controls the V1 fallback.\n\n  second  line  \nthird\nfourth\nfifth")
	if got := reportOfText(t, item); !slices.Equal(got, []string{"`[features].multi_agent` is deprecated. It still controls the V1 fallback.", "second line", "third", "fourth"}) {
		t.Fatalf("unmarked report = %q", got)
	}
	if got := clientReport(t, "one\ntwo\nthree\nfour\n"+strings.Repeat("x", 310)+" error: late"); len(got) != 1 || got[0] != strings.Repeat("x", 299)+"…" {
		t.Fatalf("a marker after the bound: report = %q", got)
	}
	if got := clientReport(t, "one\ntwo\nthree\nfour\nfive token: error\nsix"); !slices.Equal(got, []string{"five token: [REDACTED]"}) {
		t.Fatalf("a marker that a redaction takes: report = %q", got)
	}
	if got := clientReport(t, "note Authorization: Bearer\nwarning: capability degraded\nCookie:\nwarning: another"); !slices.Equal(got, []string{"warning: capability degraded", "warning: another"}) {
		t.Fatalf("a header that ends its line: report = %q", got)
	}
	// A marked line stays, although an unmarked one begins with the same 299 characters.
	same := strings.Repeat("y", 299)
	if got := clientReport(t, same+" progress\nother progress\n"+same+" error: late"); !slices.Equal(got, []string{same + "…"}) {
		t.Fatalf("a marked line after its unmarked twin: report = %q", got)
	}
	if got := clientReport(t, ""); len(got) != 0 {
		t.Fatalf("an empty output reports %q", got)
	}
}

// The home directory is shortened only where it stands as a whole path
// prefix: not as the beginning of another user's home, not inside a longer
// path, and not twice in a row. A home that is written with a trailing
// separator is the same home.
func TestClientReportShortensOnlyTheHomeItself(t *testing.T) {
	home := shortHome(t)
	text := "error: read " + home + "2/file, then " + home + ", then /private" + home + "/file, then " + home + "/file, then " + home + home
	want := "error: read " + home + "2/file, then ~, then /private" + home + "/file, then ~/file, then ~" + home
	if got := clientReport(t, text); !slices.Equal(got, []string{want}) {
		t.Fatalf("report = %q, want %q", got, want)
	}
	t.Setenv("HOME", home+string(filepath.Separator))
	if got := clientReport(t, "error: read "+home+"/file"); !slices.Equal(got, []string{"error: read ~/file"}) {
		t.Fatalf("a home with a trailing separator: report = %q", got)
	}
}

// The report keeps at most the bound across the lead and the stream, and a
// line that the lead already shows is not printed again.
func TestClientReportKeepsTheBoundAcrossGroups(t *testing.T) {
	lead := "first\nsecond\nthird"
	got := clientLines(&lead, "first\nwarning: marked one\nwarning: marked two\nwarning: marked three", "session-credential")
	if !slices.Equal(got, []string{"first", "second", "third", "warning: marked one"}) {
		t.Fatalf("report = %q", got)
	}
}
