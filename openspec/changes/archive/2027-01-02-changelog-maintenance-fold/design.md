## Context

After `history-rebuild` applied on the rebuilt history, `CHANGELOG.md` holds 57 version headings and 53 rebuilt
tags; the three headings `0.3.3`, `0.3.4` and `0.3.5` have no tag because ETHOS's rebuild readiness retired their
maintenance-release tags. The `release-distribution` requirement "Version and changelog identity are consistent"
and its gate `go run ./tools/release validate-changelog` refuse a historical released section without its tag, so
the full proof of the rebuilt head fails at `go-static-analysis`.

## Goals / Non-Goals

**Goals:**

- The CHANGELOG passes the release gate on the rebuilt history.
- None of the three retired maintenance releases' changes disappears.

**Non-Goals:**

- Rewording, deduplicating or reclassifying their items.
- Re-creating the retired tags or their GitHub Releases.

## Decisions

### Fold into 0.4.1 by category, newest section first

The CHANGELOG preamble states that local-only tags are not release history and their changes belong in the next
release. `0.4.1` (2026-10-14) is the next released version after `0.3.5` (2026-10-12); `0.4.0` has no section.
Following `changelog-rc-fold` (2026-11-13), append each retired section's items, newest section first, to the
`0.4.1` category of the same name after `0.4.1`'s own items. The section carries no note naming the retired
versions: ETHOS's changelog grammar refuses prose outside a category. Rejected: deleting the sections, which
loses the record of those changes; keeping the headings and re-creating the tags, which the rebuild retired and
would need their own release records.

## Risks / Trade-offs

- The `0.4.1` section grows by ten items; readers reach it by its heading.
- The retired releases' notes remain only on the archived old project.

## Migration Plan

Fold on the rebuilt history, run the release gate, land, and re-run the full proof of the accepted head.

## Open Questions

None.
