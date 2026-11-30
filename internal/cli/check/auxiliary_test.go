package check

import (
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/domain"
)

// Check's document names Claude Code's auxiliary model, says why Codex has
// none, and the text says the same in one line per client.
func TestCheckNamesEachClientsAuxiliaryModel(t *testing.T) {
	runtime, cfg, out := configuredRuntime(t)
	cfg.Models[domain.NewModelRef("one", "claude-small")] = domain.Model{Label: "Small", Provider: "one", Family: "claude-small", ID: "claude-small", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	cfg.Families["claude-test"] = domain.Family{Label: "Test", Auxiliary: "claude-small"}
	cfg.Families["claude-small"] = domain.Family{Label: "Small"}
	save(t, runtime, cfg)
	enable(t, runtime, &cfg, claude.ID, codex.ID)
	if err := execute(runtime, "--depth", "local", "--json"); err != nil {
		t.Fatalf("check: %v\n%s", err, out)
	}
	doc := decode(t, out)
	if got := doc.client(t, claude.ID); got.AuxiliaryModel != "one/claude-small" || got.AuxiliaryDetail != "" {
		t.Fatalf("Claude Code's auxiliary report = %q, %q", got.AuxiliaryModel, got.AuxiliaryDetail)
	}
	if got := doc.client(t, codex.ID); got.AuxiliaryModel != "" || !strings.Contains(got.AuxiliaryDetail, "takes no auxiliary model") {
		t.Fatalf("Codex's auxiliary report = %q, %q", got.AuxiliaryModel, got.AuxiliaryDetail)
	}
	out.Reset()
	if err := execute(runtime, "--depth", "local"); err != nil {
		t.Fatalf("check: %v\n%s", err, out)
	}
	if text := out.String(); strings.Count(text, "Auxiliary model: ") != 2 || !strings.Contains(text, "Auxiliary model: one/claude-small") {
		t.Fatalf("check's text lacks one auxiliary line per client:\n%s", text)
	}
}
