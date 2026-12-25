# Design: Secret Store Interface

## Context

The architecture review named candidate 1: `secret.Store` is shallow. It has four
methods (`Get`, `Set`, `Delete`, `Exists`), and the rest of what callers act on is
discovered by type assertions in free functions: `ObserveToken` asserts an
anonymous `ObserveToken(account)` method or unwraps `scopedView` to reach
`tokenSlotEmpty`; `IsReadOnly` asserts `ReadOnly() bool`; `UnusedTokens` unwraps to
`credentialBackend.list()` and special-cases `environmentStore`;
`EnvironmentVariables` unwraps to `environmentStore`; `ForKind` unwraps
`scopedView`. The preview in `synchronization` hand-writes an `ObserveToken` method
to stand in for a store.

## Goals / Non-Goals

**Goals:**

- One `secret.Store` interface answers every question callers ask of a credential
  store, with no capability discovery by type assertion outside `internal/secret`.
- `scopedView` remains the one adapter that carries the credential kind and the
  per-operation availability scope.
- The preview uses a store variant in `secret` instead of a hand-written struct in
  `synchronization`.
- Tests cross the same interface as callers.

**Non-Goals:**

- No change to backend selection, on-disk formats, keyring worker protocol or the
  read-only environment semantics.
- The Token-readiness consolidation (candidate 2) and the credential-reader
  lifecycle (candidate 3) are separate changes; this change leaves one seam for them.

## Decisions

### Store methods

`Store` gains `Observe(account) TokenObservation`, `List() ([]string, error)`,
`Unused(providers []string) ([]string, error)`, `ReadOnly() bool`,
`View(Kind) (Store, error)` and `EnvironmentVariables(account) []string`. The free
functions become methods or disappear: `ObserveToken` becomes `Observe`,
`UnusedTokens` becomes `Unused`, `IsReadOnly` becomes `ReadOnly`, `ForKind` becomes
`View`, and `EnvironmentVariables(store, account)` becomes
`EnvironmentVariables(account)`.

### Backends

The file, keyring, memory and automatic backends implement the internal kind-aware
backend contract; `scopedView` exposes it as the public `Store` and answers `List`,
`Unused`, `ReadOnly`, `View` and `EnvironmentVariables` for them. The environment
backend supplies its list and variable names, reports `ReadOnly() == true` through
every view over it, and keeps refusing `Set` and `Delete` with the read-only error.
`automaticStore` resolves the selected backend and delegates every method.
Observation and emptiness caching stay inside `scopedView`, where the per-operation
availability scope already lives; the internal `slotEmptiness` seam remains
internal.

### Preview variant

`secret.PresumedTokens(store, providers)` returns a `Store` that reports the named
providers' API Tokens as usable without reading them. Presence and observation of
other accounts come from `store`; `List` and `Unused` add the presumed providers to
the store's, and `Unused` compares names as the underlying store does. `ReadOnly()`
is true because a preview persists nothing, and read and write calls fail with the
preview refusal. `View` carries the presumption only for `APIToken`; a diagnostic
view delegates without presuming an API Token. A nil underlying store answers an
empty Token observation and no variables. `synchronization` uses it in place of
`presumedTokens`.

## Risks / Trade-offs

- Adding methods to `Store` means every test double in other packages that
  implements the four methods gains the new ones. This is mechanical and keeps
  doubles honest about what they answer.
- A nil `Store` no longer has a free function that tolerates it; callers that hold
  a possibly nil store check for nil where a nil store means "no Token".
- `Observe` now runs on the store value the caller holds; a double that implements
  `Observe` directly no longer needs `Exists` to agree with it, which matches the
  previous anonymous-method behaviour.
