## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Changes on `dev` were archived in their own lanes, so
the preparation needs a Change of its own to be written under.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.13.1 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entry under the new heading was written by the Change that made it.

## Decisions

### The release is 0.13.1

- **Rests on:** the one pending entry is a change of how macOS flushes replaced files, not marked breaking; no
  configuration file changes version, so installing needs no edit of `aigw.toml`. 0.5.0 to 0.13.0 took the minor number
  for a breaking change; 0.8.1 to 0.8.3 took the patch number for releases without one.
- **Considered:** 0.13.1; 0.14.0.
- **Chosen because:** nothing a user sees or declares changes on upgrade, and the patch number says so. The owner named
  no number for this release; the acceptance owner of the repository chose it on 2026-11-30 and tells the owner.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.13.1`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The journeys that cross from the published 0.13.0 to this release run first in the candidate's acceptance against
  `v0.13.0`. A failure there needs a fix Change before the tag.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
