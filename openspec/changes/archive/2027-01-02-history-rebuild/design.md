# Design

## Context

See proposal.md — Why for the identity that remains in history and the owner's
decisions of 2026-11-05, 2026-11-10 and 2026-11-14.

The constraints that shape the approach:

- GitHub is the only declared peer (DR-0014; `.ethos/release.toml` names GitHub
  alone). History objects live in one place, so no per-peer tag comparison is
  needed.
- ETHOS 0.3.0-beta.1 first shipped the rebuild: `ethos lane repair-signature --rebuild`
  for readiness, apply and rollback, and `ethos publish --rebuild` for
  publication into empty peers. Change `rebind-ethos-0-3-0-beta-1` bound the
  repository to that runtime on 2026-12-26 (task 1.1); the repository pins
  0.3.0-beta.3 since Change `rebind-ethos-0-3-0-beta-3`, which carries the same commands.
- Every commit, tag and Release identity changes, so the work has one order:
  the record is landed and its readiness reports no gap before anything is
  rewritten, and publication into the re-created project runs with CI off until
  every tag has been published.

## Goals / Non-Goals

**Goals:**

- Rewrite the history once through ETHOS, so no public commit carries the
  private peer's identity, the 129 `Co-authored-by: Junie` trailers or the
  "Generated with Claude Code" paragraph.
- Publish the rebuilt branches and retagged releases into the re-created GitHub
  project with CI off until every tag is published, then restore the Releases
  and the project settings.

**Non-Goals:**

- No change to the product's behavior, tests or declared release process.
- The proxy's history is not rewritten here; it follows with the same steps
  (proposal.md — Impact).
- Nothing is rewritten in a canonical checkout before the runtime ships and the
  record's readiness reports no gap.

## Decisions

**Rewrite through ETHOS's `history-rebuild-map` and its record, once.** The
record holds the ref set and the disposition of each ref, so the operation and
its inputs live in one place. The alternative, running `git filter-repo` or
`git replace` by hand over each ref, keeps neither the ref set nor the
dispositions, and the owner chose ETHOS's mechanism on 2026-11-05 and
2026-11-10.

**Run it on the pinned ETHOS runtime, which ships the rebuild.** ETHOS
0.3.0-beta.1 first shipped the readiness, apply and publish commands; earlier
releases had no command for it, so the owner deferred the rewrite on
2026-11-14 until such a release exists. The repository pins 0.3.0-beta.3.

**Re-create the GitHub project and publish into it.** The owner's decisions of
2026-11-05 and 2026-11-10 name re-creation rather than a push into the existing
project. Publication runs with CI off until every tag is published, and the
Releases and project settings are restored afterwards.

**The retag set and the retire set come from the record's ref set and
dispositions.** Two cases exist, and the classification is the record's:

- A tag the record maps to a rebuilt commit stays, and every released
  `CHANGELOG.md` section's tag is among them, so the release gate's agreement of
  tag, `VERSION`, first released section and `HEAD` reads the same after the
  rewrite (release-distribution's requirement "Version and changelog identity
  are consistent").
- Every other tag is retired.

**No capability requirement changes.** The requirements constrain the end state
— tag objects, changelog sections and their publication — not the process that
produces it, so the rebuilt history satisfies them unchanged. A one-time
operation is not a standing rule, and the record keeps it.

**One owner per fact.** OpenSpec owns this Change's intent and tasks; ETHOS owns
the record, the census and readiness, and the rewrite; Git and the Forge own
history, tags and Releases.

## Risks / Trade-offs

- Every commit, tag and Release identity changes → nothing is rewritten before
  task 1.1's readiness reports no gap, and publication runs with CI off until
  every tag is published.
- The rewrite is one-way once published → the record names the ref set and each
  ref's disposition before the rewrite, and the census and readiness run first.
- The rewrite runs on the pinned ETHOS runtime (0.3.0-beta.3 since Change
  `rebind-ethos-0-3-0-beta-3`); the record and its readiness gate it.
- The release gate requires tag, `VERSION`, first released section and `HEAD` to
  agree → the retag set keeps every released section's tag on its rebuilt
  commit, so the gate reads the same agreement.

## Migration Plan

The record was applied on 2027-01-01 and rolled back; Change `history-rebuild-2` carries the corrected record
that was applied.

1. Land the record on the runtime that ships the rebuild, and run the census and
   rebuild readiness until they report no gap (task 1.2).
2. Rewrite once; re-create the GitHub project; publish the rebuilt branches and
   retagged releases with CI off until every tag is published.
3. Restore the Releases and the project settings.
4. Retire every tag outside the retag set.

## Open Questions

- None. The record format is version 1 (`rebuild.toml`), and the draft is built
  against the release's own keyed scan and occurrence model.
