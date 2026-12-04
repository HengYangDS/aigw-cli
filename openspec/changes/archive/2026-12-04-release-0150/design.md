## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Change `hermes-aux-verification` was archived in the
same lane just before this one, so the preparation is written under a Change of its own and proved with it.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.15.0 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entry under the new heading was written by the Change that made it.

## Decisions

### The release is 0.15.0

- **Rests on:** the pending entry is a change of behavior, not a fix: `aigw check hermes --depth client` now makes
  one more request per auxiliary slot that AIGW wrote, and it fails where 0.14.1 passed when Hermes serves such a slot
  on another route, falls back, or does not answer. No configuration that 0.14.1 accepts is refused, and 0.14.1 reads
  every file that this release writes, because the Change alters only what the check verifies.
- **Considered:** 0.14.2; 0.15.0.
- **Chosen because:** a check that can now fail, and that now spends more requests on every run, is a change the
  operator should see in the version; while the major number is 0, the minor number carries it. A rollback to 0.14.1
  needs no change of configuration. The repository's acceptance owner proposed 0.15.0 and the owner approved it on
  2026-12-04.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.15.0`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The journeys that cross from the published 0.14.1 to this release run first in the source journey against
  `v0.14.1`. A failure there needs a fix Change before the tag.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
- After the cask upgrade, the team file is applied again, and `aigw check --depth client` runs Hermes through the
  installed release; that run now also spends one short request on each auxiliary slot that AIGW wrote.
