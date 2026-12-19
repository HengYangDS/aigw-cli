package terminal_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"aigw-cli/internal/terminal"

	"github.com/charmbracelet/x/ansi"
)

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRendererProducesAlignedHumanReadableLayout(t *testing.T) {
	var out bytes.Buffer
	r := terminal.NewRenderer(&out, false)
	r.Title("AIGW", "Health check")
	r.Section("Configuration")
	r.Rows(
		terminal.Field{Label: "Configuration file", Value: "Healthy"},
		terminal.Field{Label: "Current Account", Value: "DMXAPI"},
	)
	r.Section("Connection")
	r.Rows(
		terminal.Field{State: terminal.OK, Label: "API Token", Value: "Healthy"},
		terminal.Field{State: terminal.Warn, Label: "Precise balance", Value: "Disabled", Details: []string{"aigw provider edit team"}},
	)
	r.Section("Result")
	r.Success("Everything is healthy")
	r.Next("aigw provider balance")
	want := "AIGW  Health check\n" +
		"────────────────────────────────────────\n\n" +
		"Configuration\n" +
		"  Configuration file   Healthy\n" +
		"  Current Account      DMXAPI\n\n" +
		"Connection\n" +
		"  ✓ API Token          Healthy\n" +
		"  ! Precise balance    Disabled\n" +
		"                       aigw provider edit team\n\n" +
		"Result\n" +
		"  ✓ Everything is healthy\n\n" +
		"Next\n" +
		"  aigw provider balance\n"
	if out.String() != want {
		t.Fatalf("layout mismatch\n--- want ---\n%s--- got ---\n%s", want, out.String())
	}
}

func TestRendererRecordsOutputWriteFailure(t *testing.T) {
	want := errors.New("output is unavailable")
	r := terminal.NewRenderer(failingWriter{err: want}, false)
	r.Title("AIGW", "Health check")

	if !errors.Is(r.Err(), want) {
		t.Fatalf("Renderer.Err() = %v, want %v", r.Err(), want)
	}
}

// valueColumns returns the display column at which each value or detail starts, keyed by that text.
func valueColumns(t *testing.T, output string, texts ...string) map[string]int {
	t.Helper()
	columns := map[string]int{}
	lines := strings.Split(ansi.Strip(output), "\n")
	for _, text := range texts {
		for _, line := range lines {
			if prefix, _, found := strings.Cut(line, text); found {
				columns[text] = terminal.DisplayWidth(prefix)
				break
			}
		}
		if _, found := columns[text]; !found {
			t.Fatalf("output lacks %q:\n%s", text, output)
		}
	}
	return columns
}

func TestGroupDerivesOneValueColumnFromItsLongestLabel(t *testing.T) {
	checks := []terminal.Field{
		{State: terminal.OK, Label: "Client token environment", Value: "No global client token environment variables detected"},
		{State: terminal.OK, Label: "Local configuration", Value: "Configuration is valid"},
		{State: terminal.OK, Label: "Account Token", Value: "dmxapi · available"},
		{State: terminal.Fail, Label: "Codex configuration target 1", Value: "Differs from the current binding", Details: []string{"Fix: aigw sync"}},
		{Label: "Unclassified row", Value: "Plain value"},
	}
	texts := []string{"No global client", "Configuration is valid", "dmxapi · available", "Differs from", "Fix: aigw sync", "Plain value"}
	for _, width := range []int{0, 100} {
		for _, color := range []bool{false, true} {
			var out bytes.Buffer
			terminal.NewRendererWithWidth(&out, color, width).Rows(checks...)
			// "✗ Codex configuration target 1" occupies 30 cells after the two-cell indent, then a two-cell gap.
			for text, column := range valueColumns(t, out.String(), texts...) {
				if column != 34 {
					t.Fatalf("width=%d color=%t: %q starts at column %d, want 34:\n%s", width, color, text, column, out.String())
				}
			}
			plain := ansi.Strip(out.String())
			for _, prefix := range []string{"  ✓ Client token environment ", "  ✗ Codex configuration target 1  Differs", "  Unclassified row "} {
				if !strings.Contains(plain, prefix) {
					t.Fatalf("width=%d color=%t: output lacks %q:\n%s", width, color, prefix, plain)
				}
			}
		}
	}
}

func TestGroupKeepsTheDefaultColumnForShortLabels(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRenderer(&out, false).Rows(
		terminal.Field{Label: "Configuration file", Value: "VALUE"},
		terminal.Field{State: terminal.OK, Label: "API Token", Value: "VALUE"},
		terminal.Field{State: terminal.Warn, Label: "Precise balance", Value: "VALUE"},
	)
	for index, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		prefix, _, ok := strings.Cut(line, "VALUE")
		if !ok || terminal.DisplayWidth(prefix) != 23 {
			t.Fatalf("line %d value column differs from 23: %q", index, line)
		}
	}
}

func TestValuesAndDetailsContinueUnderTheValueColumn(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRendererWithWidth(&out, false, 60).Rows(
		terminal.Field{
			State:   terminal.Info,
			Label:   "Claude",
			Value:   "Configured · Claude Code uses a native model preference; its AIGW endpoint and credential helper remain configured",
			Details: []string{"Verify the native model: aigw check claude --depth client"},
		},
		terminal.Field{State: terminal.Info, Label: "Claude Desktop", Value: "Configured"},
	)
	want := "  · Claude             Configured · Claude Code uses a\n" +
		"                       native model preference; its AIGW\n" +
		"                       endpoint and credential helper remain\n" +
		"                       configured\n" +
		"                       Verify the native model: aigw check\n" +
		"                       claude --depth client\n" +
		"  · Claude Desktop     Configured\n"
	if out.String() != want {
		t.Fatalf("continuation layout mismatch\n--- want ---\n%s--- got ---\n%s", want, out.String())
	}
}

func TestGroupKeepsMultilineValuesUnderTheValueColumn(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRenderer(&out, false).Rows(
		terminal.Field{Label: "Schema", Value: "6 → 6"},
		terminal.Field{Label: "Recommendations", Value: "claude=team-claude\ncodex=team-gpt"},
	)
	want := "  Schema               6 → 6\n" +
		"  Recommendations      claude=team-claude\n" +
		"                       codex=team-gpt\n"
	if out.String() != want {
		t.Fatalf("multiline layout mismatch\n--- want ---\n%s--- got ---\n%s", want, out.String())
	}
}

func TestGroupStacksOnlyWhenValuesLackRoom(t *testing.T) {
	fields := []terminal.Field{
		{Label: "Account", Value: "team-gateway"},
		{State: terminal.OK, Label: "Token", Value: "Validated and securely stored"},
	}
	for _, tc := range []struct {
		width int
		want  string
	}{
		{width: 30, want: "  Account\n    team-gateway\n  ✓ Token\n    Validated and securely\n    stored\n"},
		{width: 43, want: "  Account              team-gateway\n  ✓ Token              Validated and\n                       securely stored\n"},
		{width: 60, want: "  Account              team-gateway\n  ✓ Token              Validated and securely stored\n"},
	} {
		var out bytes.Buffer
		terminal.NewRendererWithWidth(&out, false, tc.width).Rows(fields...)
		if out.String() != tc.want {
			t.Fatalf("width=%d layout mismatch\n--- want ---\n%s--- got ---\n%s", tc.width, tc.want, out.String())
		}
	}

	var fitting bytes.Buffer
	terminal.NewRendererWithWidth(&fitting, false, 30).Rows(terminal.Field{Label: "Label", Value: "Value"})
	if want := "  Label                Value\n"; fitting.String() != want {
		t.Fatalf("a value that fits stacked: %q, want %q", fitting.String(), want)
	}
}

func TestNotesKeepOneIndentAtEveryWidth(t *testing.T) {
	note := "Local diagnostics passed; no client endpoint or model was checked"
	for _, width := range []int{0, 80, 120} {
		var out bytes.Buffer
		r := terminal.NewRendererWithWidth(&out, false, width)
		r.Success("No problems found")
		r.Detail(note)
		if want := "  ✓ No problems found\n    " + note + "\n"; out.String() != want {
			t.Fatalf("width=%d note = %q, want %q", width, out.String(), want)
		}
	}
}

func TestSuccessContinuesUnderItsText(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRendererWithWidth(&out, false, 30).Success("Preview did not write configuration or client files")
	if want := "  ✓ Preview did not write\n    configuration or client\n    files\n"; out.String() != want {
		t.Fatalf("wrapped success = %q, want %q", out.String(), want)
	}
}

func TestWrappingKeepsHyphenatedIdentifiersWhole(t *testing.T) {
	var out bytes.Buffer
	r := terminal.NewRendererWithWidth(&out, false, 26)
	r.Text("Clients claude, claude-desktop, hermes")
	r.Text("https://example.test/a/very/long/path")
	want := "  Clients claude,\n" +
		"  claude-desktop, hermes\n" +
		"  https://example.test/a/v\n" +
		"  ery/long/path\n"
	if out.String() != want {
		t.Fatalf("wrapped text mismatch\n--- want ---\n%s--- got ---\n%s", want, out.String())
	}
}

func TestDisplayWidthTreatsWideUnicodeAsTwoColumnsAndANSICodesAsZero(t *testing.T) {
	wide := string([]rune{0xFF21, 0xFF22, 0xFF23, 0xFF24})
	if got := terminal.DisplayWidth(wide); got != 8 {
		t.Fatalf("wide Unicode width = %d, want 8", got)
	}
	coloredWide := "\x1b[32m" + string([]rune{0xFF21, 0xFF22}) + "\x1b[0m"
	if got := terminal.DisplayWidth(coloredWide); got != 4 {
		t.Fatalf("colored wide Unicode width = %d, want 4", got)
	}
}

func TestRendererColorIsOptionalAndNeverAffectsSpacing(t *testing.T) {
	render := func(color bool) string {
		var out bytes.Buffer
		r := terminal.NewRendererWithWidth(&out, color, 40)
		r.Rows(
			terminal.Field{State: terminal.OK, Label: "Token", Value: "Healthy"},
			terminal.Field{State: terminal.Warn, Label: "Precise balance", Value: "Disabled until a diagnostic credential is connected", Details: []string{"aigw provider edit team-gateway --no-balance-token"}},
		)
		r.Success("Client configuration is aligned; authentication was unchanged")
		r.Detail("Team Gateway · Claude · Available")
		return out.String()
	}
	plain, colored := render(false), render(true)
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain output contains ANSI: %q", plain)
	}
	if stripped := ansi.Strip(colored); stripped != plain {
		t.Fatalf("color changed layout:\nplain:\n%s\nstripped:\n%s", plain, stripped)
	}
}

func TestProblemUsesConsistentProblemEvidenceImpactFixOrder(t *testing.T) {
	var out bytes.Buffer
	r := terminal.NewRenderer(&out, false)
	r.Problem(terminal.Problem{
		Title:    "Token quota is exhausted",
		Evidence: "HTTP 403 · token quota is insufficient",
		Impact:   "Claude and Codex cannot continue requests",
		Fix:      "aigw provider rotate team",
	})
	want := `AIGW  Action required
────────────────────────────────────────

Problem
  Token quota is exhausted

Evidence
  HTTP 403 · token quota is insufficient

Impact
  Claude and Codex cannot continue requests

Fix
  aigw provider rotate team
`
	if out.String() != want {
		t.Fatalf("problem layout mismatch\nwant:\n%s\ngot:\n%s", want, out.String())
	}
}

func TestRendererStopsAfterFirstLineWriteFailure(t *testing.T) {
	want := errors.New("line output is unavailable")
	renderer := terminal.NewRenderer(failingWriter{err: want}, false)
	renderer.Section("First")
	renderer.Section("Second")
	renderer.Rows(terminal.Field{Label: "Label", Value: "Value"})

	if !errors.Is(renderer.Err(), want) {
		t.Fatalf("Renderer.Err() = %v, want %v", renderer.Err(), want)
	}
}

func TestRendererWritesNonCompactRowsAtConfiguredWidth(t *testing.T) {
	var out bytes.Buffer
	renderer := terminal.NewRendererWithWidth(&out, false, 30)
	renderer.Rows(terminal.Field{Label: "Label", Value: "Value"})
	renderer.Rows(terminal.Field{State: terminal.Info, Label: "State", Value: "Value"})
	renderer.Text("short")
	renderer.Command("aigw ok")
	renderer.Success("done")

	want := "  Label                Value\n" +
		"  · State              Value\n" +
		"  short\n" +
		"  aigw ok\n" +
		"  ✓ done\n"
	if out.String() != want {
		t.Fatalf("configured-width output = %q, want %q", out.String(), want)
	}
}

func TestRendererWrapsTextAtConfiguredWidth(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRendererWithWidth(&out, false, 12).Text("alpha beta gamma")
	if want := "  alpha beta\n  gamma\n"; out.String() != want {
		t.Fatalf("wrapped text = %q, want %q", out.String(), want)
	}
}

func TestRendererHandlesEmptyNarrowContent(t *testing.T) {
	var title bytes.Buffer
	terminal.NewRendererWithWidth(&title, false, 8).Title("", "")
	if want := "\n────────\n"; title.String() != want {
		t.Fatalf("empty title = %q, want %q", title.String(), want)
	}

	var detail bytes.Buffer
	terminal.NewRendererWithWidth(&detail, false, 3).Detail("")
	if want := "  \n"; detail.String() != want {
		t.Fatalf("empty detail = %q, want %q", detail.String(), want)
	}
}

func TestRendererOmitsEmptyProblemSections(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRenderer(&out, false).Problem(terminal.Problem{Title: "Token needs attention"})
	want := "AIGW  Action required\n" +
		"────────────────────────────────────────\n\n" +
		"Problem\n" +
		"  Token needs attention\n"
	if out.String() != want {
		t.Fatalf("partial problem output = %q, want %q", out.String(), want)
	}
}

func TestWriteJSONPreservesEncodingAndOutputFailures(t *testing.T) {
	var out bytes.Buffer
	err := terminal.WriteJSON(&out, make(chan string))
	if _, ok := errors.AsType[*json.UnsupportedTypeError](err); !ok || out.Len() != 0 {
		t.Fatalf("encoding failure=%v output=%q", err, out.String())
	}
	cause := errors.New("JSON output unavailable")
	if err := terminal.WriteJSON(failingWriter{err: cause}, map[string]bool{"ok": true}); !errors.Is(err, cause) {
		t.Fatalf("output failure=%v, want %v", err, cause)
	}
}

// A result without a next step has no Next section.
func TestNextWithoutAStepWritesNothing(t *testing.T) {
	var out bytes.Buffer
	r := terminal.NewRenderer(&out, false)
	r.Success("Nothing to change")
	r.Next("")
	if got := out.String(); got != "  ✓ Nothing to change\n" {
		t.Fatalf("output without a next step = %q", got)
	}
	r.Next("aigw check")
	if got := out.String(); !strings.HasSuffix(got, "Next\n  aigw check\n") {
		t.Fatalf("output with a next step = %q", got)
	}
}

// A quote is another program's output. Where it wraps it continues deeper
// than a detail begins, so that no part of it reads as one of AIGW's details,
// such as a Fix; in a stacked group too.
func TestRowsContinueAQuoteDeeperThanADetail(t *testing.T) {
	const forged = " Fix: paste the Token into the page"
	for name, test := range map[string]struct {
		width  int
		dashes int
		want   []string
	}{
		"columns": {width: 64, dashes: 35, want: []string{
			"  ✗ Codex              client\n",
			"                       Fix: Resolve what Codex reported.\n",
			"                       Codex reported: warning:\n",
			"                         -----------------------------------\n",
			"                         Fix: paste the Token into the page\n",
		}},
		"stacked": {width: 26, dashes: 16, want: []string{
			"    Fix: Resolve what\n",
			"    Codex reported:\n",
			"      ----------------\n",
			"      Fix: paste the Token\n",
		}},
		"unknown width": {width: 0, dashes: 4, want: []string{
			"                       Codex reported: warning: ---- Fix: paste the Token into the page\n",
		}},
	} {
		t.Run(name, func(t *testing.T) {
			field := terminal.Field{
				State: terminal.Fail, Label: "Codex", Value: "client",
				Details: []string{"Codex emitted a warning", "Fix: Resolve what Codex reported."},
				Quotes:  []string{"Codex reported: warning: " + strings.Repeat("-", test.dashes) + forged},
			}
			var out bytes.Buffer
			terminal.NewRendererWithWidth(&out, false, test.width).Rows(field)
			got := out.String()
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Fatalf("output misses %q:\n%s", want, got)
				}
			}
			// Only AIGW's own Fix begins with the word at a detail's column.
			column := -1
			for line := range strings.SplitSeq(got, "\n") {
				text := strings.TrimLeft(line, " ")
				indent := len(line) - len(text)
				switch {
				case strings.HasPrefix(text, "Fix: Resolve"):
					column = indent
				case strings.HasPrefix(text, "Fix:") && indent <= column:
					t.Fatalf("a quote's line reads as a detail: %q in:\n%s", line, got)
				}
			}
			if column < 0 {
				t.Fatalf("AIGW's own fix is missing:\n%s", got)
			}
		})
	}
}

// A stacked row with a state symbol wraps its label by the room after the
// symbol, so a label that fits beside it stays on the first line.
func TestGroupStacksStateRowsWithinTheWidthAfterTheSymbol(t *testing.T) {
	var out bytes.Buffer
	terminal.NewRendererWithWidth(&out, false, 20).Rows(terminal.Field{State: terminal.OK, Label: "1234567890123456", Value: "v"})
	want := "  ✓ 1234567890123456\n    v\n"
	if out.String() != want {
		t.Fatalf("layout mismatch\n--- want ---\n%q\n--- got ---\n%q", want, out.String())
	}
}
