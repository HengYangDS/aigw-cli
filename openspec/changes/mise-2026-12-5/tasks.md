## 1. Declaration

- [ ] 1.1 Pin `2026.12.5-debian` by index digest in the CUE authority and
      `jdx/mise-action` v5.6.0 by its commit; `go run ./tools/ci project --check`
      reports no drift and the generated GitHub workflows name both.
- [ ] 1.2 Verify the host's shared Mise in `macosRunnerMise`: digest and version
      of `/opt/homebrew/bin/mise`, one job-owned symlink so the word `mise` runs
      it; the projection test fails on the old runner-owned text and passes with
      the new one.
- [ ] 1.3 Record the preflight's new reason in `.config/ci/retained-steps.toml`.
- [ ] 1.4 Update the dependency maintenance guide and `CHANGELOG.md`.

## 2. Host

- [ ] 2.1 After this Change lands on `gitlab/dev` and `gitlab/main` with no open
      merge request lacking it, remove `/opt/mise-aigw-cli` on the GitLab macOS
      ARM64 host; `prlctl exec` shows the path absent and both runner accounts
      still print `2026.12.5` from `/opt/homebrew/bin/mise`.

## 3. Verification

- [ ] 3.1 `mise run check` and `mise run dependencies:check` pass on the lane
      head.
- [ ] 3.2 The hosted graph passes at the proposal head; each macOS job prints the
      verified shared release.
