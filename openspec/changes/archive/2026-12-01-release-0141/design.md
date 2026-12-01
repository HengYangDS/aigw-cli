## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Changes on `dev` were archived in their own lanes, so
the preparation needs a Change of its own to be written under.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.14.1 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entry under the new heading was written by the Change that made it.

## Decisions

### The release is 0.14.1

- **Rests on:** the pending entry is a fix; no configuration that 0.14.0 accepts is refused, and 0.14.0 reads every
  file that this release writes. Its new refusal concerns the installed Hermes, not AIGW's configuration.
- **Considered:** 0.14.1; 0.15.0.
- **Chosen because:** a rollback to 0.14.0 needs no change of configuration, and the patch number says so. The owner
  named no number for this release; the acceptance owner of the repository chose it on 2026-12-01 (CST) and tells
  the owner.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.14.1`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The journeys that cross from the published 0.14.0 to this release run first in the candidate's acceptance against
  `v0.14.0`. A failure there needs a fix Change before the tag.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
- After the cask upgrade, the team file is applied again, and `aigw check --depth client` runs Hermes through the
  installed release.
