# Design: One Forge Repository Truth

## Context

`retire-gitlab-peer` (archived 2026-12-16) removed the GitLab release peer. The 2026-12-17 review
plan's item T8 listed the leftovers; this Change checks each against current code and lands only
the gaps that still exist.

### Survey

`tool-survey "one forge repository truth: release declaration gate, workflow check scratch
directory, single spelling pass"` ran on 2026-12-20 in this lane; it found no installed Skill, CLI
or library that owns this repository's quality gates or Change records. Every edit lands at an
existing owner.

## Goals / Non-Goals

**Goals:**

- The active `history-rebuild` Change describes the one GitHub peer and the pinned ETHOS release.
- Every quality gate in the graph catches a real change; no always-green gate remains.
- A passing workflow check leaves no scratch directory.

**Non-Goals:**

- Changing any shipped product behavior or requirement.
- Adding a parser for `.ethos/release.toml`.

## Verified gaps

| Item                                               | Current evidence                                                                                                                                                                           | Disposition                                                                                                                                                                                                                                                                                                                       |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `history-rebuild` names GitLab and `0.2.0-beta.14` | `rg -i 'gitlab\|beta\.14' openspec/changes/history-rebuild`                                                                                                                                | Rewrite for the GitHub peer and the pinned ETHOS release                                                                                                                                                                                                                                                                          |
| `release-sources` gate                             | `tools/ci/quality.go:99` runs `validate-release-sources`, which calls `construction.ValidateSources()`; it reads only `AIGW_GITHUB_RELEASE_*` environment variables, which CI leaves unset | Remove the gate; keep the tested refusal behavior                                                                                                                                                                                                                                                                                 |
| `commands.source`                                  | `.config/ci/pipeline.cue` declares `commands.source`; no `commands.source` reference exists in the file or `tools/ci`                                                                      | Delete the entry                                                                                                                                                                                                                                                                                                                  |
| `checkWorkflows` leaves a directory                | `tools/ci/checks.go:304` creates `build/verification/workflows/check-*` and never removes it                                                                                               | Remove it and the empty parent when the check passes; keep both on failure as evidence                                                                                                                                                                                                                                            |
| `check-spelling` runs `typos` twice                | `checkSpelling` runs `typos` with the policy over all current files, then `checkRejectedSynonyms` runs `typos` again over `synonymFiles` with a generated configuration                    | **Not changed**: the two passes cover different file sets (the second skips active Change records, rewritten specifications and archived Changes) and use different configurations; one merged pass would drop base spelling coverage on the excluded files or apply synonym rules to history. Recorded as a considered rejection |
| `ci` usage line                                    | `tools/ci/main.go:36` omits `check-workflows`                                                                                                                                              | Build the line from one command list and test that it names every command                                                                                                                                                                                                                                                         |
| `pipeline.cue` comments describe two Forges        | `.config/ci/pipeline.cue:167` says each Forge projects the matrix and `:170` says both Forges run quality                                                                                  | Rewrite both comments for the declared single peer                                                                                                                                                                                                                                                                                |

## Decisions

### Remove the gate instead of teaching it the release declaration

- **Rests on:** `.ethos/release.toml` is owned by ETHOS (the installed product reads it for
  publication), and the repository has no parser for it. Adding one would be a second authority
  over the same declaration.
- **Chosen because:** the plan allows removing an always-green gate; the environment-variable
  refusal it exercised is already unit-tested where the product resolves a release source.

### Keep the two spelling passes

The 2026-12-17 plan proposed one `typos` run. Reading `checkSpelling`, `synonymFiles` and the spelling
policy on 2026-12-20 showed the passes differ: the first reads every current authored file with the
committed policy; the second skips active Change records, rewritten main specifications and archived
Changes, and adds the glossary's rejected synonyms. A single merged run would either spell-check the
excluded records with synonym rules or stop spelling-checking them with the base policy. The
invocations stay two.

## Risks / Trade-offs

- Removing `release-sources` from `release-policy` and `repository-metadata` carrier gates leaves
  both carriers without it; the quality graph validation refuses a carrier whose required gate is
  unknown, and the graph tests name the gates by list.
- `history-rebuild` has no implementation yet; rewriting it changes only recorded intent. Its
  2026-12-19 review found the installed ETHOS `0.2.0-beta.15` has no `history-rebuild-map`
  command, so the next review is 2027-01-02.

## Migration Plan

None; the Change is in the repository tools and records.

## Open Questions

None.
