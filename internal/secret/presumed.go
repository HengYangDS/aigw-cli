package secret

import (
	"errors"
	"slices"

	"aigw-cli/internal/domain"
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
	unused := make([]string, 0, len(listed))
	for _, id := range listed {
		if !slices.ContainsFunc(providers, func(provider string) bool { return domain.SameIdentifier(provider, id) }) {
			unused = append(unused, id)
		}
	}
	slices.Sort(unused)
	return slices.Compact(unused), nil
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
	return presumedStore{store: view, providers: presumed.providers}, nil
}

func (presumed presumedStore) EnvironmentVariables(account string) []string {
	if presumed.store == nil {
		return nil
	}
	return presumed.store.EnvironmentVariables(account)
}
