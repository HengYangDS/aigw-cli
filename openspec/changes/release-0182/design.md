## Context

Two Changes landed on `dev` after `v0.18.1` (`a8c09d375`, tagged 2026-12-08):

- `mise-2026-12-5`, archived as `4ad75ccf2`: every CI job runs Mise 2026.12.5, GitHub installs it with
  mise-action 5.6.0, GitLab's macOS jobs verify the host's shared Homebrew Mise and no longer use a copy AIGW kept,
  and that copy and its directories are removed.
- `go-1-27-5`, archived as `14739d387`: the Mise declaration, its lock, the `go.mod` directive and the
  standard-library licence override name Go 1.27.5, whose release note names fixes to `encoding/json`,
  `encoding/json/v2`, `mime`, `mime/multipart` and `net/http`.

`lock-refresh-dec09` (`19f224f63`) re-resolved transitive npm entries under the floors the repository already
declares; it changed no user-visible behavior and enters no release note, as its own proposal states.

## Goals / Non-Goals

**Goals:**

- `VERSION` and the changelog name 0.18.2 for the UTC day of the preparation.
- The two entries under Unreleased move into that section unchanged in meaning.

**Non-Goals:**

- Any product, test or specification change.
- Closing a supply item that the 24-hour release age still holds; those wait for a later Change.

## Decisions

1. **Go 1.27.5 is a patch of the released program, not only of the build.** The standard library a released binary
   embeds is compiled from it, and its fixes reach the program, so the entry stays under `Changed` with the
   packages named; it says nothing beyond what the release note states.
2. **The CI entry states that the released program does not change**, because the Mise and mise-action moves are
   tooling: a user receives the same program from the same commit.
3. **The date is the UTC day of the preparation**, which the release tooling requires and refuses if it lies after
   the current UTC day.

## Risks / Trade-offs

- None beyond the release mechanics the tooling gates: the first published heading must equal `VERSION`, the
  versions must run in strict descending order, and the tag must name this Change's archive commit.

## Migration Plan

1. Land this Change on `dev`.
2. `release-step.zsh` publishes `main`, signs `v0.18.2` and builds the bundle; the release chain notarizes,
   publishes the GitHub Release, moves the tap and cuts over.
