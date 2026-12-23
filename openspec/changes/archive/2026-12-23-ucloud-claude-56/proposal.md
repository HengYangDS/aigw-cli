# Refresh the Shipped Team File from the December 23 Catalog Reading

## Why

The owner asked on 2026-12-23 to update the model list from the latest provider catalogs. A read-only
`aigw model search` on that day shows UCloud newly listing `claude-opus-5-6` and `claude-sonnet-5-6`,
and AIHubMix no longer listing the free Nemotron 3 Ultra.

## What Changes

- Refresh `manifests/team-observation.toml` with `tools/team observe`.
- Drop the NVIDIA Nemotron 3 Ultra family, whose sole AIHubMix listing left the catalog.
- Keep the UCloud Claude Opus 5.5 and Claude Sonnet 5.5 families and the `ucloud/claude-opus-5-5`
  alternative. UCloud's new 5.6 routes passed client-depth qualification on Claude Code, but declaring
  `tool_search` needs a native Claude Desktop session on them, and holding them without it would turn
  Desktop host tool search off for UCloud's other Claude models.
- Rebuild `manifests/team.toml` with `--strict`, update the shipped-team tests, and record the dated
  evidence in `docs/research/provider-model-qualification.md` and `CHANGELOG.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes the shipped team data, its tests and its evidence; `.openspec.yaml` declares
`skip_specs: true`.

## Impact

`manifests/curation.toml`, `manifests/team-observation.toml`, `manifests/team.toml`,
`docs/research/provider-model-qualification.md`, `CHANGELOG.md`, and the shipped-team tests.
Explicit client selections stay.
