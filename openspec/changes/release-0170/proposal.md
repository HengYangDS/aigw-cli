## Why

`dev` holds two Changes archived since 0.16.0 that reach users: `client-warning-ownership`, with which
`aigw check <client> --depth client` fails only on a diagnostic that names configuration AIGW writes and reports every
other one as a notice, its JSON document moving to `schema_version` 8; and `provider-balance-example`, whose help
example names the two providers the shipped team file gives a balance probe.

## What Changes

- `VERSION` names 0.17.0.
- `CHANGELOG.md` gains the heading `[0.17.0]` with the UTC day of the preparation and the entries of both Changes.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Changes named
above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first versioned changelog heading must equal
`VERSION`, and the bundle, the tag and the cask take their version from it. The check document's `schema_version`
moves 7 to 8 in the released code, so the section is a minor release, as 0.12.0 was for its schema 9.
