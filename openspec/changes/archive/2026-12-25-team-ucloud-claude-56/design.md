# Design: Hold Claude 5.6 on UCloud

## Context

The 2026-12-25 observation (`manifests/team-observation.toml`, read at 2026-12-25T09:19:26Z) lists
`claude-opus-5-6`, `claude-opus-5-5`, `claude-sonnet-5-6` and `claude-sonnet-5-5` on UCloud, as the
2026-12-23 reading first did. Commit `b9875987a` withheld the 5.6 routes because declaring
`tool_search` needs a native Claude Desktop session, so `manifests/curation.toml` kept the UCloud
holds on Claude Opus 5.5 and Claude Sonnet 5.5 and the Claude recommendations kept
`ucloud/claude-opus-5-5` as the UCloud alternative. `docs/reference/team-file.md` says the file holds
"the newest of each line" among identities that passed qualification. Both 5.6 routes passed
`tools/team qualify --client claude` at client depth on Anthropic Messages on 2026-12-23
(05:50:29Z and 05:50:42Z); only the `tool_search` capability lacks Desktop evidence.

## Goals / Non-Goals

**Goals:** the shipped file holds the newest UCloud Claude line (5.6 Opus and Sonnet), the retired 5.5
families leave it, and the UCloud recommendation alternative names `ucloud/claude-opus-5-6`.

**Non-Goals:** declaring `tool_search` on UCloud 5.6 before a native Claude Desktop session runs;
changing any other family or provider; changing the released program.

## Decisions

1. **The newest of each line goes in; 5.5 leaves.** UCloud's holds move to `claude-opus-5-6` and
   `claude-sonnet-5-6` on Anthropic Messages without a capability, as AIHubMix's 5.6 holds already are.
   Claude Opus 5.5 and Claude Sonnet 5.5, whose only holder was UCloud, leave the curation.
2. **`tool_search` is a capability, not an admission condition.** The route is held and qualified; the
   capability stays undeclared until a native Claude Desktop Code session on it completes the
   host-shape evidence, per `docs/governance/adapter-admission.md`.
3. **The trade-off is recorded.** Claude Desktop enables its profile-wide host tool search only when
   every exposed model declares `tool_search`; until the Desktop session runs, UCloud's Claude routes
   do not enable it. Fable 5.2 and Haiku 5.5 on UCloud keep their own declared capability but lose the
   profile setting with the rest.
4. **The UCloud recommendation alternative moves to 5.6.** Claude and Claude Desktop keep
   `dmxapi/claude-opus-5-6` as primary; the UCloud alternative becomes `ucloud/claude-opus-5-6`.
5. **Qualification uses a temporary home.** The installed AIGW reads the Keychain Tokens and applies
   the rebuilt team file in a temporary home that links `Library/Keychains`; `tools/team qualify
--client claude` then probes both routes at client depth.
6. **Tests follow the retired models.** Shipped-team tests, the desktop tool-search test (which asserts
   the UCloud 5.6 routes do not declare `tool_search`) and acceptance fixtures that selected the
   retired UCloud 5.5 routes move to the 5.6 routes.

## Risks / Trade-offs

- Until a native Claude Desktop session qualifies the UCloud 5.6 routes, Desktop's host tool search is
  off for the UCloud profile; the alternative, keeping 5.5, breaks the newest-of-line rule.
- Removing the 5.5 families removes those routes from the shipped file; explicit local selections stay.
- Qualification proves the two UCloud routes on Claude Code at client depth only.

## Migration Plan

None: the team file is derived from the two committed inputs, and `aigw setup --from` applies it.

## Open Questions

None yet.

## Verification

`go run ./tools/team build --strict --check`, `go run ./tools/team qualify --client claude` for both
UCloud routes in a temporary home, `go run ./tools/team verify`, the affected package tests, and
`mise run check` on the lane head under one host ticket.
