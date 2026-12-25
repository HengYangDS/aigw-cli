# Team Refresh, 2026-12-25

## Why

The catalog observation record is from 2026-12-24T06:43:45Z. The four declared providers' catalogs
change daily, and the curated model list and its dated evidence need the December 25 refresh. The
owner asked for it on 2026-12-25 at 16:40: 「模型列表再根据最新情况，更新一下」.

## What Changes

- The catalog observation is refreshed with `go run ./tools/team observe`, every curated line is
  judged against the observation and the vendors' release notes, and `manifests/team.toml` is
  checked against the projection with `--strict`.
- The outcome is recorded in `docs/research/provider-model-qualification.md` and `CHANGELOG.md`
  under `[Unreleased]`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes the shipped team data and its evidence, and changes no product behavior;
`.openspec.yaml` declares `skip_specs: true`.

## Impact

`manifests/team-observation.toml`, `manifests/curation.toml` when a curated line moves,
`manifests/team.toml`, `docs/research/provider-model-qualification.md` and `CHANGELOG.md`.
