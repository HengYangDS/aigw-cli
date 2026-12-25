// Package secret owns Account credential storage and transactional replacement,
// and the private credential reader that native clients run for a Token. It
// never stores secrets in AIGW configuration or client projections.
package secret

import (
	"aigw-cli/internal/domain"
	"errors"
	"fmt"
)

// Service is the stable native-credential service identity owned by AIGW.
const Service = "AIGW_TOKEN"

var (
	// ErrNotFound reports that a requested credential slot is absent.
	ErrNotFound = errors.New("secret not found")
	// ErrEmpty reports a credential slot that holds an empty value, which no
	// provider accepts: like an absent one, it needs a Token stored again.
	ErrEmpty = errors.New("stored credential is empty")
	// errReadOnly reports that the selected credential backend cannot persist mutations.
	errReadOnly = errors.New("secret store is read-only")
)

// Store is the credential boundary used by Account-scoped AIGW operations and
// the one owner of what callers ask of a credential store.
type Store interface {
	Get(account string) (string, error)
	Set(account, value string) error
	Delete(account string) error
	Exists(account string) (bool, error)
	// Observe reports whether account's Token slot holds a Token that AIGW can use.
	Observe(account string) TokenObservation
	// List names the stored provider IDs. It reads no value.
	List() ([]string, error)
	// Unused names the stored Tokens whose provider is not one of providers.
	Unused(providers []string) ([]string, error)
	// ReadOnly reports whether the store cannot persist credential mutations.
	ReadOnly() bool
	// View returns a Store over one credential kind.
	View(kind Kind) (Store, error)
	// EnvironmentVariables names the account's variables that the read-only
	// environment view sees set.
	EnvironmentVariables(account string) []string
}

type credentialBackend interface {
	get(kind Kind, account string) (string, error)
	set(kind Kind, account, value string) error
	delete(kind Kind, account string) error
	exists(kind Kind, account string) (bool, error)
	// list names the providers that hold a stored Token. It reads no value,
	// prompts for nothing, and fails when the store would need either.
	list() ([]string, error)
}

// TokenState is the one judgement of a provider's Token that every command
// decides by.
type TokenState uint8

const (
	// TokenAbsent says that the store holds no Token of the provider that
	// AIGW can use: it has no slot, an empty one, or a Keychain item that
	// macOS refuses AIGW, whose refusal names its fix.
	TokenAbsent TokenState = iota
	// TokenUsable says that the slot holds a Token that AIGW can use.
	TokenUsable
	// TokenUnobservable says that the store cannot tell whether it has the
	// slot, as a locked keychain or a Token file that the file store refuses
	// cannot. For each client that uses the Token it counts as an absent one:
	// the client waits for it, and the command goes on for the others.
	TokenUnobservable
)

// TokenObservation is what AIGW learns of a provider's Token slot without the
// value reaching this process.
type TokenObservation struct {
	// Present says that the store has a slot for the provider.
	Present bool
	// Empty says that the slot holds no value, which is no Token.
	Empty bool
	// Refusal is the refusal of the slot's Keychain item when macOS refuses
	// AIGW that item while its keychain is unlocked. The item is there, and it
	// is no Token that AIGW can use; the refusal owns its title and its fix.
	Refusal *KeychainItemRefusedError
	// Unobserved is the store's failure to tell whether it has the slot, as
	// Exists returns it, kept for the report that names the failure and its
	// fix. The other fields are then zero.
	Unobserved error
}

// State judges the observation: a Token that AIGW can use, none, or one that
// the store cannot observe.
func (observation TokenObservation) State() TokenState {
	switch {
	case observation.Unobserved != nil:
		return TokenUnobservable
	case observation.Present && !observation.Empty && observation.Refusal == nil:
		return TokenUsable
	}
	return TokenAbsent
}

// Usable reports whether the slot holds a Token that AIGW can use: it is
// present, holds a value, and is no Keychain item that macOS refuses AIGW.
func (observation TokenObservation) Usable() bool {
	return observation.State() == TokenUsable
}

// slotEmptiness is implemented by a backend that tells whether a present slot
// holds nothing, from its metadata or from a read that keeps only emptiness.
type slotEmptiness interface {
	holdsNoValue(kind Kind, account string) (bool, error)
}

// emptinessObserved keeps of a backend's answer what a caller acts on:
// whether the slot is empty, or the refusal of its Keychain item. Any other
// failure is a slot that is not empty.
func emptinessObserved(empty bool, err error) (bool, error) {
	if _, refused := errors.AsType[*KeychainItemRefusedError](err); refused {
		return false, err
	}
	return err == nil && empty, nil
}

func validate(account, value string, requireValue bool) error {
	if !domain.ValidIdentifier(account) {
		return fmt.Errorf("invalid provider ID %q", account)
	}
	if requireValue && value == "" {
		return errors.New("empty secret refused")
	}
	return nil
}
