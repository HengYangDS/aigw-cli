# Hold Claude 5.6 on UCloud: the Newest of Each Line

## Why

The owner's rule in [team-file.md](../../../../docs/reference/team-file.md) is that the shipped file holds
"the newest of each line" among identities that passed qualification. UCloud has listed
`claude-opus-5-6` and `claude-sonnet-5-6` since 2026-12-23, and both passed client-depth qualification
on Claude Code that day, yet the shipped file still holds Claude Opus 5.5 and Claude Sonnet 5.5 on
UCloud because the 5.6 routes lack `tool_search` evidence from a native Claude Desktop session. The
owner corrected this on 2026-12-25 at 21:28: 「opus-5-5 和 sonnet-5-5 不应该再存在啊！」 and at 21:29:
「每个产品线用最新的 generation，这个应该在规则里啊」.

## What Changes

- Hold `claude-opus-5-6` and `claude-sonnet-5-6` on UCloud on Anthropic Messages without declaring
  `tool_search`, retire the Claude Opus 5.5 and Claude Sonnet 5.5 families, and move the Claude and
  Claude Desktop UCloud alternative to `ucloud/claude-opus-5-6`.
- Qualify both UCloud routes at client depth on Claude Code in a temporary home that reads the
  installed Tokens, rebuild `manifests/team.toml` with `--strict`, and update the tests and fixtures
  that named the retired UCloud 5.5 routes.
- Record the decision and the pending Desktop tool-search evidence in
  `docs/research/provider-model-qualification.md` and `CHANGELOG.md` under `[Unreleased]`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes the shipped team data, its tests and its evidence; `.openspec.yaml` declares
`skip_specs: true`.

## Impact

`manifests/curation.toml`, `manifests/team.toml`, `docs/research/provider-model-qualification.md`,
`CHANGELOG.md`, and tests that read the shipped team file. Explicit client selections stay.
