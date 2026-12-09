## 1. Declaration

- [ ] 1.1 Declare `go = "1.27.5"` in `.config/mise/config.toml`, re-lock with
      `mise lock`, and confirm `.config/mise/mise.lock` holds 1.27.5 with
      checksums for linux-arm64, linux-amd64 and darwin-arm64;
      `mise install --locked` installs it and the locked `go version` prints
      go1.27.5.
- [ ] 1.2 Advance `go.mod` to `go 1.27.5`; under the locked toolchain,
      `go mod tidy -diff` reports no change.
- [ ] 1.3 Name 1.27.5 and its distribution in the stdlib override of
      `.config/checks/dependencies/policy.toml`; `mise run dependencies:check`
      passes.
- [ ] 1.4 Record the toolchain in `CHANGELOG.md` under Unreleased, naming the
      packages its release note names as security-fixed and that it is taken
      inside the declared age as a security fix.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head, with the statement coverage
      and ticket recorded beside the result.
