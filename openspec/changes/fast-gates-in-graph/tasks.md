## 1. The graph and the command

- [x] 1.1 Add the `Fast` mark to `qualityGate` in `tools/ci/quality.go` and set it on the seven gates of design.md
      Decision 3. Add the `fast` command to `tools/ci/main.go`; it validates the graph and runs the marked gates.
      Done when `go run ./tools/ci fast` passes on the lane.
- [x] 1.2 Add tests to `tools/ci/quality_selection_test.go`. One runs `fast` and expects exactly the marked gates in
      the graph's order, and at least one. The other expects an argument to be refused before any command runs.
      Done when `go test ./tools/ci/ -run '^(TestFast|TestQualityAndGate)'` passes, and the first test fails when the
      command ignores the mark.

## 2. Verification

- [x] 2.1 Measure `go run ./tools/ci fast` on the lane with the host's light-work measure. Done when design.md records
      its wall time and both processor measures.
- [ ] 2.2 Run `mise run check` on the lane head. Done when it passes with statement coverage above the floor of
      `.config/checks/coverage/policy.toml`.
