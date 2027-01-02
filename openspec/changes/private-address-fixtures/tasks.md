## 1. Fixtures

- [x] 1.1 Assemble the private-address fixtures from parts in the four test files: `internal/cli/acceptance/status_test.go`, `internal/domain/endpoint_test.go`, `internal/program/source_test.go`, `tools/release/construction/build_test.go`. Done when no line of these files matches the repository paradigm's private-address pattern and each test's runtime value is unchanged.
- [x] 1.2 `go test ./internal/cli/acceptance ./internal/domain ./internal/program ./tools/release/construction` passes on the lane head.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head. (Met 2027-01-01: the check gate set passed in the full proof at lane head `cffad1bec` (its rebuilt twin is `ac7428066`).)
- [x] 2.2 The full proof on the lane head passes. (Met 2027-01-01: full proof pass at lane head `cffad1bec` (its rebuilt twin is `ac7428066`).)
