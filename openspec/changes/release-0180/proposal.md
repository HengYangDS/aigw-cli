## Why

`dev` holds two Changes archived since 0.17.0. `team-file-generation` changes what users receive: `manifests/team.toml`
becomes a generated file, derived byte for byte by `tools/team` from `manifests/curation.toml` and
`manifests/team-observation.toml`, and an entry is emitted only with a current, passing client-turn qualification; the
shipped file's model set changes accordingly (three aihubmix families and two UCloud Gemini holds without one are gone).
`changelog-preamble` states this file's own preamble in the sentence ETHOS declares and reaches no user.

## What Changes

- `VERSION` names 0.18.0.
- `CHANGELOG.md` gains the heading `[0.18.0]` with the UTC day of the preparation and the entry of
  `team-file-generation`.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Changes named
above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first versioned changelog heading must equal
`VERSION`, and the bundle, the tag and the cask take their version from it.
