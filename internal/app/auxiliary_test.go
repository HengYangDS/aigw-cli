package app

import (
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/adapter/codex"
	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
)

// auxiliaryRuntime is a Claude Code selection of family opus on provider one,
// whose auxiliary model is auxiliary.
func auxiliaryRuntime(auxiliary domain.AuxiliaryModel) domain.Runtime {
	return domain.Runtime{ProviderID: "one", FamilyID: "opus", Protocol: domain.ProtocolAnthropic, Auxiliary: auxiliary}
}

var haiku = domain.AuxiliaryModel{Family: "haiku", Model: domain.NewModelRef("one", "haiku-cc"), ID: "haiku-cc", Window: domain.DefaultContextWindow}

// The report names the auxiliary model while AIGW writes one of its slots, and
// otherwise says why there is none, naming what the reader needs to change.
func TestTheAuxiliaryReportNamesTheModelOrWhyThereIsNone(t *testing.T) {
	admission := clients.Admission()
	for _, test := range []struct {
		name      string
		client    string
		runtime   domain.Runtime
		inspected adapter.AuxiliaryStatus
		model     string
		detail    []string
	}{
		{name: "a client that takes none", client: codex.ID, runtime: auxiliaryRuntime(haiku), detail: []string{"takes no auxiliary model"}},
		{name: "no declared family", client: claude.ID, runtime: auxiliaryRuntime(domain.AuxiliaryModel{}), detail: []string{"family opus declares no auxiliary family"}},
		{name: "a provider without the family", client: claude.ID, runtime: auxiliaryRuntime(domain.AuxiliaryModel{Family: "haiku"}), detail: []string{"provider one", "auxiliary family haiku", string(domain.ProtocolAnthropic)}},
		{name: "a written slot", client: claude.ID, runtime: auxiliaryRuntime(haiku), inspected: adapter.AuxiliaryStatus{Written: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}}, model: "one/haiku-cc"},
		{name: "only the user's own slot", client: claude.ID, runtime: auxiliaryRuntime(haiku), inspected: adapter.AuxiliaryStatus{UserSlots: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}}, detail: []string{"AIGW writes no slot of one/haiku-cc", "the user's own value stays in env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}},
		{name: "a pending slot", client: claude.ID, runtime: auxiliaryRuntime(haiku), inspected: adapter.AuxiliaryStatus{Written: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}, Pending: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}}, model: "one/haiku-cc", detail: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL still holds an earlier value until `aigw sync`"}},
		{name: "a pending slot without a declared family", client: claude.ID, runtime: auxiliaryRuntime(domain.AuxiliaryModel{}), inspected: adapter.AuxiliaryStatus{Pending: []string{"env.ANTHROPIC_DEFAULT_HAIKU_MODEL"}}, detail: []string{"family opus declares no auxiliary family; env.ANTHROPIC_DEFAULT_HAIKU_MODEL still holds"}},
		{name: "a withheld slot beside a written one", client: claude.ID, runtime: auxiliaryRuntime(haiku), inspected: adapter.AuxiliaryStatus{Written: []string{"auxiliary.approval"}, Withheld: []adapter.WithheldSlot{{Slot: "auxiliary.compression", Window: 200000, Threshold: 750000}}}, model: "one/haiku-cc", detail: []string{"auxiliary.compression stays as the file holds it", "200000 tokens", "750000 tokens"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			report := ReportAuxiliary(admission, test.client, test.runtime, test.inspected)
			if report.Model != test.model {
				t.Fatalf("model = %q, want %q (detail %q)", report.Model, test.model, report.Detail)
			}
			for _, part := range test.detail {
				if !strings.Contains(report.Detail, part) {
					t.Fatalf("detail %q lacks %q", report.Detail, part)
				}
			}
			if len(test.detail) == 0 && report.Detail != "" {
				t.Fatalf("detail = %q, want none", report.Detail)
			}
		})
	}
}
