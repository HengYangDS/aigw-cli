# Repository Tool Follow-Ups and Team Refresh, 2026-12-22

## Why

Four follow-ups remained after the December 21 Changes and the December 22 planning:

- The archived `screen-surface-tools` Change routed `tools/ci` and `tools/team` diagnostics through
  `terminal.Logger` and left their refusal frames as a non-goal. The Screen Surface contract defines a
  refusal as a result: one problem framed on standard output (title, problem, impact and fix), never a
  diagnostic logged to standard error.
- Two rules were enforced only in CI. On 2026-12-18 the shared commit-subject grammar refused a
  `style(projection)` subject in CI provenance after the local lane commit had passed, and a Linux
  coverage aggregate of 94.91% failed CI after the local macOS check had passed at 95.02%. On 2026-12-21
  the two native jobs measured 95.13% on macOS and 95.02% on Linux, the same 0.11 pp gap.
- On 2026-12-20 the shipped team file added Gemini Helium on DMXAPI and AIHubMix with the `responses`
  protocol alone, and only Codex was qualified on the three routes. The providers' catalogs also list
  the Helium routes on the `anthropic` protocol, which Claude Code speaks, and Hermes was not run.
- The catalog observation record is from 2026-12-20T01:18:21Z. The curated model list and its evidence
  need the December 22 refresh.

## What Changes

- `tools/ci` and `tools/team` render a refusal as a human frame on standard output through
  `internal/terminal.Renderer` with the product label, the `failed` title and a `Problem` section, and
  exit 1 without logging the refusal to standard error.
- `tools/forge subjects` checks commit subjects in an integration range against the shared grammar and
  any repository-declared scope restriction, and a `commit-subjects` fast gate runs it in the quality
  graph. The base is `--base`, else `AIGW_COMMIT_BASE`, else the merge base with `dev`.
- The coverage policy gains `platform_minimum_statement_percent`; the darwin floor is 95.12% (the
  95.00% floor plus the 0.11 pp gap rounded up), so a local macOS pass clears the Linux floor while the
  observed gap holds.
- The curation adds the `anthropic` protocol to the Gemini Helium holds on DMXAPI and AIHubMix; the
  team file is rebuilt, and the three routes (DMXAPI `gemini-helium` and `gemini-helium-ant`, AIHubMix
  `gemini-helium`) are qualified on Claude Code and Hermes.
- The catalog observation is refreshed, every curated line is judged, the team file is rebuilt with
  `--strict` and verified, and the qualification evidence is recorded in
  `docs/research/provider-model-qualification.md` and `CHANGELOG.md` under `[Unreleased]`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes repository tools, their tests, the coverage policy and the shipped team data,
and changes no product behavior; `.openspec.yaml` declares `skip_specs: true`.

## Impact

`tools/ci`, `tools/team`, `tools/forge`, `tools/coverage`, `.config/checks/coverage/policy.toml`,
`.config/checks/`-derived quality gates, `manifests/curation.toml`, `manifests/team-observation.toml`,
`manifests/team.toml`, `docs/research/provider-model-qualification.md` and `CHANGELOG.md`. The shipped
team file's content changes for anyone who applies it; explicit client selections stay.
