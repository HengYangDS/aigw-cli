## Context

Sources read on 2026-12-08 between 20:48 and 21:45 CST at `dev e8075bea2`. The floor is computed at 13:44Z
(21:44 CST): an admitted release was published at or before 2026-12-07T13:44Z.

- `.config/mise/config.toml` with `mise outdated --bump`, 21:37: three tools have a newer release — `uv` 0.13.13
  (GitHub `releases/latest`, published 2026-12-04T15:28:05Z), `gh` v2.106.1 (2026-12-04T00:13:44Z) and
  `github:goreleaser/goreleaser` v2.20.5 (2026-12-06T06:20:29Z). Every other tool is at the latest its declared
  range admits.
- the npm registry, 20:50 and 21:36: `js-yaml` 5.5.1 published 2026-12-06T16:53:54Z. `package.json` already declares
  `@fission-ai/openspec` 2.3.0, `markdownlint` 0.42.2 and `prettier` 3.10.2, each its latest release; `npm outdated`
  reports them as behind only because `node_modules` predates the last install. The manifest is the subject here.
- the Go module proxy, 20:48 to 20:52: fourteen modules have updates, every one past the floor —
  bubbles/v2 v2.2.2 (2026-11-20), bubbletea/v2 v2.2.0 (2026-11-26), go-udiff v0.4.2 (2026-11-15), bitset v1.30.0
  (2026-11-19), ultraviolet `20261204153200` (12-04 15:32), x/errors `20261206002344` (12-06 00:23), go-md2man
  v2.0.7 (2025-04-24), go-cmp v0.7.0 (2025-01-14), sshsig v0.6.0 (2026-12-05T18:51:24Z), goldmark v1.8.7
  (2026-10-30), x/crypto v0.60.0 (2026-12-04T22:11:39Z), x/exp `20261206190424`, x/telemetry `20261202151440`, and
  gopkg.in/check.v1's pseudo-version.
- npm, 21:38: Codex 0.174.0 published 2026-12-04T02:12:08Z; Claude Code 2.1.337 published 2026-12-04T17:10:04Z.
- GitHub releases, 21:44: the newest Renovate release the floor admits is 45.19.1 (2026-12-07T13:09:48Z); 45.19.2
  (14:19:31Z) and every later release are under it. The index of `ghcr.io/renovatebot/renovate:45.19.1`, read
  through ghcr's anonymous pull token, is
  `sha256:c035f16b5820f039e247062d441394e6d4fc3f9ee666a038ca9fddba2fe9af40`.
- `jdx/mise-action` v5.6.0 published 2026-12-07T23:29:13Z, fourteen hours before the sweep: under the floor.
- `jdx/mise` v2026.12.5 published 2026-12-07T11:23:31Z: past the floor. The pipelines name the Mise image by digest
  and expect the same release's executable under `/opt/mise-aigw-cli/<version>/bin` on the GitLab macOS ARM64 host.
  That host step is not part of this Change.
- Hermes stays at v0.23.6. Its release source was not read in this sweep, so "no newer release exists" is unproved
  here and no move is claimed.

## Goals / Non-Goals

**Goals:**

- Every declared input at the latest stable release the floor admits, except the two held under Decisions.

**Non-Goals:**

- A change of a supply rule.
- Installing or removing Mise on the CI hosts; the owner of the CI hosts does that.
- The supply of openai-responses-proxy, which its own session owns.
- The host's shared Homebrew Mise.

## Decisions

1. **The Mise image stays at 2026.12.2.** The image, the macOS executable's checksum and its directory move
   together, and the host step that puts the executable on the GitLab macOS runner is another owner's. A later
   Change moves all three once that directory exists.
2. **`jdx/mise-action` stays at v5.5.0.** v5.6.0 was fourteen hours old at the sweep.
3. **The floor is read as the highest stable release published at or before now minus 24 hours**, not as "the
   newest release if it is old enough". That is why the Renovate image moves to 45.19.1 while 45.20.7 is five hours
   old, the same reading `supply-refresh-dec05` used.
4. **The npm manifest is the subject, not `node_modules`.** A stale installed tree is a local state, not a
   repository one.
5. **The Go modules move together.** `go get -u ./...` followed by `go mod tidy` resolves the set the build needs;
   six modules moved and nine did not, because none of the nine is in `go.mod` — no package in the build selects a
   newer version of it, and `go get` on it would add an indirect requirement nothing uses. `go list -m -u all` still
   reports the nine; the Change takes the resolver's result and records it rather than hand-picking.
6. **The license line states the expression and nothing else.** The LICENSE text stays the grant; `package.json`
   carries the SPDX expression ETHOS reads.
7. **The native clients move inside the CUE authority**, so the pipelines that install them are generated from one
   declaration rather than edited twice.

## Risks / Trade-offs

- `bubbletea` and `bubbles` minors and goldmark's v1.4 to v1.8 jump touch the terminal interface; `mise run check`,
  the native journeys and the proof are the gate.
- The Renovate image reference is an index digest over several platforms; the repository's own Renovate run will
  pull the same tag.

## Migration Plan

1. The three Mise tools re-lock; every job installs from the lock.
2. The npm and Go moves are lock-level and need no consumer action.
3. The native clients move with the pipelines; the first hosted run installs the new versions.
4. When the CI host owner installs Mise 2026.12.5, a later Change moves the image, the executable checksum and the
   directory in one step.
