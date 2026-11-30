## Why

`dev` holds one Change archived since 0.13.1 that reaches users: `auxiliary-model-slots`. Clients now run their
background work on the auxiliary model that the selected family names. Claude Code gets
`env.ANTHROPIC_DEFAULT_HAIKU_MODEL`; Hermes gets its approval, title-generation and compression slots. The owner
accepted this plan on 2026-11-30. The previous release refuses a configuration that declares `auxiliary`.

## What Changes

- `VERSION` names 0.14.0.
- `CHANGELOG.md` moves the pending entries under the heading `[0.14.0]` with the UTC day of the preparation.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Change named above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first changelog heading must equal `VERSION`, and
the bundle, the tag and the cask take their version from it.
