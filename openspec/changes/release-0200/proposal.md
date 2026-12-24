## Why

`dev` holds the Changes archived since 0.19.0 (`v0.19.0`, `7568efebe`): the ETHOS 0.2.0 pin and the
shipped team file's 2026-12-22, 2026-12-23 and 2026-12-24 catalog readings. Their user-relevant
entries sit under Unreleased. `VERSION` still names 0.19.0.

## What Changes

- `VERSION` names 0.20.0.
- `CHANGELOG.md` gains the heading `[0.20.0]` for the UTC day of the preparation, holding every entry
  under Unreleased unchanged in meaning.

Out of scope: any change of the product, its tests or its specifications; those are in the archived
Changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first published heading must equal
`VERSION`, and a date after the current UTC day is refused. The release publishes `main`, signs
`v0.20.0` and builds the bundle.
