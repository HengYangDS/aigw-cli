## Why

`.ethos/profile.toml` makes this repository ETHOS-governed, and its Git common-dir
already selects runtime `c9abff8d29927f71` (0.2.0-beta.14) through
`ethos/runtime/CURRENT`. `.config/mise/config.toml` declares no ETHOS tool, though,
so `mise exec -- ethos` fails: Mise reports that ETHOS is installed but not activated
because no config file names it. CI jobs and agents must spell the absolute
installation path instead, and a repository that declares every other tool by
version cannot say which ETHOS it runs.

## What Changes

- `.config/mise/config.toml` declares `[tools."http:ethos"]` at `0.2.0-beta.14`, with
  the three platform rows the release publishes in its `SHA256SUMS` and
  `bin_path = "ethos/bin"`, the shape the other governed repositories use.
- `.config/mise/mise.lock` gains that entry through native `mise lock http:ethos`.
  No other tool entry moves.
- `CHANGELOG.md` records the declaration under `[Unreleased]`.

Out of scope: the runtime selection in the Git common-dir, which already reads
0.2.0-beta.14; the product's behavior, its tests and its specifications; the release.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- `.config/mise/config.toml` and `.config/mise/mise.lock` gain one tool entry.
- `CHANGELOG.md` gains one Unreleased line.
- No product code, test or specification changes; no dependency resolves
  differently, because the runtime this declaration names is the one the repository
  already selects.
