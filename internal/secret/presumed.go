package secret

import (
	"errors"
	"slices"
)

// ErrPresumedToken refuses a Token read or write during a preview.
var ErrPresumedToken = errors.New("a preview reads and writes no Token")

// PresumedTokens returns a store that answers that the named Accounts' Tokens
// are stored without consulting the credential store, and asks store every
// other question. It reads and writes no Token.
func PresumedTokens(store Store, providers []string) Store {
	return presumedStore{store: store, providers: slices.Clone(providers)}
}

type presumedStore struct {
	store     Store
	providers []string
}

func (presumed presumedStore) Get(string) (string, error) { return "", ErrPresumedToken }

func (presumed presumedStore) Set(string, string) error { return ErrPresumedToken }

func (presumed presumedStore) Delete(string) error { return ErrPresumedToken }

func (presumed presumedStore) Exists(account string) (bool, error) {
	if slices.Contains(presumed.providers, account) {
		return true, nil
	}
	if presumed.store == nil {
		return false, nil
	}
	return presumed.store.Exists(account)
}

func (presumed presumedStore) Observe(account string) TokenObservation {
	if slices.Contains(presumed.providers, account) {
		return TokenObservation{Present: true}
	}
	if presumed.store == nil {
		return TokenObservation{}
	}
	return presumed.store.Observe(account)
}

func (presumed presumedStore) List() ([]string, error) {
	names := slices.Clone(presumed.providers)
	if presumed.store != nil {
		listed, err := presumed.store.List()
		if err != nil {
			return nil, err
		}
		names = append(names, listed...)
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func (presumed presumedStore) Unused(providers []string) ([]string, error) {
	listed, err := presumed.List()
	if err != nil {
		return nil, err
	}
	slot := identitySlot
	if names, ok := presumed.store.(interface{ environmentSlotNames() bool }); ok && names.environmentSlotNames() {
		slot = EnvironmentKey
	}
	return unusedProviders(listed, providers, slot), nil
}

func (presumed presumedStore) ReadOnly() bool { return true }

func (presumed presumedStore) View(kind Kind) (Store, error) {
	if presumed.store == nil {
		return nil, errors.New("credential store is unavailable")
	}
	view, err := presumed.store.View(kind)
	if err != nil {
		return nil, err
	}
	// The presumption is of API Tokens; a diagnostic credential is never presumed.
	providers := presumed.providers
	if kind != APIToken {
		providers = nil
	}
	return presumedStore{store: view, providers: providers}, nil
}

func (presumed presumedStore) EnvironmentVariables(account string) []string {
	if presumed.store == nil {
		return nil
	}
	return presumed.store.EnvironmentVariables(account)
}
