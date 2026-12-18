package codex

// The tests in this file cover the scheduler helpers' defensive branches:
// malformed TOML, absent and retired keys, ambiguous dotted assignments, and
// table headers with quoting, escapes and trailing text.

import (
	"strings"
	"testing"
)

func TestCodexSchedulerCaptureAndRestoreReadAbsentAndRecordedKeys(t *testing.T) {
	if _, err := captureCodexScheduler("a = [\n"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("captureCodexScheduler of invalid TOML = %v, want a parse error", err)
	}
	if _, err := projectCodexScheduler("a = [\n"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("projectCodexScheduler of invalid TOML = %v, want a parse error", err)
	}
	if _, err := captureCodexSchedulerInto(map[string]*int{}, "a = [\n"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("captureCodexSchedulerInto of invalid TOML = %v, want a parse error", err)
	}
	text := "[agents]\nmax_threads = 4\n"
	captured, err := captureCodexSchedulerInto(map[string]*int{}, text)
	if err != nil {
		t.Fatal(err)
	}
	if captured["agents.max_threads"] == nil || *captured["agents.max_threads"] != 4 {
		t.Errorf("captured agents.max_threads = %v, want 4", captured["agents.max_threads"])
	}
	if captured["agents.max_depth"] != nil {
		t.Errorf("captured absent agents.max_depth = %v, want nil", *captured["agents.max_depth"])
	}
	again, err := captureCodexSchedulerInto(captured, "[agents]\nmax_threads = 9\n")
	if err != nil {
		t.Fatal(err)
	}
	if again["agents.max_threads"] == nil || *again["agents.max_threads"] != 4 {
		t.Errorf("capture of a recorded key changed it to %v, want 4", again["agents.max_threads"])
	}
	restored, err := restoreCodexScheduler(text, map[string]*int{"agents.max_threads": captured["agents.max_threads"]})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(restored, "max_threads = 4") {
		t.Errorf("restored configuration lost its recorded value:\n%s", restored)
	}
}

func TestCodexSchedulerValidationReadsKeysAndRetiredAliases(t *testing.T) {
	if err := validateCodexScheduler("a = [\n"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("validateCodexScheduler of invalid TOML = %v, want a parse error", err)
	}
	if err := validateCodexScheduler("[agents]\nmax_threads = 1\n"); err == nil || !strings.Contains(err.Error(), "does not match AIGW") {
		t.Errorf("validateCodexScheduler of a wrong value = %v, want a mismatch error", err)
	}
	retired := strings.Replace(projectedSchedulerFixture(), "max_depth = 1\n", "max_depth = 1\nmax_concurrent_threads_per_session = 3\n", 1)
	if err := validateCodexScheduler(retired); err == nil || !strings.Contains(err.Error(), "retired but present") {
		t.Errorf("validateCodexScheduler of a retired key = %v, want a retired-key error", err)
	}
	if present, err := codexKeyPresent("[agents]\nmax_threads = 4\n", "features", "x"); err != nil || present {
		t.Errorf("codexKeyPresent of an absent table = %v, %v; want false, nil", present, err)
	}
	if _, err := codexKeyPresent("a = [\n", "agents", "max_threads"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("codexKeyPresent of invalid TOML = %v, want a parse error", err)
	}
	if _, _, err := codexIntegerKey("a = [\n", "agents", "max_threads"); err == nil || !strings.Contains(err.Error(), "parse Codex config") {
		t.Errorf("codexIntegerKey of invalid TOML = %v, want a parse error", err)
	}
	if value, present, err := codexIntegerKey("[agents]\nmax_threads = 4\n", "agents", "max_depth"); err != nil || present || value != 0 {
		t.Errorf("codexIntegerKey of an absent key = %d, %v, %v; want 0, false, nil", value, present, err)
	}
	if _, present, err := codexIntegerKey("[agents]\nmax_threads = 'four'\n", "agents", "max_threads"); err == nil || !present || !strings.Contains(err.Error(), "is not an integer") {
		t.Errorf("codexIntegerKey of a string = %v, %v; want a non-integer error", present, err)
	}
}

func TestCodexSchedulerHashAndOwnershipRejectDrift(t *testing.T) {
	if got := codexSchedulerHash(""); !strings.Contains(got, "") || got == "" {
		t.Error("codexSchedulerHash of empty text = empty, want a digest")
	}
	withRetired := strings.Replace(projectedSchedulerFixture(), "max_depth = 1\n", "max_depth = 1\nmax_concurrent_threads_per_session = 3\n", 1)
	if codexSchedulerHash(withRetired) == codexSchedulerHash(projectedSchedulerFixture()) {
		t.Error("codexSchedulerHash ignored a present retired key")
	}
	state := codexState{ProjectedSchedulerHash: "wrong"}
	if err := validateCodexSchedulerOwnership(state, projectedSchedulerFixture()); err == nil || !strings.Contains(err.Error(), "scheduler keys changed") {
		t.Errorf("validateCodexSchedulerOwnership of a wrong hash = %v, want a conflict", err)
	}
	state = codexState{
		ProjectedSchedulerHash: codexSchedulerHash(projectedSchedulerFixture()),
		OriginalScheduler:      map[string]*int{"agents.unknown": nil},
	}
	if err := validateCodexSchedulerOwnership(state, projectedSchedulerFixture()); err == nil || !strings.Contains(err.Error(), "invalid Codex scheduler state key") {
		t.Errorf("validateCodexSchedulerOwnership of an unknown state key = %v, want a conflict", err)
	}
	if err := validateCodexSchedulerState(map[string]*int{}); err == nil || !strings.Contains(err.Error(), "incomplete Codex scheduler state") {
		t.Errorf("validateCodexSchedulerState of an empty state = %v, want an incomplete error", err)
	}
}

func TestCodexDottedHelpersReadRootAssignments(t *testing.T) {
	if _, _, err := codexTableBounds("a = [\n", "agents"); err == nil || !strings.Contains(err.Error(), "parse Codex scheduler table") {
		t.Errorf("codexTableBounds of invalid TOML = %v, want a parse error", err)
	}
	if _, _, err := codexTableBounds("[agents]\nmax_threads = 1\n[agents]\nmax_depth = 2\n", "agents"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("codexTableBounds of a repeated table = %v, want an ambiguous error", err)
	}
	if _, err := codexDottedTableEnd("a = [\n", "agents"); err == nil || !strings.Contains(err.Error(), "parse Codex scheduler key") {
		t.Errorf("codexDottedTableEnd of invalid TOML = %v, want a parse error", err)
	}
	dotted := "agents.max_threads = 4\nagents.max_depth = 2\n[other]\nx = 1\n"
	if end, err := codexDottedTableEnd(dotted, "agents"); err != nil || end != len("agents.max_threads = 4\nagents.max_depth = 2\n") {
		t.Errorf("codexDottedTableEnd = %d, %v; want the end of the second dotted line", end, err)
	}
	if end, err := codexDottedTableEnd("agents.max_threads = 4", "agents"); err != nil || end != len("agents.max_threads = 4") {
		t.Errorf("codexDottedTableEnd without a trailing newline = %d, %v; want the end of the text", end, err)
	}
	if end, err := codexDottedTableEnd("[agents]\nmax_threads = 4\n", "agents"); err != nil || end != -1 {
		t.Errorf("codexDottedTableEnd of a table header = %d, %v; want -1", end, err)
	}
	if _, _, _, err := codexDottedKeyBounds("a = [\n", "agents", "max_threads"); err == nil || !strings.Contains(err.Error(), "parse Codex scheduler key") {
		t.Errorf("codexDottedKeyBounds of invalid TOML = %v, want a parse error", err)
	}
	if _, _, _, err := codexDottedKeyBounds("agents.max_threads = 1\nagents.max_threads = 2\n", "agents", "max_threads"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("codexDottedKeyBounds of a repeated key = %v, want an ambiguous error", err)
	}
	crlf := "agents.max_threads = 4\r\n"
	if start, valueEnd, end, err := codexDottedKeyBounds(crlf, "agents", "max_threads"); err != nil || start != 0 || valueEnd != len("agents.max_threads = 4") || end != len("agents.max_threads = 4") {
		t.Errorf("codexDottedKeyBounds of CRLF = %d, %d, %d, %v; want the line without its CR", start, valueEnd, end, err)
	}
	if start, valueEnd, end, err := codexDottedKeyBounds("agents.max_threads = 4", "agents", "max_threads"); err != nil || start != 0 || valueEnd != len("agents.max_threads = 4") || end != len("agents.max_threads = 4") {
		t.Errorf("codexDottedKeyBounds without a trailing newline = %d, %d, %d, %v", start, valueEnd, end, err)
	}
}

func TestCodexDottedTrailingCommentKeepsOnlyTheUsersNote(t *testing.T) {
	for suffix, want := range map[string]string{
		"":                          "",
		" # managed by AIGW":        "",
		" # user note":              " # user note",
		" # managed by AIGW # user": " # user",
	} {
		if got := codexDottedTrailingComment(suffix); got != want {
			t.Errorf("codexDottedTrailingComment(%q) = %q, want %q", suffix, got, want)
		}
	}
}

func TestCodexTableAssignmentEdgeForms(t *testing.T) {
	if got, err := setCodexTableAssignment("[agents]", "agents", "max_threads", "max_threads = 4"); err != nil || got != "[agents]\nmax_threads = 4\n" {
		t.Errorf("setCodexTableAssignment of a header without newline = %q, %v", got, err)
	}
	if got, err := setCodexTableAssignment("[agents]", "agents", "max_threads", ""); err != nil || got != "[agents]" {
		t.Errorf("setCodexTableAssignment removing from a header without newline = %q, %v", got, err)
	}
	if _, err := setCodexTableAssignment("a = [\n", "agents", "max_threads", "max_threads = 4"); err == nil {
		t.Error("setCodexTableAssignment of invalid TOML = nil, want an error")
	}
	if _, err := setCodexDottedTableAssignment("a = [\n", "agents", "max_threads", "max_threads = 4"); err == nil {
		t.Error("setCodexDottedTableAssignment of invalid TOML = nil, want an error")
	}
	if got, err := setCodexTableAssignment("agents.max_threads = 4", "agents", "max_depth", "max_depth = 2"); err != nil || got != "agents.max_threads = 4\nagents.max_depth = 2\n" {
		t.Errorf("setCodexTableAssignment beside a dotted key at EOF = %q, %v", got, err)
	}
	if got, err := removeEmptyCodexTable("[agents] # keep\n", "agents"); err != nil || got != "[agents] # keep\n" {
		t.Errorf("removeEmptyCodexTable of a commented header = %q, %v; want it kept", got, err)
	}
}

func TestCodexTableHeaderKeptReadsQuotesAndEscapes(t *testing.T) {
	for line, want := range map[string]bool{
		"[agents]":            false,
		"[agents] # note":     true,
		"  [[agents]] # note": true,
		"[[agents]]":          false,
		`["a\"b]"] # note`:    true,
		`["a]b"]`:             false,
		`['a]b']`:             false,
		`["unclosed] # note`:  false,
		`[agents] `:           false,
	} {
		if got := codexTableHeaderKept(line); got != want {
			t.Errorf("codexTableHeaderKept(%q) = %v, want %v", line, got, want)
		}
	}
}
