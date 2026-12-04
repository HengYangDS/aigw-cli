## 1. Supply

- [x] 1.1 Pin Mise 2026.12.2 in the CUE authority, the Linux image by its index digest and the macOS runner executable
      by its digest, and `jdx/mise-action` v5.5.0 by its release commit; regenerate the projections. Done when
      `tools/ci project --check` reports no drift and the generated GitHub workflows install 2026.12.2.
- [x] 1.2 Advance Node, uv, glab, ShellCheck and typos in the Mise configuration and regenerate its lock with
      `mise lock` for linux-arm64, linux-x64 and macos-arm64. Done when `mise install --locked` installs each new
      release.
- [x] 1.3 Advance OpenSpec and prettier, remove the cross-spawn override and move the tar override in `package.json`,
      and refresh the npm lock under the release age. Done when registry signatures verify and every Change validates
      strictly.
- [x] 1.4 Advance `github.com/hiddeco/sshsig` to v0.5.0. Done when `go mod tidy -diff` reports nothing and the
      packages that import it pass their tests.
- [x] 1.5 Advance Codex, Claude Code and Hermes in the CUE authority's `nativeClients` and regenerate the projections.
      Done when `tools/ci project --check` reports no drift and the projection tests pass.
- [x] 1.6 Sweep again right before the proof and take every release that the release age admits by then, except Mise
      and the Renovate image. Done when the design's sources name the values taken.

## 2. Host

- [x] 2.1 Install the verified Mise 2026.12.2 executable as `/opt/mise-aigw-cli/2026.12.2/bin/mise` on the GitLab
      macOS ARM64 host, beside 2026.11.14, root-owned and not writable by the runner accounts, before the proposal's
      first GitLab pipeline. Done when, under `ci-aigw-review` and `ci-aigw-protected`, the path's `shasum -a 256`
      and `--version` equal the CUE pins. Owner: `ETHOS 仓库纳管`. Done 2026-12-05 about 01:16, by that session's relayed
      reading.

## 3. Verification

- [x] 3.1 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass.
