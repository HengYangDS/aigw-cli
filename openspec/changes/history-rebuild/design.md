# Design

## Context

See proposal.md — Why for the identity that remains in history and the owner's
decisions of 2026-11-05, 2026-11-10 and 2026-11-14.

The constraints that shape the approach:

- History exists in two independent peers, GitHub and GitLab, and each holds its
  own objects. GitLab names a different object than GitHub for eleven
  `v0.1.0-rc.*` tags (rc.74 to rc.77, rc.82 to rc.88), left by the backfill of
  2026-10-28; the per-peer comparison is retained in
  `build/evidence/gitlab-peer-reconciliation/rc-tag-identities-20261020/` of the
  main checkout (`README.md`, `SHA256SUMS`, `comparison.txt`,
  `github-ls-remote.txt`, `gitlab-ls-remote.txt`, `rc-tag-pairs.zsh`).
- The repository selects ETHOS 0.2.0-beta.14 (`ethos --version` reads
  `0.2.0-beta.14`). The rewrite needs the second landing of
  `history-rebuild-map`, planned after 0.2.0, so no rewrite can run yet; task 1.1
  binds that release and carries its review on 2026-12-19.
- Every commit, tag and Release identity changes, so the work has one order:
  the record is landed and its readiness reports no gap before anything is
  rewritten, and publication into the re-created peers runs with CI off until
  every tag has been published.

## Goals / Non-Goals

**Goals:**

- Rewrite the history once through ETHOS, so no public commit carries the
  private peer's identity, the 129 `Co-authored-by: Junie` trailers or the
  "Generated with Claude Code" paragraph, on either peer.
- Leave both peers holding the same object for every surviving tag.

**Non-Goals:**

- No change to the product's behavior, tests or declared release process.
- The proxy's history is not rewritten here; it follows with the same steps
  (proposal.md — Impact).
- No hand reconciliation of per-peer tag objects outside the retire set: task
  1.2 closes when both peers hold the same object for every remaining tag.
- Nothing is rewritten in a canonical checkout before the runtime ships and the
  record's readiness reports no gap.

## Decisions

**Rewrite through ETHOS's `history-rebuild-map` and its record, once.** The
record holds the ref set and the disposition of each ref, so the operation and
its inputs live in one place. The alternative, running `git filter-repo` or
`git replace` by hand over each ref, keeps neither the ref set nor the
dispositions, and the owner chose ETHOS's mechanism on 2026-11-05 and
2026-11-10.

**Run it on the ETHOS release after 0.2.0.** Task 1.1 waits for the second
landing of `history-rebuild-map`; the alternative of starting on 0.2.0-beta.14
is what the owner deferred on 2026-11-14 until that release exists.

**Re-create both projects and publish into them.** The owner's decisions of
2026-11-05 and 2026-11-10 name re-creation rather than a push into the existing
projects; this design records that choice and does not re-open it. Each peer
then receives the rebuilt branches and the retagged releases, and task 1.2's
close condition — both peers holding the same object for every remaining tag —
is read on the re-created projects. Publication runs with CI off until every tag
is published, and the Releases and project settings are restored afterwards.

**The retag set and the retire set come from the record's ref set and
dispositions.** Two cases exist, and the classification is the record's:

- A tag the record maps to a rebuilt commit stays, and every released
  `CHANGELOG.md` section's tag is among them, so the release gate's agreement of
  tag, `VERSION`, first released section and `HEAD` reads the same after the
  rewrite (release-distribution's requirement "Version and changelog identity
  are consistent").
- Every other tag is retired. The eleven `v0.1.0-rc.*` tags whose per-peer
  objects differ are in this case, so their reconciliation is this Change's
  task 1.2 instead of `gitlab-peer-reconciliation` task 3.1.

The alternative, reconciling the eleven by rewriting one peer's tag object to
the other's, was where `gitlab-peer-reconciliation` held it; moving it here
keeps every tag decision with the record that produces the new objects.

**No capability requirement changes.** The requirements constrain the end state
— tag objects, changelog sections and their publication — not the process that
produces it, so the rebuilt history satisfies them unchanged. The alternative of
adding a requirement about history rewriting was not taken: a one-time operation
is not a standing rule, and the record keeps it.

**One owner per fact.** OpenSpec owns this Change's intent and tasks; ETHOS owns
the record, the census and readiness, and the rewrite; Git and each Forge own
history, tags and Releases; the rc-tag comparison stays in its existing evidence
directory and is read there, not copied into this Change.

## Risks / Trade-offs

- Every commit, tag and Release identity changes on both peers → nothing is
  rewritten before task 1.1's readiness reports no gap, and publication runs
  with CI off until every tag is published.
- The rewrite is one-way once published → the record names the ref set and each
  ref's disposition before the rewrite, and the census and readiness run first.
- A surviving tag with different per-peer objects would leave the peers
  disagreeing → task 1.2 closes only when both peers hold the same object for
  every remaining tag, and the eleven known cases leave with the retire set.
- The work waits on an ETHOS release after 0.2.0 → task 1.1 carries the review
  on 2026-12-19, and nothing else here runs before it.
- The release gate requires tag, `VERSION`, first released section and `HEAD` to
  agree → the retag set keeps every released section's tag on its rebuilt
  commit, so the gate reads the same agreement.

## Migration Plan

1. Bind the runtime that ships the second landing of `history-rebuild-map`, land
   the record, and run the census and rebuild readiness until they report no gap
   (task 1.1).
2. Reconcile the eleven rc tags into the retire set (task 1.2).
3. Rewrite once; re-create the GitHub and GitLab projects; publish the rebuilt
   branches and retagged releases with CI off until every tag is published.
4. Restore the Releases and the project settings.
5. Retire every tag outside the retag set.

## Open Questions

- The second landing's record format is not available until task 1.1 binds it.
  The record is drafted against that release, and this question changes neither
  the approach nor the task breakdown.
