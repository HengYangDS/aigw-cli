## 1. The graph and the command

- [x] 1.1 Add the `Fast` mark to `qualityGate` in `tools/ci/quality.go` and set it on the seven gates of design.md
      Decision 3. Done when the graph's validation passes with the marks.
- [x] 1.2 Add the `fast` command to `tools/ci/main.go`, running the marked gates under their ids. Done when `go run
      ./tools/ci fast` passes on the lane.
- [x] 1.3 Refuse, in the graph's validation, a graph with no mark and a mark on a source-only gate. Done when
      `TestQualityGraphRefusesAnUnusableFastSet` passes.
- [x] 1.4 Add tests for the command in `tools/ci/quality_selection_test.go`: the marked gates in order, each named
      before it runs, and an argument refused. Done when `go test ./tools/ci/ -run '^(TestFast|TestQualityAndGate)'`
      passes, and the first test fails when the command ignores the mark.
- [x] 1.5 Count what `ci fast` runs in the proof's division of the graph in `tools/ci/ethos_profile_test.go`. Done
      when `TestEthosProofRunsEachQualityGateOnce` passes, and fails for a proof gate that calls `ci fast`.

## 2. Verification

- [x] 2.1 Measure `go run ./tools/ci fast` on the lane with the host's light-work measure. Done when design.md records
      its wall time and both processor measures.
- [ ] 2.2 Run `mise run check` on the lane head. Done when it passes with statement coverage above the floor of
      `.config/checks/coverage/policy.toml`.
