package codex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aigw-cli/internal/adapter"
	"aigw-cli/internal/adapter/discovery"
	"aigw-cli/internal/domain"
)

// codexRegistry registers only this adapter, so it admits only Codex.
func codexRegistry() adapter.Registry {
	registry, err := adapter.NewRegistry(New())
	if err != nil {
		panic(err)
	}
	return registry
}

func TestCodexProjectionChangesWhenForwardedUpstreamIdentityChanges(t *testing.T) {
	before := domain.NewConfig(testAdmission())
	before.Providers["gateway"] = domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Responses: "https://first.test/v1", Anthropic: "https://first.test"}}
	before.Models[domain.NewModelRef("gateway", "model")] = qualifiedModel("Route", "gateway", "model", domain.ProtocolResponses)
	before.Clients[ID] = domain.ClientBinding{Model: domain.NewModelRef("gateway", "model"), Enabled: true}
	if err := before.SetForwardingRoot(ID, "http://127.0.0.1:8792"); err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	account := after.Providers["gateway"]
	account.Endpoints = domain.Endpoints{Responses: "https://second.test/v1", Anthropic: "https://second.test"}
	after.Providers["gateway"] = account
	if !(codexAdapter{}).ProjectionChanged(before, after) {
		t.Fatal("an unchanged forwarding root hid a changed credential projection identity")
	}
}

func TestCodexVerificationBoundsClientProcesses(t *testing.T) {
	cfg, runtime := codexVerificationFixture(t)
	runner := &captureAdapterRunner{err: errors.New("stop after deadline observation")}
	_, _ = (codexAdapter{}).Verify(context.Background(), adapter.Dependencies{Runner: runner}, cfg, runtime, "")
	if len(runner.deadlines) == 0 || !runner.deadlines[0] {
		t.Fatalf("Codex verification deadlines = %#v", runner.deadlines)
	}
}

func TestCodexProjectionTreatsInvalidRuntimeAndTargetChangesAsChanged(t *testing.T) {
	t.Run("invalid enabled Codex runtime", func(t *testing.T) {
		before := codexConfiguration("/target")
		after := before.Clone()
		delete(before.Models, domain.NewModelRef("gateway", "gpt-test"))
		delete(after.Models, domain.NewModelRef("gateway", "gpt-test"))
		if changed := codexRegistry().ChangedClients(before, after); len(changed) != 1 || changed[0] != ID {
			t.Fatal("invalid Codex runtime was treated as unchanged")
		}
	})

	t.Run("Codex targets changed", func(t *testing.T) {
		before := codexConfiguration("/first")
		after := before.Clone()
		after.SetClientActivation(ID, true, "/opt/codex", []string{"/second"})
		if changed := codexRegistry().ChangedClients(before, after); len(changed) != 1 || changed[0] != ID {
			t.Fatal("changed Codex target set was treated as unchanged")
		}
	})
}

// A configured executable that cannot be inspected is kept as it is, as one
// that is gone is: AIGW never replaces a configured executable.
func TestCodexConvergenceKeepsAnUninspectableConfiguredExecutable(t *testing.T) {
	cfg := codexConfiguration("/target")
	cfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "gpt-test"), "")
	loop := filepath.Join(t.TempDir(), "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	cfg.SetClientActivation(ID, true, loop, []string{"/target"})
	discovered := discovery.Result{Executables: map[string]string{ID: "/replacement/codex"}}
	if after, err := codexRegistry().Converge(adapter.Dependencies{}, cfg, discovered, ID); err != nil || after.Clients[ID].Program != loop {
		t.Fatalf("Converge(codex) = %q, %v", after.Clients[ID].Program, err)
	}
}

func TestCodexConvergenceIgnoresOnlyAnUnselectedModel(t *testing.T) {
	t.Run("without a route", func(t *testing.T) {
		if _, err := codexRegistry().Converge(adapter.Dependencies{}, domain.NewConfig(testAdmission()), discovery.Result{}, ID); err != nil {
			t.Fatalf("Converge(codex) without a route = %v", err)
		}
	})

	t.Run("with a broken route", func(t *testing.T) {
		cfg := domain.NewConfig(testAdmission())
		cfg.SetSelectedModel(ID, domain.NewModelRef("gateway", "missing"), "")
		if _, err := codexRegistry().Converge(adapter.Dependencies{}, cfg, discovery.Result{}, ID); err == nil || !strings.Contains(err.Error(), `unknown model gateway/missing`) {
			t.Fatalf("Converge(codex) broken route error = %v", err)
		}
	})
}

// Codex's provider table carries its retry budgets, so a change to a budget
// alone and its rollback each change the projection and rewrite that table;
// an equal runtime with equal listings changes nothing.
func TestCodexProjectionChangesWithItsRetryBudget(t *testing.T) {
	before := codexConfiguration("/target")
	three, five := uint64(3), uint64(5)
	binding := before.Clients[ID]
	binding.RetryPolicy = &domain.RetryPolicy{RequestMaxRetries: &three}
	before.Clients[ID] = binding
	after := before.Clone()
	budgeted := after.Clients[ID]
	budgeted.RetryPolicy = &domain.RetryPolicy{RequestMaxRetries: &five}
	after.Clients[ID] = budgeted
	if !(codexAdapter{}).ProjectionChanged(before, after) || !(codexAdapter{}).ProjectionChanged(after, before) {
		t.Fatal("a retry budget change or its rollback was hidden from Codex")
	}
	if (codexAdapter{}).ProjectionChanged(before, before.Clone()) {
		t.Fatal("an equal Codex runtime with equal listings reported a change")
	}
	if changed := codexRegistry().ChangedClients(before, after); len(changed) != 1 || changed[0] != ID {
		t.Fatalf("ChangedClients(retry budget) = %v", changed)
	}
	t.Run("provider table", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		writeCodexFixture(t, path, "model = \"gpt-native\"\n")
		refs := []TargetRef{HomeTarget(path)}
		beforeRuntime, err := before.ResolveRuntime(ID, domain.ModelRef{})
		if err != nil {
			t.Fatal(err)
		}
		afterRuntime, err := after.ResolveRuntime(ID, domain.ModelRef{})
		if err != nil {
			t.Fatal(err)
		}
		beforeRuntime.CredentialCommand, afterRuntime.CredentialCommand = "/opt/codex-credential", "/opt/codex-credential"
		if _, err := ReconcileConfigs(nil, refs, beforeRuntime, beforeRuntime, false); err != nil {
			t.Fatal(err)
		}
		if _, err := ReconcileConfigs(refs, refs, beforeRuntime, afterRuntime, false); err != nil {
			t.Fatal(err)
		}
		projected, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(projected), "request_max_retries = 5") {
			t.Fatalf("the changed budget did not reach the provider table:\n%s", projected)
		}
		if _, err := ReconcileConfigs(refs, refs, afterRuntime, beforeRuntime, false); err != nil {
			t.Fatal(err)
		}
		rolledBack, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(rolledBack), "request_max_retries = 3") || strings.Contains(string(rolledBack), "request_max_retries = 5") {
			t.Fatalf("the rolled-back budget did not reach the provider table:\n%s", rolledBack)
		}
	})
}
