package provider

import (
	"encoding/json"
	"strings"
	"testing"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
)

// withProbe gives team a balance probe of kind at the fake's balance host.
func (f *fixture) withProbe(t *testing.T, kind string) {
	t.Helper()
	cfg := f.load(t)
	team := cfg.Providers["team"]
	team.BalanceProbe = &domain.BalanceProbe{Kind: kind, BaseURL: "https://balance.test"}
	cfg.Providers["team"] = team
	if err := f.runtime.Config.Save(cfg); err != nil {
		t.Fatal(err)
	}
}

// A probe that reports no Token quota reports the balance alone, without
// reading the provider's Token or failing, and its JSON leaves out the token.
func TestBalanceReportsAProviderThatReportsNoTokenQuota(t *testing.T) {
	f := newFixture(t)
	f.withProbe(t, "aihubmix")
	if err := f.runtime.Providers.Set("team", secret.DiagnosticCredential{SystemToken: "system-token"}); err != nil {
		t.Fatal(err)
	}
	if err := f.runtime.Secrets.Delete("team"); err != nil {
		t.Fatal(err)
	}
	if err := f.run("", "balance", "team", "--json"); err != nil {
		t.Fatal(err)
	}
	var raw struct {
		SchemaVersion int                          `json:"schema_version"`
		Providers     []map[string]json.RawMessage `json:"providers"`
	}
	f.decode(t, &raw)
	if _, token := raw.Providers[0]["token"]; raw.SchemaVersion != 3 || token || string(raw.Providers[0]["balance"]) != "10" {
		t.Fatalf("document = %+v", raw)
	}
	if sent := f.http.sent(); len(sent) != 1 || sent[0] != "GET https://balance.test/api/user/self" {
		t.Fatalf("requests = %q", sent)
	}
	if err := f.run("", "balance", "team"); err != nil {
		t.Fatal(err)
	}
	if text := f.text(); !strings.Contains(text, "Team Balance $10.0000 · Token quota Not reported by this provider") || strings.Contains(text, "Token status") {
		t.Fatalf("text = %s", text)
	}
}

// A probe that reads a user ID reports balance credentials without one as
// incomplete and names the edit that stores them, before any request.
func TestBalanceNamesTheUserIDThatItsProbeReads(t *testing.T) {
	f := newFixture(t)
	if err := f.runtime.Providers.Set("team", secret.DiagnosticCredential{SystemToken: "system-token"}); err != nil {
		t.Fatal(err)
	}
	_ = f.run("", "balance", "team", "--json")
	var document balanceDocument
	f.decode(t, &document)
	if item := document.Providers[0]; item.Problem != "the balance credentials are incomplete: they hold no balance user ID, which the dmxapi balance probe reads" ||
		item.NextAction != "" || item.NextDetail != "aigw provider edit team --balance-token-stdin --balance-user-id <user-id>" {
		t.Fatalf("a credential without a user ID = %+v", item)
	}
	if sent := f.http.sent(); len(sent) != 0 {
		t.Fatalf("an incomplete credential sent %q", sent)
	}
}

// With the environment backend, a probe that reads no user ID needs its
// balance token variable alone, and every fix names that one variable.
func TestTheEnvironmentNamesOnlyTheVariablesThatTheProbeReads(t *testing.T) {
	f := newFixture(t)
	f.withProbe(t, "aihubmix")
	f.withEnvironment(map[string]string{"AIGW_TOKEN_TEAM": teamToken, "AIGW_BALANCE_USER_ID_TEAM": "42"})
	_ = f.run("", "balance", "team", "--json")
	var document balanceDocument
	f.decode(t, &document)
	if item := document.Providers[0]; item.Problem != "no balance credentials: AIGW_BALANCE_TOKEN_TEAM is not set" ||
		item.NextDetail != "Set AIGW_BALANCE_TOKEN_TEAM in aigw's environment." {
		t.Fatalf("an environment without the balance token = %+v", item)
	}
	if p := problem(f.run("hub\n", "edit", "team", "--balance-token-stdin")); p.Title !=
		"the environment backend reads the team balance credentials from AIGW_BALANCE_TOKEN_TEAM and cannot store them" {
		t.Fatalf("an environment edit = %+v", p)
	}
	f.withEnvironment(map[string]string{"AIGW_BALANCE_TOKEN_TEAM": "system-token"})
	if err := f.run("", "balance", "team", "--json"); err != nil {
		t.Fatal(err)
	}
	f.decode(t, &document)
	if item := document.Providers[0]; item.State != balanceReported || item.Token != nil {
		t.Fatalf("an environment with the balance token alone = %+v", item)
	}
	if err := f.run("", "show", "team"); err != nil || !strings.Contains(f.text(), "AIGW_BALANCE_TOKEN_TEAM") || strings.Contains(f.text(), "AIGW_BALANCE_USER_ID_TEAM") {
		t.Fatalf("show = %v %s", err, f.text())
	}
}

// The edit stores a balance user ID exactly as the provider's probe reads
// one, refuses the other form before it reads the balance token, and accepts
// either form for a probe that this build lacks.
func TestEditTakesTheUserIDThatTheProbeReads(t *testing.T) {
	f := newFixture(t)
	f.withProbe(t, "aihubmix")
	p := problem(f.run("unread\n", "edit", "team", "--balance-token-stdin", "--balance-user-id", "7"))
	if p.Title != "the aihubmix balance probe of provider team reads no user ID, so --balance-user-id has no use" ||
		p.Fix != "aigw provider edit team --balance-token-stdin" {
		t.Fatalf("a user ID for a probe that reads none = %+v", p)
	}
	if credential, _ := f.runtime.Providers.Get("team"); credential.SystemToken != "system-token" {
		t.Fatalf("the refusal changed the balance credentials: %+v", credential)
	}
	if err := f.run("hub-token\n", "edit", "team", "--balance-token-stdin"); err != nil {
		t.Fatal(err)
	}
	if credential, err := f.runtime.Providers.Get("team"); err != nil || credential != (secret.DiagnosticCredential{SystemToken: "hub-token"}) {
		t.Fatalf("stored = %+v, %v", credential, err)
	}
	f = newFixture(t)
	p = problem(f.run("unread\n", "edit", "team", "--balance-token-stdin"))
	if p.Title != "the dmxapi balance probe of provider team reads a user ID with the balance token" ||
		p.Fix != "aigw provider edit team --balance-token-stdin --balance-user-id <user-id>" {
		t.Fatalf("no user ID for a probe that reads one = %+v", p)
	}
	f.withProbe(t, "future")
	for _, args := range [][]string{{"--balance-token-stdin"}, {"--balance-token-stdin", "--balance-user-id", "9"}} {
		if err := f.run("future-token\n", append([]string{"edit", "team"}, args...)...); err != nil {
			t.Fatalf("%q for a probe that this build lacks = %v", args, err)
		}
	}
	if credential, _ := f.runtime.Providers.Get("team"); credential != (secret.DiagnosticCredential{SystemToken: "future-token", UserID: "9"}) {
		t.Fatalf("stored for a probe that this build lacks = %+v", credential)
	}
}

// show and balance judge an environment's balance credentials alike: for a
// probe that reads a user ID, the balance token alone is not set.
func TestShowJudgesTheEnvironmentByTheVariablesThatTheProbeReads(t *testing.T) {
	f := newFixture(t)
	f.withEnvironment(map[string]string{"AIGW_TOKEN_TEAM": teamToken, "AIGW_BALANCE_TOKEN_TEAM": "system-token"})
	var document showDocument
	if err := f.run("", "show", "team", "--json"); err != nil {
		t.Fatal(err)
	}
	f.decode(t, &document)
	if document.BalanceCredential != credentialAbsent {
		t.Fatalf("dmxapi with the balance token alone = %q", document.BalanceCredential)
	}
	f.withProbe(t, "aihubmix")
	if err := f.run("", "show", "team", "--json"); err != nil {
		t.Fatal(err)
	}
	f.decode(t, &document)
	if document.BalanceCredential != credentialPresent || document.BalanceProbe != "aihubmix" {
		t.Fatalf("aihubmix with the balance token alone = %+v", document)
	}
}

// For a probe that this build lacks, a refused balance write's fix stores
// the credentials again in the form that the edit used.
func TestARefusedBalanceWriteKeepsTheFormThatTheEditUsed(t *testing.T) {
	for _, test := range []struct {
		args []string
		last string
	}{
		{[]string{"--balance-token-stdin", "--balance-user-id", "9"}, "then run `aigw provider edit team --balance-token-stdin --balance-user-id <user-id>`."},
		{[]string{"--balance-token-stdin"}, "then run `aigw provider edit team --balance-token-stdin`."},
	} {
		f := newFixture(t)
		f.withProbe(t, "future")
		f.runtime.Providers = refusedDiagnostics{}
		if fix := problem(f.run("system\n", append([]string{"edit", "team"}, test.args...)...)).Fix; !strings.HasSuffix(fix, test.last) {
			t.Fatalf("%q: fix %q", test.args, fix)
		}
	}
}
