## 1. The graph and the command

- [x] 1.1 Add the `Fast` mark to `qualityGate` in `tools/ci/quality.go` and set it on the seven gates of design.md
      Decision 3. Done when the graph's validation passes with the marks.
- [x] 1.2 Add the `fast` command to `tools/ci/main.go`, running the marked gates under their ids, which the runner in
      `tools/ci/execution.go` prints and names in a failure. Done when `go run ./tools/ci fast` passes on the lane.
- [x] 1.3 Refuse, in the graph's validation, a graph with no mark and a mark on a gate that `quality` does not run.
      Done when `TestQualityGraphRefusesAnUnusableFastSet` passes, matching each refusal's own message.
- [x] 1.4 Add tests for the command in `tools/ci/quality_selection_test.go`: the marked gates in order, each named
      before it runs; a failing gate named and the rest not run; nothing run when the graph cannot be validated; an
      argument refused. Done when `go test ./tools/ci/ -run '^(TestFast|TestQualityAndGate)'` passes, and each test
      fails when the behavior it pins is removed.
- [x] 1.5 Count what `ci fast` runs in the proof's division of the graph in `tools/ci/ethos_profile_test.go`. Done
      when `TestEthosProofRunsEachQualityGateOnce` and `TestProofGateRunsCountsTheFastGates` pass.

## 2. Verification

- [x] 2.1 Measure `go run ./tools/ci fast` on the lane with the host's light-work measure. Done when design.md records
      its wall time and both processor measures.
- [x] 2.2 Run `mise run check` on the lane head. Done when it passes with statement coverage above the floor of
      `.config/checks/coverage/policy.toml` (2026-12-12, `72653d8b8`, ticket `check-c1212b`: rc 0, 95.45% of 24,090
      statements against a floor of 95.00%).
