## Why

The repository takes every declared input at the latest stable release that its 24-hour release age admits. The owner
asked on 2026-12-08 at 05:51 CST that every governed repository move its supply to the latest stable release the
release age admits, each in its own lane. A sweep at `dev e8075bea2` between 20:48 and 21:45 CST found moves in four
classes of input — three Mise tools, one npm package, fourteen Go modules, the two native clients and the Renovate
image — most of which `supply-refresh-dec05` held only because they were under 24 hours old at its final sweep.

## What Changes

- `uv` 0.13.12 to 0.13.13, `gh` 2.106.0 to 2.106.1 and `github:goreleaser/goreleaser` 2.20.3 to 2.20.5 in
  `.config/mise/config.toml`, with `.config/mise/mise.lock` re-locked for the three platforms it declares.
- `js-yaml` 5.5.0 to 5.5.1 in `package.json` and `package-lock.json`. The root manifest also gains
  `"license": "MIT"`, which states the SPDX expression the tracked LICENSE already grants; ETHOS's
  `declared-license-grant` reports a manifest without one from the release that arms it.
- Six Go modules to the newest release the floor admits: `github.com/hiddeco/sshsig` v0.5.0 to v0.6.0,
  `charm.land/bubbletea/v2` v2.1.1 to v2.2.0, `charm.land/bubbles/v2` v2.2.1 to v2.2.2,
  `github.com/charmbracelet/ultraviolet`, `github.com/rivo/uniseg` and `golang.org/x/crypto` v0.59.0 to v0.60.0.
  Nine more modules have a newer release that no package in the build selects; they stay, and the design says so.
- Codex 0.173.0 to 0.174.0 and Claude Code 2.1.336 to 2.1.337 in the CUE authority's native clients, with the
  pipelines generated from it.
- The Renovate image 45.3.2 to 45.19.1, by its index digest `sha256:c035f16b5820f039e247062d441394e6d4fc3f9ee666a038ca9fddba2fe9af40`.
- Held, with the reason in the design: the Mise image 2026.12.5 and `jdx/mise-action` v5.6.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.

## Impact

`.config/mise/config.toml` and `.config/mise/mise.lock`, `package.json` and `package-lock.json`, `go.mod` and
`go.sum`, `.config/ci/pipeline.cue` and the GitHub and GitLab pipelines generated from it.

- **Authority boundary:** each pin stays with its one declared owner. The GitLab macOS host installs the Mise
  executable its runner-owned directory serves; that installation belongs to the owner of the CI hosts and is why
  the Mise image is held (design.md).
- **Non-goals:** a change of any supply rule; the host's shared Homebrew Mise; the supply of
  openai-responses-proxy, which its own session owns.
- No product behavior change, so no changelog entry.
