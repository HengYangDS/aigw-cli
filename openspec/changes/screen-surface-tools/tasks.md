# Tasks: Screen Surface For Repository Tools

## 1. Implementation

- [x] 1.1 Add `terminal.Logger` with its tests in `internal/terminal/log_test.go`, and move the environment
      map to `terminal.Environment` with `internal/cli/app.go` calling it; `go test ./internal/terminal ./internal/cli/...`
      passes. (Evidence: `go test ./internal/terminal` ok; `internal/cli/...` passed in the package run below.)
- [x] 1.2 Place `internal/terminal` in its own layer row below the `internal/app` rows and lower the `tools`
      floor to `internal/terminal` in `.config/checks/architecture/policy.toml`, updating its comment;
      `go run ./tools/architecture --root .` passes. (A `tools` seam is refused: it may name only its own
      subtree at or below its row.) (Evidence: `ok: true`, `total: 0`.)
- [x] 1.3 Change `tools/forge` so `run` returns its message and `execute` renders the frame on the given
      stdout; discard flag-set output; update the forge tests and assert the frame; `go test ./tools/forge`
      passes. (Evidence: 62 passed.)
- [x] 1.4 Send the diagnostics of `tools/ci/main.go`, `tools/team/main.go` and `tools/gitfixture/gitfixture.go`
      through `terminal.Logger`; `go test ./tools/ci ./tools/team ./tools/gitfixture` passes. (Evidence: passed
      under `mise exec --locked`.)
- [x] 1.5 Add `tools/ci/presentation.mjs`; write the `lint.mjs` and `release-age.mjs` results as frames on
      standard output and update their tests; `node --test tools/ci/test/text.test.mjs
      tools/ci/test/release-age.test.mjs` passes. (Evidence: 50 of 50 passed.)
- [x] 1.6 Run ETHOS dev's Screen Surface scan against this lane's worktree and record its result in the
      design; all seven gaps are gone. (Evidence: `[]`, `total 0`; recorded under Verification.)

## 2. Local gates

- [x] 2.1 Run the repository fast gates in the lane; record the result. (Evidence: `fast gates ok` in the
      commit step of `e9a2227bd`.)
- [x] 2.2 Run the lane check on the implementation head; record the ticket and result in the design.
      (Evidence: ticket `check-screen-surface`, `check=0`, coverage 95.13%; recorded under Verification.)
- [x] 2.3 Obtain an independent review of the Change's range and answer its findings in code or in the design.
      (Evidence: first read `7568efebe..e9a2227bd` and follow-up `e9a2227bd..cb9850494`, verdict approve;
      answers in the design's Review answers; the flag-error nit is fixed in `fe4f95e5d`.)
