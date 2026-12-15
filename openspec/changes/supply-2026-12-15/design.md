# Design: Supply Refresh, 2026-12-15

## Context

Moved by this Change. Each row is the newest stable release of its source, with
the age at which it may move, read on 2026-12-15 at 02:15Z.

| Input      | From    | To      | Published (UTC)      | Age ends             |
| ---------- | ------- | ------- | -------------------- | -------------------- |
| `glab`     | 1.138.0 | 1.139.0 | 2026-12-14T03:02:15Z | 2026-12-15T03:02:15Z |
| `prettier` | 3.10.2  | 3.10.3  | 2026-12-14T03:00:08Z | 2026-12-15T03:00:08Z |

Held, with the class that keeps it off this Change.

| Input             | Locked    | Candidate | Published (UTC)      | Age ends             | Class  |
| ----------------- | --------- | --------- | -------------------- | -------------------- | ------ |
| `jdx/mise-action` | v5.6.0    | v5.6.1    | 2026-12-14T01:29:49Z | 2026-12-15T01:29:49Z | Action |
| Mise image        | 2026.12.7 | 2026.12.8 | 2026-12-14T11:51:57Z | 2026-12-15T11:51:57Z | image  |

The Mise image's time is its registry tag's own record; the GitHub release of
the same version dates 11:49:23Z, three minutes earlier, and the registry
answer is the one the image's digest is published with.

## Goals / Non-Goals

**Goals.** Move the two rows that are on the normal supply path and have
reached the declared release age, with each move made after its own age ends.

**Non-Goals.** No Go module, npm OpenSpec or `tar` row: the previous Change
took every candidate that had passed the age. No deliberately admitted pin.
No change to the age itself.

## Decisions

The declared age is 24 hours, from `.config/checks/renovate/renovate.json5`,
which states that no rule below it declares an age of its own and that a
release whose registry publishes no time stays held. Both rows carry a
publisher-recorded time, so both move on their own clock.

The authority for each time is its publisher, not a registry's silence:
GitLab's release record for `glab` (Mise's own `latest` answer is still
1.138.0) and npm's own time for `prettier`. This is the same rule the previous
Change used for `glab`.

`jdx/mise-action` and the Mise image stay off this Change because
`docs/governance/dependency-maintenance.md` puts Actions and images on
deliberate admission. Their times are recorded here so a later lane does not
have to look them up again. The owner's answer of 2026-12-15 chose to take
today's rows; whether it also admits the Action is a question this Change puts
to them rather than assumes.

Relocking `glab` to 1.139.0 caused `mise lock` to drop 24
`checksum_source = "mise-versions"` lines that Change
`openspec/changes/archive/2026-12-13-bind-ethos-beta-15` wrote for eight
tools (cue, scc, gitleaks, apple-codesign, lychee, hyperfine, shellcheck,
typos). The current stable Mise writer no longer emits that field for those
tools, so their absence in the new lock is consistent with the generator. The
lock-refresh acceptance step — `mise install --locked` followed by
`git diff --exit-code HEAD -- .config/mise/mise.lock` with no unexpected delta
— proves the omission matches the generator and not a manual edit.

## Verification

`mise install --locked` proves the relocked tool; `npm ci` proves the moved
lock; `mise run check` proves the tree under the repository's own gates,
`dependencies:check` included, which reads each release's own time.

## Risks / Trade-offs

- `dependencies:check` refuses an edit made before a row's age ends. The two
  edits therefore wait for 03:00:08Z and 03:02:15Z rather than being made now
  and checked later.
- `glab` is the tool the lane driver uses for GitLab reads. A failed download
  would show at the next `glab` call and at the check's dependency step; the
  lock carries the checksum either way.

## Migration

None. The moved versions are resolved from declarations at install time; no
stored state changes.
