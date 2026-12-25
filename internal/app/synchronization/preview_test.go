package synchronization

import (
	"aigw-cli/internal/domain"
	"errors"
	"slices"
	"testing"

	"aigw-cli/internal/adapter/claude"
	"aigw-cli/internal/secret"
)

// presenceStore answers whether an Account's Token exists, records each
// Account that it was asked about, and fails every Token read and write.
type presenceStore struct {
	present map[string]bool
	asked   []string
}

func (s *presenceStore) Exists(account string) (bool, error) {
	s.asked = append(s.asked, account)
	return s.present[account], nil
}

func (*presenceStore) Get(string) (string, error) { return "", errors.New("read a Token") }

func (*presenceStore) Set(string, string) error { return errors.New("wrote a Token") }

func (*presenceStore) Delete(string) error { return errors.New("deleted a Token") }

func (s *presenceStore) Observe(account string) secret.TokenObservation {
	present, err := s.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	return secret.TokenObservation{Present: present}
}

func (*presenceStore) List() ([]string, error) { return nil, nil }

func (*presenceStore) Unused([]string) ([]string, error) { return nil, nil }

func (*presenceStore) ReadOnly() bool { return false }

func (s *presenceStore) View(secret.Kind) (secret.Store, error) { return s, nil }

func (*presenceStore) EnvironmentVariables(string) []string { return nil }

// TestPresumedTokensAskOnlyOtherProvidersPresence shows that a preview presumes
// the new Accounts' Tokens without the store, asks the store only whether
// other Accounts' Tokens exist, and refuses every Token read and write.
func TestPresumedTokensAskOnlyOtherProvidersPresence(t *testing.T) {
	store := &presenceStore{present: map[string]bool{"stored": true}}
	presumed := secret.PresumedTokens(store, []string{"new"})
	for account, want := range map[string]bool{"new": true, "stored": true, "missing": false} {
		if got, err := presumed.Exists(account); err != nil || got != want {
			t.Fatalf("Exists(%s) = %v, %v; want %v", account, got, err, want)
		}
	}
	slices.Sort(store.asked)
	if !slices.Equal(store.asked, []string{"missing", "stored"}) {
		t.Fatalf("the store was asked about %q", store.asked)
	}
	if _, err := presumed.Get("stored"); !errors.Is(err, secret.ErrPresumedToken) {
		t.Fatalf("Get = %v", err)
	}
	if err := presumed.Set("new", "token"); !errors.Is(err, secret.ErrPresumedToken) {
		t.Fatalf("Set = %v", err)
	}
	if err := presumed.Delete("stored"); !errors.Is(err, secret.ErrPresumedToken) {
		t.Fatalf("Delete = %v", err)
	}
	if got, err := secret.PresumedTokens(nil, []string{"new"}).Exists("other"); err != nil || got {
		t.Fatalf("without a store, Exists(other) = %v, %v", got, err)
	}
	// The observation of a Token follows: a presumed Token is one that AIGW
	// can use, and any other Account's is what the store shows.
	store.asked = nil
	for account, want := range map[string]bool{"new": true, "stored": true, "missing": false} {
		if got := presumed.Observe(account); got.Unobserved != nil || got.Usable() != want {
			t.Fatalf("ObserveToken(%s) = %+v; want usable %v", account, got, want)
		}
	}
	slices.Sort(store.asked)
	if !slices.Equal(store.asked, []string{"missing", "stored"}) {
		t.Fatalf("the observation asked the store about %q", store.asked)
	}
	if got := secret.PresumedTokens(nil, []string{"new"}).Observe("other"); got != (secret.TokenObservation{}) {
		t.Fatalf("without a store, ObserveToken(other) = %+v", got)
	}
}

// TestPreviewsRefuseWhatTheirChangesRefuse shows that each preview refuses a
// transition that its commit or setup would refuse.
func TestPreviewsRefuseWhatTheirChangesRefuse(t *testing.T) {
	before := setupConfiguration()
	invalid := before.Clone()
	route := invalid.Models[domain.NewModelRef("team", "claude-test")]
	route.Provider = "missing"
	invalid.Models[domain.NewModelRef("team", "claude-test")] = route
	syncer := Synchronizer{Stops: &Stops{}, Registry: builtinClients}
	if _, err := syncer.Preview(before, invalid); err == nil {
		t.Fatal("Preview admitted an invalid configuration")
	}
	if _, err := syncer.PreviewProjection(before, invalid); err == nil {
		t.Fatal("PreviewProjection admitted an invalid configuration")
	}
	if _, _, err := syncer.PreviewSetup(before, invalid, []string{"team"}, claude.ID); err == nil {
		t.Fatal("PreviewSetup admitted an invalid configuration")
	}
}
