# Team File Refresh, 2026-12-20

## Why

`manifests/team-observation.toml` records each provider's authenticated catalog at 2026-12-17T07:03:56Z, and
`manifests/team.toml` was built from it on 2026-12-17. The owner asks that the model list and team configuration be
evaluated and updated from current conditions and best practice. The requirement "The shipped team file keeps one
general family per other vendor" asks each curated line to hold its newest generally available model that qualifies
on that provider.

## What Changes

- Re-observe the four declared providers' authenticated catalogs with `tools/team observe`, replacing
  `manifests/team-observation.toml`'s record and its `observed` time.
- Judge every curated line against the vendor's own release notes: a line moves only where the vendor states a newer
  model is generally available, and only on providers whose catalog lists it.
- Move `manifests/curation.toml`'s declared families where that judgement moves a line, then derive
  `manifests/team.toml` with `tools/team build`.
- Record the outcome in `CHANGELOG.md` under `[Unreleased]`, naming what moved and what stayed with its reason.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted requirement "The shipped team file keeps one general family per other vendor"
and its scenarios "A vendor's more capable general model becomes available", "A newer model is not generally
available or not qualified" and "A provider lists a newer model later than another", and changes none of them, so
this Change declares `skip_specs: true`.

## Impact

The shipped team file's content changes for anyone who applies it. The released program's behavior does not change:
`manifests/team.toml` is data the product reads, not code it executes. Providers without a stored Token cannot be
observed; that provider's record stays as it was, and the design says so.

- **Authority boundary:** each provider's catalog is read by the installed `aigw` release through its own stored
  Token; the curation declaration stays the reviewed human judgement, and `tools/team build` derives the shipped
  file from it and the observation record alone.
- **Non-goals:** any change to the curation format, the observation tool, the qualification rules or the
  recommendations' client set.
