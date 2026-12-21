package terminal_test

import (
	"aigw-cli/internal/terminal"
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLoggerWritesOneJSONObjectPerLineWhenOutIsNotATerminal(t *testing.T) {
	t.Setenv("LOG_FORMAT", "")
	var out bytes.Buffer
	terminal.Logger(&out).Error("ci command failed", "error", errors.New("exit status 1"))
	line := strings.TrimSuffix(out.String(), "\n")
	if strings.Contains(line, "\n") {
		t.Fatalf("record is not one line: %q", out.String())
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(line), &record); err != nil {
		t.Fatalf("record is not JSON: %v\n%s", err, out.String())
	}
	if record["level"] != "ERROR" || record["msg"] != "ci command failed" || record["error"] != "exit status 1" {
		t.Fatalf("record = %#v", record)
	}
}

func TestLoggerHonoursLogFormat(t *testing.T) {
	t.Setenv("LOG_FORMAT", "human")
	var out bytes.Buffer
	terminal.Logger(&out).Error("team command failed", "error", errors.New("exit status 1"))
	line := strings.TrimSuffix(out.String(), "\n")
	if json.Valid([]byte(line)) {
		t.Fatalf("LOG_FORMAT=human wrote a JSON record: %q", line)
	}
	if !strings.Contains(line, "level=ERROR") || !strings.Contains(line, `msg="team command failed"`) || !strings.Contains(line, `error="exit status 1"`) {
		t.Fatalf("record = %q", line)
	}
	t.Setenv("LOG_FORMAT", "json")
	out.Reset()
	terminal.Logger(&out).Error("team command failed")
	if !json.Valid([]byte(strings.TrimSpace(out.String()))) {
		t.Fatalf("LOG_FORMAT=json wrote a non-JSON record: %q", out.String())
	}
}

func TestLoggerReadsAnUnknownLogFormatAsUnset(t *testing.T) {
	t.Setenv("LOG_FORMAT", "verbose")
	var out bytes.Buffer
	terminal.Logger(&out).Warn("record")
	if !json.Valid([]byte(strings.TrimSpace(out.String()))) {
		t.Fatalf("unknown LOG_FORMAT did not fall back to JSON: %q", out.String())
	}
}

func TestEnvironmentReadsNameValueEntries(t *testing.T) {
	got := terminal.Environment([]string{"NO_COLOR=", "TERM=xterm", "NOEQUALS"})
	want := map[string]string{"NO_COLOR": "", "TERM": "xterm"}
	if len(got) != len(want) || got["NO_COLOR"] != "" || got["TERM"] != "xterm" {
		t.Fatalf("Environment = %#v, want %#v", got, want)
	}
	if _, ok := got["NOEQUALS"]; ok {
		t.Fatalf("Environment admitted an entry without '=': %#v", got)
	}
}
