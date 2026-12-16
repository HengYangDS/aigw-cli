---
subject: aigw:decision:0014
role: decision
state: canonical
decision_id: DR-0014
decision_status: accepted
relations:
  canonical_for: One Declared Forge Peer
  narrows: DR-0007
---

# DR-0014: One Declared Forge Peer

- Date: 2026-12-16
- Owner: Release maintainers

## Context

The repository declared two publication peers, so every lane published,
unproposed and retired twice. The GitLab peer is a private host that is
regularly unreachable; on 2026-12-16 its 108 refs were all present on GitHub and
its registry was empty, so the second peer held nothing the public forge lacked
while adding a failure mode and a step to every release. Work had already been
local-first, and the owner decided to keep one forge. DR-0007 left the peer set
open as "any selected GitLab or GitHub peer"; the two-peer wording is what this
record narrows.

## Decision

The repository declares zero or one independent optional publication peer, and
it declares GitHub.

- DR-0007's object-identity invariants stand unchanged: local Git constructs and
  signs one product object, and the declared peer hosts it unchanged.
- Two peers leave nothing dormant that a flag could revive. GitLab transport, its
  credential path, its runner admission, `--peer gitlab`, the packaged-input
  negotiation that existed for it, the `glab` probe and the second CI graph are
  removed, together with the tests that existed only to speak its API.
- The retired variables `AIGW_GITLAB_RELEASE_ORIGIN` and
  `AIGW_GITLAB_RELEASE_REPOSITORY` are refused by the source validator with an
  error that names the variable, so a stale environment cannot redirect an
  update or rejoin a run.
- Zero peers stays a complete local topology: build, proof and local acceptance
  never require GitHub.
- History stays as written. Changelog entries, archived changes and decision
  records that describe the former peer are records of what was, not claims
  about what is.

## Alternatives Rejected

- **Keep GitLab behind a flag for a future need:** rejected because a second
  publication plane still needs credential, runner and refusal rules that no
  reachable host can exercise; an unreachable peer proves nothing.
- **Keep the `glab` probe for parity:** rejected because it would have no
  consumer; a tracked executable probe is a declaration that something uses it.
- **Add a generic multi-peer plugin:** rejected as speculative. No current
  requirement selects a second peer, and one implementation serves the peer that
  exists.
- **Make GitHub required for local builds:** rejected because the local product
  object and its proof never depended on a Forge.

## Consequences and Boundary

Publication, CI and CI diagnostics name one peer. A GitLab operation has no
supported path, and its variables fail before any network work. Cross-peer
atomicity language is gone: one publication either completes or is rolled back on
its own. A release keeps one credential authority, `GH_TOKEN` or `GITHUB_TOKEN`,
and one hosted matrix. A second peer returns only through a new decision record
that adds its transport and its tests; the retired code is not a starting point.
The GitLab project itself is outside the repository: its deletion is an operator
action after landing, and its releases, packages and merge requests are not
restorable afterwards.

## Evidence and Revisit

Evidence: the OpenSpec change `retire-gitlab-peer`, which narrows the accepted
requirements to the declared peer, removes the second graph and its transport,
and tests the retired-variable refusal; the CUE graph renders for GitHub alone.
Revisit if a second distribution peer is needed again, or if GitHub stops being
the repository's hosting peer.
