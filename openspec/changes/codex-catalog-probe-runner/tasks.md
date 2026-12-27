## 1. Fix the probe seam

- [ ] 1.1 Thread `adapter.Dependencies.Runner` through the Codex catalog probe: `catalog.go`, `probe_once.go`, `producer.go`, `reconcile.go`, `adapter.go` and `adapter_verify.go`; done when `go test ./internal/adapter/codex/...` passes and no `process.Runner{}` remains in the adapter path to the catalog probe.
- [ ] 1.2 Teach the acceptance `fakeRunner` to answer `debug models --bundled` with one shared fake table that the fake Codex script also prints; done when the acceptance package compiles and the existing Codex acceptance tests pass.
- [ ] 1.3 Add the regression acceptance test: a Codex program that writes a marker when executed leaves the marker absent after `aigw sync`, and the written table holds the injected runner's listing; done when the test fails with the probe bypass restored and passes with the fix.
- [ ] 1.4 Record the fix under `Unreleased` in `CHANGELOG.md`; done when `ethos lane format --check --json` passes.

## 2. Verification

- [ ] 2.1 Run the Codex package tests and the selection-matrix acceptance tests; done when both pass on the lane head.
- [ ] 2.2 Check the repository; done when `mise run check` passes and `ethos prove --readiness --execute` passes.
