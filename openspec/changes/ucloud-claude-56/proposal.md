# Update the Shipped Team File from the December 23 Catalog Reading

## Why

The owner asked on 2026-12-23 to update the model list from the latest provider catalogs. A read-only
`aigw model search` on that day shows UCloud newly listing `claude-opus-5-6` and `claude-sonnet-5-6`,
the first time the provider offers the Claude 5.6 line. The shipped team file from December 22 still
holds Claude Opus 5.5 and Claude Sonnet 5.5 on UCloud, and its Claude and Claude Desktop recommendations
name `ucloud/claude-opus-5-5` as the UCloud alternative.

## What Changes

- Refresh `manifests/team-observation.toml` with `tools/team observe`.
- Hold `claude-opus-5-6` and `claude-sonnet-5-6` on UCloud on Anthropic Messages with `tool_search`,
  retire the Claude Opus 5.5 and Claude Sonnet 5.5 families (UCloud was their only holder), and move the
  Claude and Claude Desktop UCloud alternative to `ucloud/claude-opus-5-6`.
- Drop the NVIDIA Nemotron 3 Ultra family, whose sole AIHubMix listing left the catalog.
- Rebuild `manifests/team.toml` with `--strict`, qualify both new routes at client depth on Claude Code,
  update the shipped-team tests that named the retired models, and record the dated evidence in
  `docs/research/provider-model-qualification.md` and `CHANGELOG.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes the shipped team data, its tests and its evidence; `.openspec.yaml` declares
`skip_specs: true`.

## Impact

`manifests/curation.toml`, `manifests/team-observation.toml`, `manifests/team.toml`,
`docs/research/provider-model-qualification.md`, `CHANGELOG.md`, and tests that read the shipped team file.
Explicit client selections stay.
