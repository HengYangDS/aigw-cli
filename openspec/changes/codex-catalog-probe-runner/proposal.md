## Why

On 2026-12-27 between 21:46 and 21:56 local, a `mise run check` of the selection-matrix
acceptance suite made macOS `CoreServicesUIAgent` show dozens of code-evaluation dialogs (83 to
114 per minute, baseline 1 to 5) and `XprotectService` activate 346 to 509 times a minute
(baseline 16 to 40). The Codex adapter's bundled-catalog probe builds its own `process.Runner{}`
instead of using the runner that `adapter.Dependencies` injects. The acceptance suite injects a
fake runner so that no client program starts, but the probe bypasses it and executes each test
world's freshly written fixture binary; macOS Gatekeeper evaluates every new executable, and the
evaluation raises the dialogs. A control experiment that ran eight fresh copies of a tiny Go
program produced eight `XprotectService` activations and two `CoreServicesUIAgent` dialogs.

## What Changes

- The Codex catalog probe runs through the runner that `adapter.Dependencies` carries, from
  `Plan`, `Apply`, `Inspect` and `Verify`, and keeps the catalog's 8 MiB capture bound for the
  process runner.
- The exported real-client helpers `ReadBundledCatalog` and `ReadEffectiveCatalog` keep their
  signatures and pass the process runner themselves, so `tools/codex/catalogcheck` and the
  release verification stay unchanged.
- The acceptance fake runner answers Codex's bundled-catalog probe with the same fake table that
  the fake Codex program prints.
- A regression acceptance test asserts that a sync of a Codex program that would write a marker
  when executed leaves the marker absent and takes its table from the injected runner.

**BREAKING**: none. Production still starts the installed Codex through the process runner with
the same capture bound.

Out of scope: changing how the acceptance suite's client programs are built; macOS code
evaluation policy; any other adapter's runner use, which already goes through
`adapter.Dependencies`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: the Change repairs a dependency-injection
defect. The one user-visible change is that Codex's synchronization and withdrawal recoveries
now name the model catalog sidecar beside the configuration; no command, document shape or
profile section changes.

## Impact

`internal/adapter/codex/catalog.go`, `probe_once.go`, `producer.go`, `reconcile.go`,
`adapter.go`, `adapter_verify.go`, `unrecorded.go` and `config.go`;
`internal/platform/process/runner.go` and `internal/adapter/support.go` for a runner wrapper's
stdout bound; the Codex package tests that replace the probe; `internal/cli/acceptance/`,
`internal/app/synchronization/` and `internal/cli/client/` fixtures and the new regression
test; `CHANGELOG.md`.
