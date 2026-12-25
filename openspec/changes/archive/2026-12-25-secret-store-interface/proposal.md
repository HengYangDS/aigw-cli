# Secret Store Interface

## Why

Callers hold `secret.Store` for four methods, yet every capability they act on
is reached through type assertions in package functions: whether a Token slot is
usable (`ObserveToken`), whether the store can be written (`IsReadOnly`), which
Tokens exist (`UnusedTokens`), which environment variables a provider sets
(`EnvironmentVariables`) and the diagnostic view (`ForKind`). Knowing what a
credential store can answer means reading several types across `internal/secret`,
and a preview hand-writes an `ObserveToken` method on a struct to stand in for a
store.

## What Changes

- `secret.Store` becomes the one credential-backend interface and gains
  `Observe(account) TokenObservation`, `List() ([]string, error)`,
  `Unused(providers []string) ([]string, error)`, `ReadOnly() bool`,
  `View(Kind) (Store, error)` and `EnvironmentVariables(account) []string`.
- The free functions `ObserveToken`, `IsReadOnly`, `UnusedTokens`, `ForKind` and
  `EnvironmentVariables` are removed; callers use the methods.
- Every backend implements the same contract behind `scopedView`, which stays the
  one adapter carrying the kind and the per-operation availability scope.
- The preview stand-in moves into `secret` as `PresumedTokens(store, providers)`, a
  store variant instead of the hand-written struct in synchronization.
- Valid inputs keep every existing behaviour.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes no product behavior; `.openspec.yaml` declares
`skip_specs: true`.

## Impact

`internal/secret` (the `Store` interface, `scopedView`, backend adapters, the
presumed-Token variant), every caller that observes or lists credentials, and the
test doubles that implement `secret.Store`.
