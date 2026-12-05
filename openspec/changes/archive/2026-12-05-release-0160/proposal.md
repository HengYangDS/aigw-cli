## Why

`dev` holds three Changes archived since 0.15.1 that reach users: `check-client-report`, with which
`aigw check <client> --depth client --verbose` shows the client's own lines on every answer it refuses;
`aihubmix-balance-probe`, which adds AIHubMix's account balance and needs a balance credential's user ID only where the
provider's probe reads one; and `supply-refresh-dec05`, which brings every declared input to the latest stable release
that the release age admits (Claude Code 2.1.336, Codex 0.173.0, Hermes v0.23.6, Mise 2026.12.2 and the rest).

## What Changes

- `VERSION` names 0.16.0.
- `CHANGELOG.md` moves the pending entries under the heading `[0.16.0]` with the UTC day of the preparation.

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
