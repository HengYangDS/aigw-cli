## Why

`dev` holds one Change archived since 0.14.1 that reaches users: `hermes-aux-verification`.
`aigw check hermes --depth client` now also proves each auxiliary slot that AIGW writes, through Hermes's own
auxiliary client, and fails when Hermes serves a slot on another route or not at all. `dev` also carries two Changes
that record no changelog entry: `tar-override`, which moves only development tooling, and
`changelog-unversioned-conventions`, which names the changelog conventions without a version and changes only the
release gate that reads the changelog.

## What Changes

- `VERSION` names 0.15.0.
- `CHANGELOG.md` moves the pending entry under the heading `[0.15.0]` with the UTC day of the preparation.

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
