package client

import "aigw-cli/internal/secret"

func (s *countingSecretStore) Observe(account string) secret.TokenObservation {
	present, err := s.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (s *countingSecretStore) List() ([]string, error) { return nil, nil }

func (s *countingSecretStore) Unused([]string) ([]string, error) { return nil, nil }

func (s *countingSecretStore) ReadOnly() bool { return false }

func (s *countingSecretStore) EnvironmentVariables(string) []string { return nil }

func (s *countingSecretStore) View(secret.Kind) (secret.Store, error) { return s, nil }

func (store *missingTokenStore) Observe(account string) secret.TokenObservation {
	present, err := store.Exists(account)
	if err != nil {
		return secret.TokenObservation{Unobserved: err}
	}
	if !present {
		return secret.TokenObservation{}
	}
	return secret.TokenObservation{Present: true}
}

func (store *missingTokenStore) List() ([]string, error) { return nil, nil }

func (store *missingTokenStore) Unused([]string) ([]string, error) { return nil, nil }

func (store *missingTokenStore) ReadOnly() bool { return false }

func (store *missingTokenStore) EnvironmentVariables(string) []string { return nil }

func (store *missingTokenStore) View(secret.Kind) (secret.Store, error) { return store, nil }

// missingTokenStore holds no Token, as after the provider's Token was removed.
type missingTokenStore struct{ countingSecretStore }

func (*missingTokenStore) Exists(string) (bool, error) { return false, nil }
