package status

import (
	"encoding/json"
	"strings"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/platform/processtest"
)

// Status names the auxiliary model provider/model of Claude Code, enabled
// with files that match the selection, in its document and in one text line
// per client, and says why Codex has none.
func TestStatusNamesEachClientsAuxiliaryModel(t *testing.T) {
	runtime, cfg, out := configuredReadinessRuntime(t)
	inspectProjections(t, &runtime, everyProjectionReady)
	for _, client := range []string{claude.ID, codex.ID} {
		cfg.SetClientActivation(client, true, processtest.Program(t, "/opt/"+client), nil)
	}
	selected := cfg.Models[domain.NewModelRef("one", "claude-test")]
	small := domain.Model{Label: "Small", Provider: "one", Family: "claude-small", ID: "claude-small", Protocols: map[domain.EndpointProtocol][]domain.Capability{domain.ProtocolAnthropic: {}}}
	if err := cfg.AppendModel(small); err != nil {
		t.Fatal(err)
	}
	cfg.Families[selected.FamilyID()] = domain.Family{Label: "Test", Auxiliary: "claude-small"}
	cfg.Families["claude-small"] = domain.Family{Label: "Small"}
	if err := runtime.Config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Secrets.Set("one", "token"); err != nil {
		t.Fatal(err)
	}
	if err := RunStatus(runtime, true); err != nil {
		t.Fatal(err)
	}
	var document struct {
		Clients map[string]struct {
			AuxiliaryModel  string `json:"auxiliary_model"`
			AuxiliaryDetail string `json:"auxiliary_detail"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(out.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if got := document.Clients[claude.ID].AuxiliaryModel; got != "one/claude-small" {
		t.Fatalf("Claude Code's auxiliary_model = %q, want one/claude-small:\n%s", got, out)
	}
	if codexState := document.Clients[codex.ID]; codexState.AuxiliaryModel != "" || !strings.Contains(codexState.AuxiliaryDetail, "takes no auxiliary model") {
		t.Fatalf("Codex's auxiliary report = %+v, want none with its reason", codexState)
	}
	out.Reset()
	if err := RunStatus(runtime, false); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "Auxiliary models") || !strings.Contains(text, "one/claude-small") {
		t.Fatalf("status text lacks the auxiliary model lines:\n%s", text)
	}
}
