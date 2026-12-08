## Why

`dev` holds one Change archived since 0.18.0: `supply-refresh-dec08` moves every declared input to the latest stable
release the repository's 24-hour release age admits. It changes no product behavior, but the repository's release
history should record it, and `VERSION` still names 0.18.0.

## What Changes

- `VERSION` names 0.18.1.
- `CHANGELOG.md` gains the heading `[0.18.1]` with the UTC day of the preparation, recording the supply refresh and
  the license expression the root package manifest now declares.

Out of scope: any change of the product, its tests or its specifications; those are in the archived Change named
above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first versioned changelog heading must equal
`VERSION`, and a date after the current UTC day is refused.
