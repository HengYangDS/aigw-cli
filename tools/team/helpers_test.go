package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aigw-cli/internal/domain"
)

// TestVerifyOrWrite covers both halves of the build's last step: a check that
// compares, and a write that replaces the shipped file.
func TestVerifyOrWrite(t *testing.T) {
	target := filepath.Join(t.TempDir(), "team.toml")
	if err := os.WriteFile(target, []byte("a = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := verifyOrWrite(target, []byte("a = 1\n"), true, &out); err != nil {
		t.Fatalf("check of a matching file: %v", err)
	}
	if !strings.Contains(out.String(), "matches the projection") {
		t.Errorf("check output = %q", out.String())
	}

	out.Reset()
	if err := verifyOrWrite(target, []byte("a = 2\n"), true, &out); err == nil {
		t.Fatal("a check of a differing file passed")
	}

	out.Reset()
	if err := verifyOrWrite(target, []byte("a = 2\n"), false, &out); err != nil {
		t.Fatalf("write: %v", err)
	}
	written, err := os.ReadFile(target)
	if err != nil || string(written) != "a = 2\n" {
		t.Errorf("written = %q, %v", written, err)
	}
	if !strings.Contains(out.String(), "wrote") {
		t.Errorf("write output = %q", out.String())
	}
}

// TestFirstDifference names the first line that differs, and a length that
// differs after every shared line.
func TestFirstDifference(t *testing.T) {
	if got := firstDifference([]byte("a\nb\n"), []byte("a\nc\n")); !strings.Contains(got, "line 2") {
		t.Errorf("differing line = %q", got)
	}
	if got := firstDifference([]byte("a\nb\n\n"), []byte("a\nb\n")); !strings.Contains(got, "shipped file has") {
		t.Errorf("differing length = %q", got)
	}
}

// TestContainsFold matches a protocol or client name without case.
func TestContainsFold(t *testing.T) {
	if !containsFold([]string{"anthropic", "CHAT"}, "chat") {
		t.Error("did not match ignoring case")
	}
	if containsFold([]string{"chat"}, "anthropic") {
		t.Error("matched an absent value")
	}
}

// TestFailureOf prefers the document's own error, then the first client
// problem, and returns nothing when the check reported none.
func TestFailureOf(t *testing.T) {
	if got := failureOf(checkDocument{Error: "top"}); got != "top" {
		t.Errorf("document error = %q", got)
	}
	doc := checkDocument{Clients: []checkClient{{Failure: &checkFailure{Problem: "client"}}}}
	if got := failureOf(doc); got != "client" {
		t.Errorf("client failure = %q", got)
	}
	if got := failureOf(checkDocument{}); got != "" {
		t.Errorf("no failure = %q", got)
	}
}

// TestClientsFor returns the declared clients that speak a model's protocol,
// in declaration order, and refuses a model that none speaks.
func TestClientsFor(t *testing.T) {
	curation := Curation{Clients: []CurationClient{
		{ID: "hermes", Protocols: []string{"chat"}},
		{ID: "codex", Protocols: []string{"responses"}},
	}}
	got, err := clientsFor(ModelDefinition{Provider: "p", ID: "m", Protocols: []string{"chat"}}, curation)
	if err != nil || !slices.Equal(got, []string{"hermes"}) {
		t.Fatalf("clients = %v, %v", got, err)
	}
	if _, err := clientsFor(ModelDefinition{Provider: "p", ID: "m", Protocols: []string{"anthropic"}}, curation); err == nil {
		t.Fatal("a model no declared client speaks was accepted")
	}
}

// TestCapabilities carries a hold's declared capabilities, collapses repeats,
// and refuses an unknown capability or one its protocol does not admit.
func TestCapabilities(t *testing.T) {
	hold := CurationHold{
		Provider:     "p",
		Protocols:    []string{"anthropic"},
		Capabilities: map[string][]string{"anthropic": {"tool_search", "tool_search"}},
	}
	got, err := capabilitiesFor(hold, domain.ProtocolAnthropic)
	if err != nil || !slices.Equal(got, []domain.Capability{domain.CapabilityToolSearch}) {
		t.Fatalf("capabilities = %v, %v", got, err)
	}
	if err := validateCapabilities(hold, []domain.EndpointProtocol{domain.ProtocolAnthropic}); err != nil {
		t.Fatalf("validate: %v", err)
	}

	undeclared := CurationHold{Capabilities: map[string][]string{"responses": nil}}
	if err := validateCapabilities(undeclared, []domain.EndpointProtocol{domain.ProtocolAnthropic}); err == nil {
		t.Fatal("a capability key on an undeclared protocol was accepted")
	}
	unknown := CurationHold{Capabilities: map[string][]string{"anthropic": {"nope"}}}
	if _, err := capabilitiesFor(unknown, domain.ProtocolAnthropic); err == nil {
		t.Fatal("an unknown capability was accepted")
	}
	notAdmitted := CurationHold{Capabilities: map[string][]string{"chat": {"tool_search"}}}
	if _, err := capabilitiesFor(notAdmitted, domain.ProtocolChat); err == nil {
		t.Fatal("tool_search on chat was accepted")
	}
}

// TestProductCommand runs the named product, or this tree's own.
func TestProductCommand(t *testing.T) {
	if got := productCommand("/opt/aigw"); !slices.Equal(got, []string{"/opt/aigw"}) {
		t.Errorf("named product = %v", got)
	}
	if got := productCommand(""); !slices.Equal(got, []string{"go", "run", "./cmd/aigw"}) {
		t.Errorf("default product = %v", got)
	}
}

// TestCurationRefusesMalformedClients verifies that a bad client declaration
// or an undeclared recommendation client is a named error rather than a panic,
// and that Derive returns the same error for a declaration built by hand.
func TestCurationRefusesMalformedClients(t *testing.T) {
	base := func(clients []CurationClient) Curation {
		return Curation{
			Version:   curationVersion,
			Clients:   clients,
			Providers: []CurationProvider{{ID: "p"}},
		}
	}
	cases := []struct {
		name     string
		curation Curation
		want     string
	}{
		{name: "unknown protocol", curation: base([]CurationClient{{ID: "codex", Protocols: []string{"chats"}}}), want: "is not a protocol"},
		{name: "empty client id", curation: base([]CurationClient{{ID: "", Protocols: []string{"chat"}}}), want: "a client has no id"},
		{name: "duplicate client id", curation: base([]CurationClient{
			{ID: "codex", Protocols: []string{"responses"}}, {ID: "codex", Protocols: []string{"responses"}},
		}), want: "is declared twice"},
		{name: "no protocol", curation: base([]CurationClient{{ID: "codex"}}), want: "declares no protocol"},
		{name: "undeclared recommendation client", curation: func() Curation {
			c := base([]CurationClient{{ID: "codex", Protocols: []string{"responses"}}})
			c.Recommendations = map[string]CurationRecommendation{
				"claude": {Primary: CurationChoice{Provider: "p", Family: "f"}},
			}
			return c
		}(), want: `the "claude" recommendation names a client, which the declaration does not define`},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if _, err := item.curation.validate(); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("validate = %v, want error containing %q", err, item.want)
			}
			if _, err := Derive(item.curation, Observation{}); err == nil || !strings.Contains(err.Error(), item.want) {
				t.Fatalf("Derive = %v, want error containing %q", err, item.want)
			}
		})
	}
}
