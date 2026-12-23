# Move the ETHOS Pin to 0.2.0

## Why

ETHOS 0.2.0 was released on 2026-12-23 (GitHub tag `v0.2.0`, peeling to commit `4521849e`), ending the
0.2.0 beta series this repository pinned at `0.2.0-beta.18` earlier the same day. The owner approved on
2026-12-23 15:24 moving every managed repository to the stable release; the peer session `ETHOS 仓库纳管`
relayed the request.

## What Changes

- `.config/mise/config.toml`: the `github:HengYangDS/ethos` pin moves from `0.2.0-beta.18` to `0.2.0`.
- `.config/mise/mise.lock`: regenerated with native `mise lock`; the three platform checksums and asset
  URLs come from the `v0.2.0` release.
- On this host, the repository family's ETHOS runtime moves to the installed 0.2.0 (`2e61104bf81e7deb`); it is
  Git common-directory state, not part of the tree.
- `CHANGELOG.md` `[Unreleased]` names 0.2.0 as the pinned release.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change moves one pin and its lock; `.openspec.yaml` declares `skip_specs: true`.

## Impact

`.config/mise/config.toml`, `.config/mise/mise.lock`, `CHANGELOG.md`, and the Change documents. No product
code, gate, specification or declared command changes.
