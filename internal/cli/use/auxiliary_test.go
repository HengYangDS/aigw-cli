package use

import (
	"encoding/json"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
)

// A selection preview names the auxiliary model that the selection gives
// Claude Code, and says why Codex takes none, in its document and its text.
func TestUsePreviewNamesTheAuxiliaryModel(t *testing.T) {
	runtime, cfg, out := configuredRuntime(t)
	runtime.Secrets = credentialFreeStore{secret.NewMemoryStore()}
	for _, model := range []domain.Model{
		{Label: "Claude", Provider: "gateway", Family: "claude-test", ID: "claude-test"},
		{Label: "Small", Provider: "gateway", Family: "claude-small", ID: "claude-small"},
	} {
		model.Protocols = map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}
		cfg.Models[domain.NewModelRef("gateway", model.ID)] = model
	}
	cfg.Families["claude-test"] = domain.Family{Label: "Test", Auxiliary: "claude-small"}
	cfg.Families["claude-small"] = domain.Family{Label: "Small"}
	cfg.SetSelectedModel(claude.ID, domain.NewModelRef("gateway", "claude-test"), "")
	cfg.SetClientActivation(claude.ID, true, "", nil)
	if err := runtime.Config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ client, model, auxiliary, detail, line string }{
		{client: claude.ID, model: "gateway/claude-test", auxiliary: "gateway/claude-small", line: "gateway/claude-small"},
		{client: codex.ID, model: "gateway/gpt-test", detail: "takes no auxiliary model", line: "None · Codex takes no auxiliary model"},
	} {
		out.Reset()
		if err := execute(runtime, test.client, test.model, "--dry-run", "--json"); err != nil {
			t.Fatal(err)
		}
		var result document
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.AuxiliaryModel != test.auxiliary || !strings.Contains(result.AuxiliaryDetail, test.detail) {
			t.Fatalf("%s preview = %s, %v", test.client, out.Bytes(), err)
		}
		out.Reset()
		if err := execute(runtime, test.client, test.model, "--dry-run"); err != nil {
			t.Fatal(err)
		}
		if text := out.String(); !strings.Contains(text, "Auxiliary model") || !strings.Contains(text, test.line) {
			t.Fatalf("%s's human preview lacks the auxiliary line %q:\n%s", test.client, test.line, text)
		}
	}
}
