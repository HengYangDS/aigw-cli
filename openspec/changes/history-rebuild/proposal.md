# History Rebuild

## Why

AIGW's public history still carries the retired GitLab peer's identity in old
commits, 129 `Co-authored-by: Junie` trailers and, on 423 commits, the closing
paragraph "Generated with Claude Code" (counted on 2026-11-10 and 2026-11-13).
The tip has been free of the identity since 2026-11-07. The owner decided on
2026-11-05 and 2026-11-10 to rewrite that history once through ETHOS's
`history-rebuild-map`, and on 2026-11-14 to run the rebuild after ETHOS 0.2.0.

The GitLab release peer is retired (DR-0014; `retire-gitlab-peer`, archived
2026-12-16), so GitHub is the only peer left. The eleven `v0.1.0-rc.*` tags
whose GitLab objects differed no longer exist on a second peer and need no
reconciliation here.

## What Changes

- Land the rebuild record with its GitHub ref set and dispositions, and run
  ETHOS's census and rebuild readiness on the runtime that ships the rewrite.
- Rewrite once through ETHOS, re-create the GitHub project, publish the rebuilt
  branches and retagged releases into it with CI off until every tag is
  published, then restore the Releases and the project settings.
- Retire every tag outside the retag set.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None; the end state satisfies the existing requirements unchanged.

## Impact

Every commit, tag and Release identity changes on GitHub. The work waits for
ETHOS's maintainers to ship the second landing of `history-rebuild-map`,
planned after ETHOS 0.2.0; nothing is rewritten in a canonical checkout before
then. The proxy follows with the same steps.
