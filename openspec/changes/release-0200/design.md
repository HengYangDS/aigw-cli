## Context

The Changes archived on `dev` after `v0.19.0` (`7568efebe`, tagged 2026-12-20) left their
user-relevant entries under Unreleased: the ETHOS 0.2.0 pin and the shipped team file's 2026-12-22,
2026-12-23 and 2026-12-24 catalog readings. No product behavior changed after 0.19.0.

## Goals / Non-Goals

**Goals:**

- `VERSION` and the changelog name 0.20.0 for the UTC day of the preparation.
- The entries under Unreleased move into that section unchanged in meaning.

**Non-Goals:**

- Any product, test or specification change.
- Rewriting an Unreleased entry's meaning; only its heading moves.

## Decisions

1. **The release Change only bumps `VERSION` and moves the Unreleased entries.** Each entry already
   states what its archived Change did; no entry needs a new sentence.
2. **The date is the UTC day of the preparation**, which the release tooling requires and refuses if
   it lies after the current UTC day.

## Risks / Trade-offs

- Release mechanics the tooling gates: the first published heading must equal `VERSION`, versions run
  in strict descending order, and the tag must name this Change's archive commit.

## Migration Plan

1. Land this Change on `dev`.
2. The release step publishes `main`, signs `v0.20.0` and builds the bundle; the release chain
   notarizes, publishes the GitHub Release, moves the tap and cuts over.
3. Re-apply the shipped team file to the owner's configuration from `v0.20.0`; the owner's local
   choices stay as they are.

## Open Questions

None.

## Verification

- `mise run check` on the lane head, under one host ticket; the changelog and VERSION gates read both
  files.
- `ethos land --release` refuses a heading whose version or date disagrees with `VERSION` and the UTC
  day.
