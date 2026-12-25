package secret

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"aigw-cli/internal/domain"
)

// Kind identifies a credential purpose independently of the selected storage
// backend. One backend owns every kind for an AIGW installation.
type Kind uint8

const (
	// APIToken identifies the credential used for model inference.
	APIToken Kind = iota
	// ProviderDiagnostic identifies credentials used only by an optional account diagnostic.
	ProviderDiagnostic
)

type scopedView struct {
	store        credentialBackend
	kind         Kind
	availability *availabilityObservation
}

type availabilityObservation struct {
	mutex sync.Mutex
	slots map[string]availabilityResult
	empty map[string]emptinessResult
}

// emptiness runs ask once per slot in this scope and keeps its answer:
// whether the slot is empty, or the refusal of its Keychain item.
func (observation *availabilityObservation) emptiness(slot string, ask func() (bool, error)) (bool, error) {
	observation.mutex.Lock()
	defer observation.mutex.Unlock()
	result, observed := observation.empty[slot]
	if !observed {
		result.empty, result.refusal = ask()
		if observation.empty == nil {
			observation.empty = map[string]emptinessResult{}
		}
		observation.empty[slot] = result
	}
	return result.empty, result.refusal
}

// forget drops what the scope observed of slot, presence and emptiness alike,
// before the operation changes the slot. The caller holds the mutex.
func (observation *availabilityObservation) forget(slot string) {
	delete(observation.slots, slot)
	delete(observation.empty, slot)
}

type availabilityResult struct {
	present bool
	err     error
}

type emptinessResult struct {
	empty   bool
	refusal error
}

// over returns store observing through the scope, or store itself when it is
// not AIGW's typed view.
func (observation *availabilityObservation) over(store Store) Store {
	view, ok := store.(scopedView)
	if !ok {
		return store
	}
	view.availability = observation
	return view
}

// ObserveAvailability starts one operation's presence-metadata scope over one
// credential view, as ObserveCredentials does over an installation's two.
// Purpose views that are derived from the result share its scope.
func ObserveAvailability(store Store) Store {
	observed, _ := ObserveCredentials(store, nil)
	return observed
}

// ObserveCredentials starts one operation's presence-metadata scope over the
// two views of an installation's credentials: tokens, its providers' Tokens,
// and balance, their balance credentials. In the scope each fact of a slot's
// availability is asked of the backend once, through whichever view, and a
// write or a removal through either view makes the scope forget that slot. It
// changes no backend, caches no credential read and leaves its arguments as
// they are; each new operation gets fresh observations, including prior
// errors. A store without AIGW's typed backend, such as a double that a test
// supplies, returns unchanged, and the other one still observes through the
// scope.
func ObserveCredentials(tokens Store, balance DiagnosticCredentialStore) (Store, DiagnosticCredentialStore) {
	scope := &availabilityObservation{slots: map[string]availabilityResult{}}
	if typed, ok := balance.(diagnosticCredentialStore); ok {
		balance = diagnosticCredentialStore{backend: scope.over(typed.backend)}
	}
	return scope.over(tokens), balance
}

// View returns a Store over one credential kind without selecting, probing,
// or falling back to another backend.
func (view scopedView) View(kind Kind) (Store, error) {
	if kind != APIToken && kind != ProviderDiagnostic {
		return nil, fmt.Errorf("unsupported credential kind %d", kind)
	}
	view.kind = kind
	return view, nil
}

func (view scopedView) Get(account string) (string, error) {
	if err := validate(account, "", false); err != nil {
		return "", err
	}
	return view.store.get(view.kind, account)
}

func (view scopedView) Set(account, value string) error {
	if err := validate(account, value, true); err != nil {
		return err
	}
	if view.availability != nil {
		view.availability.mutex.Lock()
		defer view.availability.mutex.Unlock()
		view.availability.forget(slotName(view.kind, account))
	}
	return view.store.set(view.kind, account, value)
}

func (view scopedView) Delete(account string) error {
	if err := validate(account, "", false); err != nil {
		return err
	}
	if view.availability != nil {
		view.availability.mutex.Lock()
		defer view.availability.mutex.Unlock()
		view.availability.forget(slotName(view.kind, account))
	}
	return view.store.delete(view.kind, account)
}

func (view scopedView) Exists(account string) (bool, error) {
	if err := validate(account, "", false); err != nil {
		return false, err
	}
	if view.availability == nil {
		return view.store.exists(view.kind, account)
	}
	view.availability.mutex.Lock()
	defer view.availability.mutex.Unlock()
	slot := slotName(view.kind, account)
	result, observed := view.availability.slots[slot]
	if !observed {
		result.present, result.err = view.store.exists(view.kind, account)
		view.availability.slots[slot] = result
	}
	return result.present, result.err
}

func (view scopedView) ReadOnly() bool {
	_, environment := view.store.(environmentStore)
	return environment
}

// Observe reports whether account's Token slot holds a Token that AIGW can use,
// asking the backend once per slot in this scope.
func (view scopedView) Observe(account string) TokenObservation {
	present, err := view.Exists(account)
	switch {
	case err != nil:
		return TokenObservation{Unobserved: err}
	case !present:
		return TokenObservation{}
	}
	empty, err := view.slotEmpty(account)
	refusal, _ := errors.AsType[*KeychainItemRefusedError](err)
	return TokenObservation{Present: true, Empty: empty, Refusal: refusal}
}

// slotEmpty reports that the backend's metadata shows account's Token slot
// present and empty, which holds no Token. A backend whose metadata and reader
// cannot tell reports false, and its Get reports ErrEmpty. The one observation
// that fails is of a Keychain item that macOS refuses AIGW while its keychain
// is unlocked, whose refusal it returns: that item is there, and it is no Token
// that AIGW can use. Every other observation that fails reports a slot that is
// not empty.
func (view scopedView) slotEmpty(account string) (bool, error) {
	backend := view.store
	if automatic, ok := backend.(*automaticStore); ok {
		selected, err := automatic.resolve()
		if err != nil {
			return false, nil
		}
		backend = selected
	}
	observer, ok := backend.(slotEmptiness)
	if !ok {
		return false, nil
	}
	ask := func() (bool, error) { return emptinessObserved(observer.holdsNoValue(view.kind, account)) }
	if view.availability != nil {
		return view.availability.emptiness(slotName(view.kind, account), ask)
	}
	return ask()
}

// List names the stored provider IDs. It reads no value, prompts for nothing,
// and fails when the backend would need either.
func (view scopedView) List() ([]string, error) {
	listed, err := view.store.list()
	if err != nil {
		return nil, fmt.Errorf("name the stored Tokens: %w", err)
	}
	return listed, nil
}

// Unused returns, sorted, the provider IDs of the stored Tokens whose provider
// is not one of providers, ignoring case, because a file system that ignores
// case keeps both spellings in one slot.
func (view scopedView) Unused(providers []string) ([]string, error) {
	listed, err := view.List()
	if err != nil {
		return nil, err
	}
	slot := identitySlot
	if _, environment := view.store.(environmentStore); environment {
		slot = EnvironmentKey
	}
	return unusedProviders(listed, providers, slot), nil
}

// environmentSlotNames reports whether the view names slots by environment
// variable, which only the read-only environment backend does.
func (view scopedView) environmentSlotNames() bool {
	_, environment := view.store.(environmentStore)
	return environment
}

func identitySlot(id string) string { return id }

// unusedProviders returns, sorted, the provider IDs of listed whose provider is
// not one of providers, comparing the names through slot.
func unusedProviders(listed, providers []string, slot func(string) string) []string {
	unused := make([]string, 0, len(listed))
	for _, id := range listed {
		if !slices.ContainsFunc(providers, func(provider string) bool { return domain.SameIdentifier(slot(provider), slot(id)) }) {
			unused = append(unused, id)
		}
	}
	slices.Sort(unused)
	return slices.Compact(unused)
}

func backendStore(store Store) credentialBackend {
	if view, ok := store.(scopedView); ok {
		return view.store
	}
	return nil
}

func slotName(kind Kind, account string) string {
	if kind == ProviderDiagnostic {
		return "diagnostic@" + account
	}
	return account
}
