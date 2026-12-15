# Supply Refresh, 2026-12-15

## Why

The owner asked on 2026-12-15 to take today's releases that reach the declared
release age. Two of the four rows held by `supply-2026-12-14` are on the
repository's normal supply path and reach the age today: `glab` 1.139.0 at
03:02:15Z and `prettier` 3.10.3 at 03:00:08Z. Each is the newest stable release
of its source, and `glab`'s publisher record and npm's own time are the
authority for when it may move.

Two further rows stay off this Change, each for a reason the repository's
dependency policy already states. `jdx/mise-action` v5.6.1 is a GitHub Action
and the Mise image 2026.12.8 is an image; `docs/governance/dependency-maintenance.md`
puts toolchains, Actions, images, pre-1.0 and major versions on deliberate
admission. The image also reaches its age only at 11:51:57Z. Both are named in
the design with their times and belong to a deliberate-admission lane.

## What Changes

- `glab` 1.138.0 to 1.139.0 in `.config/mise/config.toml`, relocked with
  `mise lock`.
- `prettier` 3.10.2 to 3.10.3 in `package.json` and `package-lock.json`.
- Record the move in `CHANGELOG.md` under `[Unreleased]`.

No user-facing behavior change is intended. No Go module moves: the previous
Change took every Go candidate that had passed the age, and the newest
remaining ones are inside it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change sets `skip_specs`: the accepted requirement "Latest stable
repository-owned supply chain" and its scenario "A declared stable dependency
advances" already state the behavior, and this Change moves declared versions
under it.

## Impact

Local development and both peers resolve the moved versions from the same
declarations. `glab` is a repository tool the lane driver uses; `prettier` is
the Markdown formatter that the same fix and check commands run. The released
program's behavior is unchanged.
