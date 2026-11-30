# History Rebuild

## Why

AIGW's public history still carries the private GitLab peer's identity in old
commits, 129 `Co-authored-by: Junie` trailers and, on 423 commits, the closing
paragraph "Generated with Claude Code" (counted on 2026-11-10 and 2026-11-13).
The tip has been free of the identity since 2026-11-07. The owner decided on
2026-11-05 and 2026-11-10 to rewrite that history once and re-create both peers
through ETHOS's `history-rebuild-map`, and on 2026-11-14 to run the rebuild
after ETHOS 0.2.0.

GitLab also names other tag objects than GitHub for eleven `v0.1.0-rc.*` tags
(rc.74 to rc.77 and rc.82 to rc.88), left by the backfill of 2026-10-28. Those
tags leave with the rebuild's retire set, so their reconciliation moves here
from `gitlab-peer-reconciliation`, where it was task 3.1.

## What Changes

- Land the rebuild record with its ref set and dispositions, and run ETHOS's
  census and rebuild readiness on the runtime that ships the rewrite.
- Rewrite once through ETHOS, re-create the GitHub and GitLab projects, publish
  the rebuilt branches and retagged releases into them with CI off until every
  tag is published, then restore the Releases and the project settings.
- Retire every tag outside the retag set, the eleven differing rc tags among
  them.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None yet. The design decides whether `release-distribution` changes.

## Impact

Every commit, tag and Release identity changes, on both peers. The work waits
for ETHOS's maintainers to ship the second landing of `history-rebuild-map`,
planned after ETHOS 0.2.0; nothing is rewritten in a canonical checkout before
then. The proxy follows with the same steps.
