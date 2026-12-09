## Why

`dev` holds two Changes archived since 0.18.1: `mise-2026-12-5` runs Mise 2026.12.5 in every CI job on both
Forges, and `go-1-27-5` moves the toolchain to Go 1.27.5 for the security fixes its release note names. Neither
changes the released program's behavior, but the standard library the released program embeds is rebuilt from the
new release, and the repository's release history should record both. `VERSION` still names 0.18.1.

## What Changes

- `VERSION` names 0.18.2.
- `CHANGELOG.md` gains the heading `[0.18.2]` for the UTC day of the preparation, holding the two entries that sit
  under Unreleased: the CI toolchain (Mise 2026.12.5, mise-action 5.6.0, GitLab's macOS jobs on the host's Homebrew
  Mise) and Go 1.27.5 with the packages it fixes.

Out of scope: any change of the product, its tests or its specifications; those are in the two archived Changes
named above, and the npm lock refresh `lock-refresh-dec09` changed no user-visible behavior, so it enters no
release note.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`.

## Impact

`VERSION` and `CHANGELOG.md`. The release tooling reads both: the first published heading must equal `VERSION`, and
a date after the current UTC day is refused.
