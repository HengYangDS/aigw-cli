## Context

Sources, read on 2026-11-30 between 08:39 and 08:46 CST at dev `cb1ef4c32`:

- the repository's Renovate image 44.239.1 in a dry run of its own policy (`--platform=local --dry-run=full`,
  read-only mount): one update, `jdx/mise-action` v5.3.0 to v5.4.0; held were the Mise image `2026.11.15-debian`
  (published 2026-11-29 at 15:44:01Z) and the Renovate images 44.264.1 and 45.4.0, for which Renovate's docker
  datasource gives no timestamp;
- `mise outdated --bump` at the declared 24 hours: no tool of the repository behind;
- the Go module proxy (`go list -m -u`): no direct requirement behind;
- npm's publish times of Codex, Claude Code and OpenSpec: the pinned 0.172.0, 2.1.332 and 2.2.0 are the newest;
- Hermes's releases: the pinned v0.23.5 is the newest;
- a lock refresh of the npm tree in a copy, with the locked npm and `--before` 24 hours earlier: no entry moves;
- `jdx/mise-action` v5.4.0, published 2026-11-28 at 17:53:11Z: tag commit `3277a0f272901982804abc53abd93520db809be4`;
  its notes change only GitHub-hosted Windows runners and fix the action to run the Mise binary it verified;
- the Renovate 45.3.2 index on ghcr.io: `sha256:d0358088501c7665688673c8932474b02517941703a16e970e8b4fcf235299cb`,
  released on GitHub 2026-11-27 at 17:44:49Z, the digest that openai-responses-proxy pins since its commit `2a525584`
  of 2026-11-29. Renovate 45.0.0's breaking changes touch `minimumReleaseAgeExclude` (pnpm security updates),
  `hostRules.dnsCache` and onboarding, none of which this repository's policy uses (`dependencies:inspect` also sets
  `RENOVATE_ONBOARDING=false`); its Node floor and base image v14 stay inside the image, which the two tasks run with
  their own entrypoints.

## Goals / Non-Goals

**Goals:**

- Every declared input at its latest stable release that the release age admits, except those held below.

**Non-Goals:**

- A change of a supply rule.
- The Mise release itself, which moves with the runner-owned executables.

## Decisions

### `jdx/mise-action` v5.4.0 is taken by its release commit

- **Rests on:** the release age of 24 hours, which v5.4.0 passed on 2026-11-29 at 17:53:11Z; the CUE authority pins
  each action by a full commit with its tag as a comment.
- **Considered:** take it; hold it.
- **Chosen because:** it is admitted, and its fix makes every later `mise` step run the verified binary.
- **Applies to:** `actions.mise` and the workflows generated from the CUE authority.

### Renovate moves to the image the proxy pins

- **Rests on:** the owner's word of 2026-11-18 that the host keeps one Renovate image; the owner's word of 2026-11-29,
  relayed by the session ETHOS 仓库纳管, to move every governed repository's supply to its latest stable release;
  openai-responses-proxy's move to 45.3.2 under that word.
- **Considered:** keep 44.239.1; take 45.4.0, the newest, published on GitHub 2026-11-28 at 19:43:40Z; take 45.3.2.
- **Chosen because:** 45.3.2 moves to the current major and leaves the host one image; 45.4.0 here alone would give
  the host two. The previous refresh left the image to the host's supply owner because moving it alone would have
  made a second image; the proxy's move set the host's image to 45.3.2, and following it makes none. Both
  repositories can move to a newer image together in a later refresh.
- **Applies to:** `vars.renovate_image`. The local image is pulled by digest and tagged with its release, so a prune of
  dangling images keeps it.

### The Mise 2026.11.15 release and image are held

- **Rests on:** the release was published on 2026-11-29 at 15:38:23Z and its image at 15:44:01Z, under 24 hours before
  the sweep; the CUE authority derives one Mise release from the image's tag and pins the runner-owned executables.
- **Considered:** take it in this refresh; hold it.
- **Chosen because:** it is not yet admitted, and it moves with the runner-owned executables.
- **Applies to:** `miseImage`, the runner-owned executables and `jdx/mise-action`'s Mise version. Owner: this
  session's next supply refresh.

## Risks / Trade-offs

- **Renovate 45 refuses a key of this policy** → no gate of the proof runs Renovate, so task 1.2's manual
  `mise run dependencies:check` and a dry run of the policy with the new image are the evidence; both passed on
  2026-11-30 at 08:5x. A refusal found later returns the image to 44.239.1.
- **mise-action v5.4.0 changes a hosted job's Mise** → the proposal's hosted runs fail visibly before `dev` moves.
