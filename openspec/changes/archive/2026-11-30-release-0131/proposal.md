## Why

`dev` holds seven Changes archived since 0.13.0. One reaches users: `config-write-barrier-sync`, which on macOS flushes
each file AIGW replaces with a write barrier and keeps the full flush for Token files. The owner chose on 2026-11-29
that it ships with the next release. The others are supply refreshes (2026-11-29 and 2026-11-30) and changes of the
checks and pipelines (`checks-exact-inputs`, `resource-cases-overlap`, `matrix-test-gate`, `matrix-own-job`).

## What Changes

- `VERSION` names 0.13.1.
- `CHANGELOG.md` moves the pending entry under the heading `[0.13.1]` with the UTC day of the preparation.

Out of scope: any change of the product, its tests or its specifications; those are the archived Changes named above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first changelog heading must equal `VERSION`, and
the bundle, the tag and the cask take their version from it.
