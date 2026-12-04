## Why

The repository takes every declared input at its latest stable release that its 24-hour release age admits. On
2026-12-05 the owner asked for the whole supply chain at its latest stable release. A sweep at dev `eb58cf319` between
00:35 and 01:10 CST found moves in every class of input: the CI Mise and its action, five Mise tools, the three native
clients, two npm packages and an npm override, and one Go module.

## What Changes

- Mise 2026.11.14 to 2026.12.2: the GitLab Linux image by its index digest, which also sets the release that GitHub's
  mise-action installs, and the digest of AIGW's runner-owned executable on GitLab's macOS ARM64 host, in the
  directory that the release names. `jdx/mise-action` v5.4.0 to v5.5.0 by its release commit.
- Node 26.13.1 to 26.14.0, uv 0.13.10 to 0.13.12, glab 1.133.0 to 1.135.0, ShellCheck 0.11.0 to 0.12.0 and typos
  1.52.2 to 1.53.0 in the Mise configuration, with their lock.
- Codex 0.172.0 to 0.173.0, Claude Code 2.1.332 to 2.1.336 and Hermes v0.23.5 to v0.23.6 in the CUE authority's
  native clients.
- OpenSpec 2.2.0 to 2.3.0 and prettier 3.10.1 to 3.10.2 in the npm lock. OpenSpec 2.3.0 pins cross-spawn 7.1.2
  itself, so the cross-spawn override leaves; the tar override stays, because `skills` 1.9.0 under OpenSpec 2.3.0
  still requires tar 7, and moves to tar 8.1.2, the highest fixed release, which the release age admitted before the
  final sweep. The lock also takes brace-expansion 5.1.2, which OpenSpec's range admits.
- `github.com/hiddeco/sshsig` v0.2.0 to v0.5.0.
- Held, with the reason in the design: the Renovate image 45.15.1, Mise 2026.12.3, and gh 2.106.1, GoReleaser 2.20.4,
  uv 0.13.13, sshsig v0.5.1, Codex 0.174.0 and Claude Code 2.1.337, which were under 24 hours old at the final sweep.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.
The override changes follow the supply-chain requirement `A vulnerable exact transitive pin is overridden`: its
scenario `The dependency adopts a fixed release` removes the cross-spawn override, and the tar override moves to the
highest fixed stable release (design.md).

## Impact

`.config/ci/pipeline.cue` and the GitHub and GitLab pipelines generated from it, `.config/mise/config.toml` and
`.config/mise/mise.lock`, `package.json` and `package-lock.json`, `go.mod` and `go.sum`.

- **Authority boundary:** each pin stays with its one declared owner. The GitLab macOS host needs the verified
  2026.12.2 executable in its release directory before the proposal's first GitLab pipeline; that installation and
  the later removal of the 2026.11.14 directory belong to the owner of the CI hosts (design.md, Migration Plan).
- **Non-goals:** the held releases; any change of a supply rule; the host's shared Homebrew Mise; the supply of
  openai-responses-proxy, which its own session owns.
- No product behavior changes, so no changelog entry: sshsig v0.5.0 verifies AIGW's artifact signatures as before,
  and its stricter checks refuse only inputs that AIGW's own signatures never contain: every release signer is an
  Ed25519 key.
