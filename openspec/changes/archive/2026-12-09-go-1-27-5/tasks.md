## 1. Declaration

- [x] 1.1 Declare `go = "1.27.5"` in `.config/mise/config.toml`, re-lock with
      `mise lock`, and confirm `.config/mise/mise.lock` holds 1.27.5 with
      checksums for linux-arm64, linux-amd64 and darwin-arm64;
      `mise install --locked` installs it and the locked `go version` prints
      go1.27.5. (63 targets checked, 1.27.4 pruned; `go version` prints
      `go1.27.5 darwin/arm64`.)
- [x] 1.2 Advance `go.mod` to `go 1.27.5`; under the locked toolchain,
      `go mod tidy -diff` reports no change. (rc=0, empty diff.)
- [x] 1.3 Name 1.27.5 and its distribution in the stdlib override of
      `.config/checks/dependencies/policy.toml`; `mise run dependencies:check`
      passes. (rc=0.)
- [x] 1.4 Record the toolchain in `CHANGELOG.md` under Unreleased, naming the
      packages its release note names as security-fixed and that it is taken
      inside the declared age as a security fix.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head, with the statement coverage
      and ticket recorded beside the result. (`e85e76e7`, 95.44% over the
      95.00% floor, ticket `check-go1275`.)
