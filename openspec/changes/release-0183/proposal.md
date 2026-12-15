## Why

`dev` holds the Changes archived since 0.18.2 (`v0.18.2`, `fc9b47092`). Their user-relevant entries sit under
Unreleased: the shipped team file's December moves (GPT-6.3 Astra, DeepSeek V4.1 Flash 1214), supply and CI tooling
moves, the ETHOS release the repository declares, and the documentation layout. One landed Change,
`derived-values-one-owner`, changed which model a client takes as its auxiliary model and recorded no changelog entry,
so the release notes would omit a change to the program. `VERSION` still names 0.18.2.

## What Changes

- `VERSION` names 0.18.3.
- `CHANGELOG.md` gains the heading `[0.18.3]` for the UTC day of the preparation, holding every entry under
  Unreleased unchanged in meaning.
- The same section gains one `Fixed` entry for `derived-values-one-owner`: of the auxiliary family's models on the
  provider and protocol, the one whose model ID equals its family ID is taken, otherwise the first in configuration
  order, so reordering models for reading no longer changes which model does a client's background work.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first published heading must equal `VERSION`, and
a date after the current UTC day is refused.
