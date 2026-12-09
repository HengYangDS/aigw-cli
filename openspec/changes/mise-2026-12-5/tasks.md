## 1. Declaration

- [x] 1.1 Pin `2026.12.5-debian` by index digest in the CUE authority and
      `jdx/mise-action` v5.6.0 by its commit; `go run ./tools/ci project --check`
      reports no drift and the generated GitHub workflows name both.
- [x] 1.2 Verify the host's shared Mise in `macosRunnerMise`: digest and version
      of `/opt/homebrew/bin/mise`, one job-owned symlink so the word `mise` runs
      it; the projection test fails on the old runner-owned text and passes with
      the new one (14 preflight subtests).
- [x] 1.3 Record the preflight's new reason and text digest in
      `.config/ci/retained-steps.toml`; the readiness proof reports no retained-step
      gap (`0cb14edc3`).
- [x] 1.4 Update the dependency maintenance guide and `CHANGELOG.md`.

## 2. Verification

- [x] 2.1 `mise run check` and `mise run dependencies:check` pass on the lane
      head: `0cb14edc3`, statement coverage 95.44% over the 95.00% floor, ticket
      `check-mise125b`.
