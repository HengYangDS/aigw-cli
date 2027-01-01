## 1. Fixtures

- [ ] 1.1 Assemble the private-address fixtures from parts in the four test files: `internal/cli/acceptance/status_test.go`, `internal/domain/endpoint_test.go`, `internal/program/source_test.go`, `tools/release/construction/build_test.go`. Done when no line of these files matches the repository paradigm's private-address pattern and each test's runtime value is unchanged.
- [ ] 1.2 `go test ./internal/cli/acceptance ./internal/domain ./internal/program ./tools/release/construction` passes on the lane head.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head.
- [ ] 2.2 The full proof on the lane head passes.
