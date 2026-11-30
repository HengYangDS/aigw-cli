## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Change on `dev` was archived in its own lane, so the
preparation needs a Change of its own to be written under.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.14.0 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entries under the new heading were written by the Change that made them.

## Decisions

### The release is 0.14.0

- **Rests on:** the pending entry is marked breaking: a configuration that declares `auxiliary` is refused by the
  previous release, and the team file declares it. 0.5.0 to 0.13.0 took the minor number for a breaking change, and
  0.11.0 took it for `context_window`, the same kind of field.
- **Considered:** 0.13.2; 0.14.0.
- **Chosen because:** a rollback past this release needs a configuration without the field, and the minor number says
  so. The owner named no number for this release; the acceptance owner of the repository chose it on 2026-12-01 (CST)
  and tells the owner.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.14.0`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The journeys that cross from the published 0.13.1 to this release run first in the candidate's acceptance against
  `v0.13.1`. A failure there needs a fix Change before the tag.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
- After the cask upgrade, the team file is applied again so that the installed configuration names its auxiliary
  families.
