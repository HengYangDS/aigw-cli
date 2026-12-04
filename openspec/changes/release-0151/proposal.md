## Why

`dev` holds two Changes archived since 0.15.0 that reach users: `codex-check-approval-policy`, with which
`aigw check codex --depth client` passes on a configuration whose approval policy asks a person, and
`team-refresh-1204`, which brings the shipped team file to the providers' lines and vendors of 2026-12-04.

## What Changes

- `VERSION` names 0.15.1.
- `CHANGELOG.md` moves the pending entry under the heading `[0.15.1]` with the UTC day of the preparation.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Changes named
above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first changelog heading must equal `VERSION`, and
the bundle, the tag and the cask take their version from it.
