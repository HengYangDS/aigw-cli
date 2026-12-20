## Context

The Changes archived on `dev` after `v0.18.3` (`1fa1477fa`, tagged 2026-12-15) left their user-relevant entries
under Unreleased. Two are Breaking: `retire-gitlab-peer` removes the GitLab release peer, and
`credential-write-boundaries` makes `aigw credential` refuse an interactive standard output. The rest change what
`aigw setup`, `aigw check`, `aigw config rollback` and `aigw self uninstall` report or keep, and the shipped team
file follows the 2026-12-17 and 2026-12-20 catalog readings. `fast-format-gates` changes no product behavior and
has no changelog entry.

## Goals / Non-Goals

**Goals:**

- `VERSION` and the changelog name 0.19.0 for the UTC day of the preparation.
- The entries under Unreleased move into that section unchanged in meaning.

**Non-Goals:**

- Any product, test or specification change.
- Rewriting an Unreleased entry's meaning; only its heading moves.

## Decisions

1. **The release Change only bumps `VERSION` and moves the Unreleased entries.** Each entry already states what
   its archived Change did; no entry needs a new sentence.
2. **The date is the UTC day of the preparation**, which the release tooling requires and refuses if it lies
   after the current UTC day. The lane's host tickets of 2026-12-20T12:xxZ put the preparation on that UTC day.

## Risks / Trade-offs

- The two Breaking changes change what a user's scripts or credential printout see; the entries name both and
  what to run instead.
- Release mechanics the tooling gates: the first published heading must equal `VERSION`, versions run in strict
  descending order, and the tag must name this Change's archive commit.

## Migration Plan

1. Land this Change on `dev`.
2. The release step publishes `main`, signs `v0.19.0` and builds the bundle; the release chain notarizes,
   publishes the GitHub Release, moves the tap and cuts over.
3. Re-apply the shipped team file to the owner's configuration; the owner's local choices stay as they are
   (Claude Code and Hermes `suheai/claude-code-opus-5-5`, Codex `codex-gpt-6.3-astra`).

## Open Questions

None.

## Verification

- `mise run check` on the lane head, under one host ticket; the changelog and VERSION gates read both files.
- `ethos land --release` refuses a heading whose version or date disagrees with `VERSION` and the UTC day.
