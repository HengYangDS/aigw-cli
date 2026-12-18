package verification

// The tests in this file cover the verification helpers' defensive branches:
// bounded reads, model-name boundaries, home shortening and the fixed failure
// summaries.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadBoundedFileReadsAndRefuses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(path, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, err := ReadBoundedFile(path, 2); err != nil || string(data) != "ok" {
		t.Errorf("ReadBoundedFile within limit = %q, %v; want ok", data, err)
	}
	if _, err := ReadBoundedFile(path, 1); err == nil || !strings.Contains(err.Error(), "exceeds 1 bytes") {
		t.Errorf("ReadBoundedFile over limit = %v, want an exceeds error", err)
	}
	if _, err := ReadBoundedFile(t.TempDir(), 10); err == nil {
		t.Error("ReadBoundedFile of a directory = nil, want a read error")
	}
}

func TestClientReportWithoutOutputIsEmpty(t *testing.T) {
	if got := (reportedError{message: "failed"}).ClientReport("credential"); got != nil {
		t.Errorf("ClientReport without output = %v, want nil", got)
	}
}

func TestNamesModelNeedsABoundedOccurrence(t *testing.T) {
	for _, item := range []struct {
		name, model, text string
		want              bool
	}{
		{name: "empty model", model: "", text: "any model", want: false},
		{name: "repeated characters", model: "a", text: "aa", want: false},
		{name: "whole text", model: "a", text: "a", want: true},
		{name: "bounded run", model: "grok-4.7", text: "model grok-4.7 ready", want: true},
		{name: "longer run", model: "grok-4.7", text: "grok-4.70", want: false},
	} {
		t.Run(item.name, func(t *testing.T) {
			if got := (Declaration{Model: item.model}).namesModel(item.text); got != item.want {
				t.Fatalf("namesModel(%q) = %v, want %v", item.text, got, item.want)
			}
		})
	}
}

func TestShortenHomeLeavesARootHomeAlone(t *testing.T) {
	if got := shortenHome("/tmp/report", "/"); got != "/tmp/report" {
		t.Errorf("shortenHome with a root home = %q, want it unchanged", got)
	}
}

func TestCommandAndFailureSummariesNameTheirCause(t *testing.T) {
	if got := Command("client", "provider/model"); got != "aigw check client --model provider/model --depth client" {
		t.Errorf("Command with a model = %q", got)
	}
	advice := []Advice{{Markers: []string{"tier_gate", "extra inputs"}, Summary: "endpoint rejects the tier gate"}}
	if got := verificationFailureSummary([]byte("Tier_Gate: extra inputs are not permitted"), nil, advice); got != advice[0].Summary {
		t.Errorf("verificationFailureSummary with matching advice = %q, want %q", got, advice[0].Summary)
	}
	for diagnostic, want := range map[string]string{
		`{"error":"model x status 503"}`: "selected model is unavailable through the client or endpoint",
		`{"error":"status 401"}`:         "client or endpoint rejected authentication",
	} {
		if got := verificationFailureSummary([]byte(diagnostic), nil, nil); got != want {
			t.Errorf("verificationFailureSummary(%s) = %q, want %q", diagnostic, got, want)
		}
	}
}
