## Why

ETHOS 0.2.0-beta.18 was published on 2026-12-22T13:51:32Z. This repository pins
`github:HengYangDS/ethos` at 0.2.0-beta.15 in `.config/mise/config.toml`, and its Git
common-dir reports the beta.15 runtime (`fda39382…`). The peer session ETHOS 仓库纳管
relayed the owner's directive of 2026-12-23 01:37 CST: every ETHOS-governed repository
moves to the newest release, declares `[screen]` modules where the paradigm scan reports
screen output, and moves its state store to the beta.18 schema.

beta.18 adds two reporting obligations (`screen-output` and `structured-logging`), accepts
an optional `[screen]` section in `.ethos/profile.toml`, and requires the `screen-surface`
anchor in a governed repository's design owner document.

## What Changes

- `.config/mise/config.toml` pins `github:HengYangDS/ethos` at `0.2.0-beta.18`, and
  `mise.lock` is regenerated for linux-arm64, linux-x64 and macos-arm64.
- The beta.18 paradigm scan reports no `screen-output` or `structured-logging` gap in this
  repository, so `.ethos/profile.toml` declares no `[screen]` modules and gains no section;
  no design owner document is added.
- The 38 planned document front-matter repairs (34 relation and 4 research state departures)
  are applied with `ethos lane repair-paradigm --apply`.
- The repository's selected runtime moves to beta.18 and the state store gains the
  beta.18 schema.
- `CHANGELOG.md` records the pin under `[Unreleased]`.

Out of scope: product code, command output and the release.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: the toolchain declaration names the tool and the way its version is declared, not
the release.

## Impact

- `.config/mise/config.toml`, `.config/mise/mise.lock`, `CHANGELOG.md`.
- 38 `docs/` files whose front matter loses a departed relation or research state.
- The Git common-dir runtime selection and state store, outside the tracked tree.
