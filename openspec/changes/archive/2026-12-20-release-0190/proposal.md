## Why

`dev` holds the Changes archived since 0.18.3 (`v0.18.3`, `1fa1477fa`). Their user-relevant entries sit under
Unreleased: two Breaking changes (the GitLab release peer is retired and `aigw credential` refuses an interactive
terminal), the shipped team file's 2026-12-17 and 2026-12-20 moves, and the fixes to setup, `aigw check`, config
rollback, withdrawal and `aigw self uninstall` recorded by the archived Changes. `VERSION` still names 0.18.3.

## What Changes

- `VERSION` names 0.19.0.
- `CHANGELOG.md` gains the heading `[0.19.0]` for the UTC day of the preparation, holding every entry under
  Unreleased unchanged in meaning.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first published heading must equal `VERSION`, and
a date after the current UTC day is refused. The release publishes `main`, signs `v0.19.0` and builds the bundle.
