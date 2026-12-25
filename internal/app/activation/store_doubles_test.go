package activation

import "aigw-cli/internal/secret"

func (store deniedMetadataStore) Observe(account string) secret.TokenObservation {
	_, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	return secret.TokenObservation{}
}

func (deniedMetadataStore) List() ([]string, error) { return nil, nil }

func (deniedMetadataStore) Unused([]string) ([]string, error) { return nil, nil }

func (deniedMetadataStore) ReadOnly() bool { return false }

func (deniedMetadataStore) EnvironmentVariables(string) []string { return nil }

func (store deniedMetadataStore) View(secret.Kind) (secret.Store, error) { return store, nil }

func (store selectedMetadataStore) Observe(account string) secret.TokenObservation {
	present, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (store selectedMetadataStore) List() ([]string, error) { return nil, nil }

func (store selectedMetadataStore) Unused([]string) ([]string, error) { return nil, nil }

func (store selectedMetadataStore) ReadOnly() bool { return false }

func (store selectedMetadataStore) EnvironmentVariables(string) []string { return nil }

func (store selectedMetadataStore) View(secret.Kind) (secret.Store, error) { return store, nil }

func (store unobservedWritableStore) Observe(account string) secret.TokenObservation {
	present, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (store unobservedWritableStore) List() ([]string, error) { return nil, nil }

func (store unobservedWritableStore) Unused([]string) ([]string, error) { return nil, nil }

func (store unobservedWritableStore) ReadOnly() bool { return false }

func (store unobservedWritableStore) EnvironmentVariables(string) []string { return nil }

func (store unobservedWritableStore) View(secret.Kind) (secret.Store, error) { return store, nil }
