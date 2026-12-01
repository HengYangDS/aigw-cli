## Why

`dev` holds one Change archived since 0.14.0 that reaches users: `hermes-verification-isolation`. Hermes
verification no longer links the operator's dependency state into its home, which on 2026-12-01 let a home built the
same way delete the operator's selected environment. `dev` also carries three Changes that record no changelog entry:
`cross-spawn-override` and `cross-spawn-highest-fixed`, which move only development tooling, and
`auxiliary-rollback-owning-predecessor`, which makes the release acceptance expect what 0.14.0 does after a rollback.

## What Changes

- `VERSION` names 0.14.1.
- `CHANGELOG.md` moves the pending entries under the heading `[0.14.1]` with the UTC day of the preparation.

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
