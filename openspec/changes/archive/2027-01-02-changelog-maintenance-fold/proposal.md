## Why

The history rebuild (Change `history-rebuild`) retagged the 53 tags its record maps to rebuilt commits and
retired every other tag. `v0.3.3`, `v0.3.4` and `v0.3.5` were maintenance releases whose release records stand on
another release's base, so ETHOS's rebuild readiness (`rebuild_retag_maintenance`) retires them; after the rewrite
these three tags no longer exist. `CHANGELOG.md` still has their released sections, which
`go run ./tools/release validate-changelog` and the `go-static-analysis` proof gate refuse:
`CHANGELOG.md: release 0.3.5 has no Git tag`.

## What Changes

- Fold the `0.3.3`, `0.3.4` and `0.3.5` CHANGELOG sections into the `0.4.1` section by category, newest section
  first, after `0.4.1`'s own items: `Fixed` receives their nine fix items and `Added` receives the one `0.3.3`
  item. All ten items keep their text and order; the file loses the three headings.

**BREAKING**: none. No command, output or profile section changes.

Out of scope: rewording, deduplicating or reclassifying the items; re-creating the three retired tags; the GitHub
Releases of retired tags, which the owner decides.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: this Change changes no behavior of the product. The accepted
requirement `release-distribution` "Version and changelog identity are consistent" already states that every
closed released section carries its product tag.

## Impact

`CHANGELOG.md` only. The program and the released artifacts do not change.
