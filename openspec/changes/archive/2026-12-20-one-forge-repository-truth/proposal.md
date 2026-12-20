# One Forge Repository Truth

## Why

DR-0014 retired the GitLab peer and `retire-gitlab-peer` landed on 2026-12-16, but the active
`history-rebuild` Change still describes two peers and pins an older ETHOS, one quality gate runs
an environment-only check that is always green in CI, a workflow check leaves its scratch folder
under `build/verification/workflows/`, and the pipeline declares an unused `commands.source` and
comments that describe two Forges. The repository's documents and gates should describe the
one forge that exists.

## What Changes

- Rewrite `openspec/changes/history-rebuild` for the GitHub peer alone and the pinned ETHOS
  release: remove the GitLab peer, the eleven `v0.1.0-rc.*` tag reconciliation and the
  `0.2.0-beta.14` pin.
- Remove the `release-sources` gate from the quality graph. It checks only environment variables
  that CI never sets, so it is always green; the release source refusal stays covered by the
  program and release tests.
- Remove the unused `commands.source` entry from `.config/ci/pipeline.cue`.
- Make `checkWorkflows` remove its scratch directory when every workflow passes; a failure keeps
  it as evidence.
- Rewrite the two-Forge comments in `.config/ci/pipeline.cue` for the declared peer.
- Build the `ci` usage line from one command list and test that it names every command; the
  hand-written line omitted `check-workflows`.
- Keep the two `check-spelling` `typos` passes: they cover different file sets and
  configurations, so one merged pass would weaken one; the design records the rejection.

No product behavior changes. This is tooling and Change-record truth only.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None. The release source refusal requirement in `program-lifecycle` already states the accepted
  behavior; this Change changes no requirement or scenario.

## Impact

`tools/ci` (quality graph, workflow check, usage line), `.config/ci/pipeline.cue`, and the active
`history-rebuild` Change documents. No shipped binary changes.
