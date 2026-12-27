## Context

`internal/adapter/codex/catalog.go` reads the installed Codex client's bundled model table for
`codexCatalogProjection` and `producerRepair`. `ReadBundledCatalog` and `ReadEffectiveCatalog`
construct `process.Runner{}` directly for `IdentifyExecutable` and `runCodexReadOnly`, while the
rest of the adapter takes its runner from `adapter.Dependencies.Runner` (for example
`adapter_verify.go`). In production `cli.NewApp` sets that runner to `process.Runner{}`, so the
two agree there. In acceptance tests `testApp` injects a `fakeRunner`, and the bypass makes every
Codex world execute its freshly written fixture binary.

The probe cache `bundledCatalogOnce` keeps one probe per program key (configured path, resolved
file, SHA-256, package version) for the life of the process.

## Goals / Non-Goals

**Goals:**

- The Codex catalog probe starts the client through the injected runner, and an acceptance run
  starts no Codex program for the catalog.
- Production behavior is unchanged: same runner, same 8 MiB stdout bound, same probe cache key.

**Non-Goals:**

- Changing the fixture programs, the fake runner's answers for other commands, or the exported
  real-client helpers' signatures.
- Touching other adapters or the process package.

## Decisions

### 1. Accept the runner as a dependency of the catalog probe

`codexBundledCatalog` becomes `func(process.VerificationRunner, string)`, and the runner is
threaded from `adapter.Dependencies.Runner` through `Plan`, `Apply`, `Inspect` and `Verify` to
`codexCatalogProjection` and `producerRepair`. The root cause is the probe creating a dependency
it should accept; suppressing the dialogs or changing the fixture would leave the bypass in place.

### 2. Keep the catalog's capture bound and fail closed on a missing runner

Only `process.Runner` carries a stdout bound. `catalogRunner` returns
`process.Runner{StdoutLimit: codexCatalogByteLimit}` for a `process.Runner` value and passes any
other runner through unchanged; `runCodexReadOnly` refuses a nil runner with the same message
`IdentifyExecutable` uses. A nil injected runner therefore fails the probe rather than starting a
real process. The exported `ReadBundledCatalog` and `ReadEffectiveCatalog` pass
`process.Runner{}` and keep their behavior for `tools/codex/catalogcheck` and the release tests.

### 3. Keep the probe cache keyed by the program

Production has one runner per process, and each acceptance world has its own program path, so
the key does not need the runner. Adding an arbitrary interface value to a map key would risk a
non-comparable dynamic type.

### 4. The fake runner answers the bundled-catalog probe with the fake table

`fakeRunner` already answers Codex's `--version` on its own. It now answers
`debug models --bundled` with the table that the fake Codex script prints, held in one constant
that both use. Acceptance worlds that used to see the probe fail now exercise catalog projection
with the fake table.

### 5. Regression test with a marker-writing program

The regression acceptance test points Codex at a script that writes a marker file and prints a
table that the fake runner does not print. It asserts that after `aigw sync` the marker is absent
and the written table holds the fake runner's listing. Before the fix the script runs and the
assertion fails; after it, the test passes and no process starts.

## Risks / Trade-offs

- Acceptance tests that relied on the probe failing now get a valid table and may assert a
  different file set or state record -> the selection-matrix and client-acceptance suites run in
  `mise run check` before the Change lands.
- A caller that constructs `adapter.Dependencies` without a runner gets a failed catalog probe
  instead of a started client -> intended: an unset dependency is an error, and production sets
  it in `cli.NewApp`.
