## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Changes `codex-check-approval-policy` and
`team-refresh-1204` are archived in the same lane just before this one, so the preparation is written under a Change
of its own and archived last, the Change that the release steps bind to.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.15.1 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entries under the new heading were written by the Changes that made them.

## Decisions

### The release is 0.15.1

- **Rests on:** the pending entries are a fix and a change of the shipped team file. The fix makes a check pass that
  failed only because of a Codex warning; it changes no command, flag, file format or exit code. The team file is data
  that `aigw setup --from` applies, and applying it keeps explicit client selections of a model that leaves. 0.15.0
  reads every file that this release writes.
- **Considered:** 0.15.1; 0.16.0.
- **Chosen because:** the owner chose 0.15.1 for the Codex fix on 2026-12-04 and asked for the team file to ship in
  the same release; nothing in either entry makes a configuration that 0.15.0 accepts fail.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.15.1`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The candidate is accepted before the tag this time (`candidate-with-supply`), unlike 0.15.0, whose acceptance ran
  after its tag.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
- After the cask upgrade, the team file is applied again and `aigw check --depth client` runs through the installed
  release. That run is the full check of the operator's Codex 0.174.0 that the lane build could not make, and it
  spends the check's usual requests on each client.
