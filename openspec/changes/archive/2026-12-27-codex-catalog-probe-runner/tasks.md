## 1. Fix the probe seam

- [x] 1.1 Thread `adapter.Dependencies.Runner` through the Codex catalog probe: `catalog.go`, `probe_once.go`, `producer.go`, `reconcile.go`, `adapter.go` and `adapter_verify.go`; done when `go test ./internal/adapter/codex/...` passes and no `process.Runner{}` remains in the adapter path to the catalog probe. (2026-12-27 on 028c4bd06: `go test ./internal/adapter/codex/` passed 491 tests; the adapter path passes `deps.Runner` and only the exported real-client helpers build `process.Runner{}`.)
- [x] 1.2 Teach the acceptance `fakeRunner` to answer `debug models --bundled` with one shared fake table that the fake Codex script also prints; done when the acceptance package compiles and the existing Codex acceptance tests pass. (2026-12-27: `go vet ./internal/cli/acceptance/` clean; `TestCodexExtensionsDirectoryProducesTheModelTable` and the stopped-Codex tests pass.)
- [x] 1.3 Add the regression acceptance test: a Codex program that writes a marker when executed leaves the marker absent after `aigw sync`, and the written table holds the injected runner's listing; done when the test fails with the probe bypass restored and passes with the fix. (2026-12-27: `TestTheCatalogProbeUsesTheInjectedRunner` failed with the bypass restored — marker written — and passed with the fix.)
- [x] 1.4 Record the fix under `Unreleased` in `CHANGELOG.md`; done when `ethos lane format --check --json` passes. (2026-12-27: entry added under `Unreleased` > `Fixed`; the lane commit fast gates passed.)

## 2. Verification

- [x] 2.1 Run the Codex package tests and the selection-matrix acceptance tests; done when both pass on the lane head. (2026-12-27 on 028c4bd06: codex package 491 tests passed; selection-matrix `go test -tags=selection_matrix ./internal/cli/acceptance -run '^TestMatrix'` passed in 562 s under a two-core light-suite cap, mean 0.78 cores.)
- [x] 2.2 Check the repository; done when `mise run check` passes and `ethos prove --readiness --execute` passes. (2026-12-28 on ab0c2a72: lane check `codex4` passed rc0 at 02:47 with coverage 95.13%; `ethos prove --execute` passed 12 gates, attestation `46382f08…`.)
