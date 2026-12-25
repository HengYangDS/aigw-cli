package secret

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type presumedTestStore struct {
	Store
	listErr  error
	viewErr  error
	vars     []string
	observed TokenObservation
}

func (store presumedTestStore) List() ([]string, error) {
	if store.listErr != nil {
		return nil, store.listErr
	}
	return store.Store.List()
}

func (store presumedTestStore) View(kind Kind) (Store, error) {
	if store.viewErr != nil {
		return nil, store.viewErr
	}
	return store.Store.View(kind)
}

func (store presumedTestStore) EnvironmentVariables(string) []string { return store.vars }

func (store presumedTestStore) Observe(string) TokenObservation { return store.observed }

func TestPresumedTokensRefuseReadsAndWrites(t *testing.T) {
	presumed := PresumedTokens(nil, []string{"new"})
	if _, err := presumed.Get("new"); !errors.Is(err, ErrPresumedToken) {
		t.Fatalf("Get = %v, want the preview refusal", err)
	}
	if err := presumed.Set("new", "token"); !errors.Is(err, ErrPresumedToken) {
		t.Fatalf("Set = %v, want the preview refusal", err)
	}
	if err := presumed.Delete("new"); !errors.Is(err, ErrPresumedToken) {
		t.Fatalf("Delete = %v, want the preview refusal", err)
	}
	if !presumed.ReadOnly() {
		t.Fatal("a presumed store reported that it can persist a Token")
	}
}

func TestPresumedTokensAnswerPresenceAndObservation(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Set("stored", "value"); err != nil {
		t.Fatal(err)
	}
	presumed := PresumedTokens(store, []string{"new", "new"})
	for account, want := range map[string]bool{"new": true, "stored": true, "missing": false} {
		if got, err := presumed.Exists(account); err != nil || got != want {
			t.Fatalf("Exists(%s) = %v, %v; want %v", account, got, err, want)
		}
		if got := presumed.Observe(account); got.Unobserved != nil || got.Usable() != want {
			t.Fatalf("Observe(%s) = %+v; want usable %v", account, got, want)
		}
	}
	without := PresumedTokens(nil, []string{"new"})
	if got, err := without.Exists("other"); err != nil || got {
		t.Fatalf("without a store, Exists(other) = %v, %v", got, err)
	}
	if got := without.Observe("other"); got != (TokenObservation{}) {
		t.Fatalf("without a store, Observe(other) = %+v", got)
	}
	unavailable := errors.New("the store is locked")
	refused := PresumedTokens(presumedTestStore{Store: NewMemoryStore(), observed: TokenObservation{Unobserved: unavailable}}, nil)
	if observed := refused.Observe("any"); !errors.Is(observed.Unobserved, unavailable) {
		t.Fatalf("Observe of a failing store = %+v", observed)
	}
}

func TestPresumedTokensListAndUnused(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Set("stored", "value"); err != nil {
		t.Fatal(err)
	}
	presumed := PresumedTokens(store, []string{"new", "stored"})
	if names, err := presumed.List(); err != nil || !slices.Equal(names, []string{"new", "stored"}) {
		t.Fatalf("List = %q, %v", names, err)
	}
	if unused, err := presumed.Unused([]string{"new"}); err != nil || !slices.Equal(unused, []string{"stored"}) {
		t.Fatalf("Unused = %q, %v", unused, err)
	}
	if unused, err := presumed.Unused([]string{"NEW"}); err != nil || !slices.Equal(unused, []string{"stored"}) {
		t.Fatalf("Unused with another spelling = %q, %v", unused, err)
	}
	if unused, err := PresumedTokens(nil, []string{"new"}).Unused(nil); err != nil || !slices.Equal(unused, []string{"new"}) {
		t.Fatalf("Unused without a store = %q, %v", unused, err)
	}
	listErr := errors.New("cannot list")
	failed := PresumedTokens(presumedTestStore{Store: NewMemoryStore(), listErr: listErr}, nil)
	if _, err := failed.List(); !errors.Is(err, listErr) {
		t.Fatalf("List of a failing store = %v", err)
	}
	if _, err := failed.Unused(nil); !errors.Is(err, listErr) {
		t.Fatalf("Unused of a failing store = %v", err)
	}
}

func TestPresumedTokensViewAndEnvironmentVariables(t *testing.T) {
	if _, err := PresumedTokens(nil, nil).View(APIToken); err == nil {
		t.Fatal("View without a store was accepted")
	}
	if got := PresumedTokens(nil, nil).EnvironmentVariables("team"); got != nil {
		t.Fatalf("EnvironmentVariables without a store = %q", got)
	}
	viewErr := errors.New("no such kind")
	failed := PresumedTokens(presumedTestStore{Store: NewMemoryStore(), viewErr: viewErr}, nil)
	if _, err := failed.View(APIToken); !errors.Is(err, viewErr) {
		t.Fatalf("View of a failing store = %v", err)
	}
	store := NewMemoryStore()
	diagnostics, err := store.View(ProviderDiagnostic)
	if err != nil {
		t.Fatal(err)
	}
	if err := diagnostics.Set("diag", "diagnostic-value"); err != nil {
		t.Fatal(err)
	}
	presumed := PresumedTokens(store, []string{"new"})
	view, err := presumed.View(ProviderDiagnostic)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.Get("diag"); !errors.Is(err, ErrPresumedToken) {
		t.Fatalf("a presumed view read a diagnostic credential: %v", err)
	}
	if present, err := view.Exists("diag"); err != nil || !present {
		t.Fatalf("diagnostic through a presumed view = %v, %v", present, err)
	}
	if present, err := view.Exists("new"); err != nil || present {
		t.Fatalf("a diagnostic view presumed an API Token: %v, %v", present, err)
	}
	apiView, err := presumed.View(APIToken)
	if err != nil {
		t.Fatal(err)
	}
	if present, err := apiView.Exists("new"); err != nil || !present {
		t.Fatalf("presumed provider through the API Token view = %v, %v", present, err)
	}
	vars := []string{"AIGW_TOKEN_TEAM"}
	if got := PresumedTokens(presumedTestStore{Store: NewMemoryStore(), vars: vars}, nil).EnvironmentVariables("team"); !slices.Equal(got, vars) {
		t.Fatalf("EnvironmentVariables = %q", got)
	}
}

func TestSlotEmptyOfAutomaticStoreWithInvalidSelection(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, backendChoiceName), []byte("invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	view := scopedView{store: &automaticStore{choice: newBackendChoice(root), selection: Selection{}}}
	if empty, err := view.slotEmpty("team"); empty || err != nil {
		t.Fatalf("slotEmpty of an unreadable automatic selection = %t, %v", empty, err)
	}
}
