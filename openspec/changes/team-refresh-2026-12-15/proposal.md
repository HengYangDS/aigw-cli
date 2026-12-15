# Team File Refresh, 2026-12-15

## Why

`manifests/team-observation.toml` records each provider's authenticated
catalogue at 2026-12-07T05:04:03Z, and `manifests/team.toml` was built from
it on 2026-12-08. Eight days later the shipped file's lines rest on a
catalogue nobody has re-read, and the requirement "The shipped team file keeps
one general family per other vendor" asks each curated line to hold its newest
generally available model that qualifies on that provider. The owner asked on
2026-12-15 whether the list needs updating and chose to have it re-measured
today.

## What Changes

- Re-observe the four declared providers' authenticated catalogues with
  `tools/team observe`, replacing `manifests/team-observation.toml`'s record
  and its `observed` time.
- Judge every curated line against the vendor's own release notes: a line
  moves only where the vendor states a newer model is generally available, and
  only on providers whose catalogue lists it.
- Move `manifests/curation.toml`'s declared families where that judgement
  moves a line, then derive `manifests/team.toml` with `tools/team build`.
- Record the outcome in `CHANGELOG.md` under `[Unreleased]`, naming what moved
  and what stayed with its reason.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None, unless the observation shows that the accepted requirement above is not
met by the current curation; then the delta names the scenario it restores.
This Change expects to restore nothing.

## Impact

The shipped team file's content changes for anyone who applies it. The
released program's behavior does not change: `manifests/team.toml` is data the
product reads, not code it executes. Providers without a stored Token cannot
be observed; that provider's record stays as it was, and the design says so.
