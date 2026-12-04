package secret

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret/native"
)

func TestTokenRemediationMatchesCredentialAuthority(t *testing.T) {
	t.Parallel()

	if got, writable := TokenRecovery(NewMemoryStore(), "team-gateway"); got != "run `aigw provider rotate team-gateway`" || !writable {
		t.Fatalf("writable recovery = %q, %t", got, writable)
	}
	store := NewEnvironmentStore(func(string) string { return "" })
	if got, writable := TokenRecovery(store, "team-gateway"); got != "set environment variable AIGW_TOKEN_TEAM_2DGATEWAY" || writable {
		t.Fatalf("read-only recovery = %q, %t", got, writable)
	}
}

// The refusal of a Keychain item names the credential, what macOS answered
// and the one fix: have the credential at hand, delete the item with the
// system tool, then store the credential again with its own command. It keeps
// the native failure reachable and names no command in its error text.
func TestKeychainItemRefusalNamesTheCredentialAndItsFix(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		refusal              KeychainItemRefusedError
		title, evidence, fix string
	}{
		{
			refusal:  KeychainItemRefusedError{Kind: APIToken, Provider: "team-gateway", Status: -25293},
			title:    "Another program stored provider team-gateway's Token in the Keychain",
			evidence: "macOS refused AIGW the item while its keychain was unlocked (Keychain OSStatus -25293).",
			fix:      "Have the Token at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a team-gateway`, then run `aigw provider rotate team-gateway`.",
		},
		{
			refusal:  KeychainItemRefusedError{Kind: ProviderDiagnostic, Provider: "team-gateway", Status: -25293},
			title:    "Another program stored provider team-gateway's balance credentials in the Keychain",
			evidence: "macOS refused AIGW the item while its keychain was unlocked (Keychain OSStatus -25293).",
			fix: "Have the balance credentials at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a diagnostic@team-gateway`, " +
				"then run `aigw provider edit team-gateway --balance-token-stdin`, with `--balance-user-id <user-id>` when its balance probe reads one.",
		},
	} {
		if got := test.refusal.Title(); got != test.title {
			t.Errorf("title = %q, want %q", got, test.title)
		}
		if got := test.refusal.Evidence(); got != test.evidence {
			t.Errorf("evidence = %q, want %q", got, test.evidence)
		}
		if got := test.refusal.Fix(); got != test.fix {
			t.Errorf("fix = %q, want %q", got, test.fix)
		}
		var err error = &test.refusal
		failure, typed := errors.AsType[*native.KeychainError](err)
		if !typed || failure.Status != -25293 || !failure.ItemRefused() || !errors.Is(err, native.ErrUnavailable) {
			t.Errorf("the refusal lost its native failure: %v", err)
		}
		if text := err.Error(); !strings.Contains(text, "team-gateway") || !strings.Contains(text, "-25293") || strings.Contains(text, "`") {
			t.Errorf("error text = %q", text)
		}
	}
}

// A command that adds the provider stores the Token itself, and the
// credential's own command would not know that provider yet. The refusal that
// such a command met therefore names the command's own line as the last step
// of its fix, or the same command when the line would need quoting, wherever
// the command's error wraps it. Any other error returns as it is.
func TestTheRefusedCommandIsTheLastStepOfItsFix(t *testing.T) {
	t.Parallel()

	const item = "Have the Token at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a team`, then run "
	refusal := &KeychainItemRefusedError{Kind: APIToken, Provider: "team", Status: -25293}
	wrapped := fmt.Errorf("store Token for provider %q: %w", "team", fmt.Errorf("write AIGW_TOKEN/team to system keyring: %w", refusal))
	if got := refusal.Fix(); got != item+"`aigw provider rotate team`." {
		t.Fatalf("fix before a command claimed the last step = %q", got)
	}
	for command, last := range map[string]string{
		"aigw provider add team --endpoint anthropic=https://team.test --token-stdin": "`aigw provider add team --endpoint anthropic=https://team.test --token-stdin`.",
		"": "the same command again.",
	} {
		if got := AfterDeletionRun(wrapped, command, nil); !errors.Is(got, wrapped) || refusal.Fix() != item+last {
			t.Errorf("after %q: error %v, fix %q, want the last step %q", command, got, refusal.Fix(), last)
		}
	}
	balance := &KeychainItemRefusedError{Kind: ProviderDiagnostic, Provider: "team", Status: -25293}
	if _ = AfterDeletionRun(balance, "aigw setup", nil); balance.Fix() !=
		"Have the balance credentials at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a diagnostic@team`, then run `aigw setup`." {
		t.Errorf("a balance item's fix = %q", balance.Fix())
	}
	other := errors.New("backend failed")
	if got := AfterDeletionRun(other, "aigw setup", nil); !errors.Is(got, other) || got.Error() != other.Error() {
		t.Errorf("another error = %v", got)
	}
	if got := AfterDeletionRun(nil, "aigw setup", nil); got != nil {
		t.Errorf("no error = %v", got)
	}
}

// The credential's own command knows the providers of the configuration
// alone, so the last step of the fix depends on the configuration before the
// command that met the refusal. A provider that it holds keeps the
// credential's own command, whatever that command is. For a provider that it
// does not hold, the command that met the refusal, which stores the
// credential itself, is the last step.
func TestTheLastStepOfTheFixFollowsTheConfiguration(t *testing.T) {
	t.Parallel()

	const (
		token   = "Have the Token at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a team`, then run "
		balance = "Have the balance credentials at hand, delete the item with `security delete-generic-password -s AIGW_TOKEN -a diagnostic@team`, then run "
	)
	configured := map[string]domain.Provider{"team": {}}
	elsewhere := map[string]domain.Provider{"other": {}}
	for _, test := range []struct {
		name, command string
		kind          Kind
		providers     map[string]domain.Provider
		fix           string
	}{
		{"a configured provider", "aigw setup", APIToken, configured, token + "`aigw provider rotate team`."},
		{"a configured provider and a line that needs quoting", "", APIToken, configured, token + "`aigw provider rotate team`."},
		{"configured balance credentials", "aigw setup", ProviderDiagnostic, configured,
			balance + "`aigw provider edit team --balance-token-stdin`, with `--balance-user-id <user-id>` when its balance probe reads one."},
		{"a provider that the configuration does not hold", "aigw setup", APIToken, elsewhere, token + "`aigw setup`."},
		{"such a provider and a line that needs quoting", "", APIToken, elsewhere, token + "the same command again."},
		{"such balance credentials", "aigw setup", ProviderDiagnostic, nil, balance + "`aigw setup`."},
	} {
		refusal := &KeychainItemRefusedError{Kind: test.kind, Provider: "team", Status: -25293}
		wrapped := fmt.Errorf("setup: %w", refusal)
		if got := AfterDeletionRun(wrapped, test.command, test.providers); !errors.Is(got, wrapped) || refusal.Fix() != test.fix {
			t.Errorf("%s: error %v, fix %q, want %q", test.name, got, refusal.Fix(), test.fix)
		}
	}
}

// A caller that knows the provider's balance probe makes the exact command
// that stores its balance credentials the last step of the fix of a refused
// balance item. It leaves a refused Token's fix and a last step that the
// configuration already decided alone.
func TestTheExactBalanceCommandIsTheLastStepWhereTheProbeIsKnown(t *testing.T) {
	t.Parallel()

	const command = "aigw provider edit team --balance-token-stdin"
	balance := &KeychainItemRefusedError{Kind: ProviderDiagnostic, Provider: "team", Status: -25293}
	if got := AfterDeletionStore(fmt.Errorf("balance: %w", balance), command); !errors.Is(got, balance) ||
		!strings.HasSuffix(balance.Fix(), "then run `"+command+"`.") {
		t.Fatalf("error %v, fix %q", got, balance.Fix())
	}
	token := &KeychainItemRefusedError{Kind: APIToken, Provider: "team", Status: -25293}
	if err := AfterDeletionStore(token, command); !errors.Is(err, token) || strings.Contains(token.Fix(), command) {
		t.Fatalf("a Token's fix names the balance command: %v, %q", err, token.Fix())
	}
	decided := &KeychainItemRefusedError{Kind: ProviderDiagnostic, Provider: "team", Status: -25293}
	if err := AfterDeletionStore(AfterDeletionRun(decided, "aigw setup", nil), command); !errors.Is(err, decided) ||
		!strings.HasSuffix(decided.Fix(), "then run `aigw setup`.") {
		t.Fatalf("the configuration's last step was replaced: %v, %q", err, decided.Fix())
	}
	other := errors.New("other")
	if err := AfterDeletionStore(other, command); !errors.Is(err, other) || err.Error() != "other" {
		t.Fatal("another failure changed")
	}
}
