## Context

Moved by this Change. Each row is the newest stable release of its source that
had passed the 24-hour age at the 2026-12-14 11:52Z reading.

| Input                           | From     | To      | Published (UTC)                | Age at 11:52Z |
| ------------------------------- | -------- | ------- | ------------------------------ | ------------- |
| `uv`                            | 0.13.13  | 0.13.15 | 2026-12-12T10:36:16Z           | 49 h          |
| `gh`                            | 2.106.1  | 2.107.0 | 2026-12-10T22:12:56Z           | 86 h          |
| `github:goreleaser/goreleaser`  | 2.20.5   | 2.20.6  | 2026-12-10T12:57:24Z           | 95 h          |
| `charm.land/bubbletea/v2`       | v2.2.0   | v2.3.0  | 2026-12-09T08:17:17Z           | 124 h         |
| `github.com/mattn/go-runewidth` | v0.0.31  | v0.0.33 | 2026-12-11T15:38:46Z           | 68 h          |
| `github.com/zalando/go-keyring` | v0.2.8   | v0.2.9  | 2026-12-12T12:04:35Z           | 48 h          |
| `@fission-ai/openspec`          | 2.3.0    | 2.4.1   | 2026-12-12T21:06:54Z           | 39 h          |
| `tar` (override)                | 8.1.6    | 8.1.8   | 2026-12-12T18:01:50Z           | 42 h          |

Held by the release age. Each is the newest release of its source and still
inside the 24-hour age; a later lane may take it once that age ends.

| Input             | Locked    | Held release | Published (UTC)        | Age ends               |
| ----------------- | --------- | ------------ | ---------------------- | ---------------------- |
| `jdx/mise-action` | v5.6.0    | v5.6.1       | 2026-12-14T01:29:49Z   | 2026-12-15T01:29:49Z   |
| `glab`            | 1.138.0   | 1.139.0      | 2026-12-14T03:02:15Z   | 2026-12-15T03:02:15Z   |
| `prettier`        | 3.10.2    | 3.10.3       | 2026-12-14T03:00:08Z   | 2026-12-15T03:00:08Z   |
| Mise image        | 2026.12.7 | 2026.12.8    | 2026-12-14T11:49:23Z   | 2026-12-15T11:49:23Z   |

Mise's own `latest` answer for `glab` is still 1.138.0. GitLab's release record
dates 1.139.0 at 2026-12-14T03:02:15Z, and the policy takes the publisher's
record over a registry's silence. `skills` 1.9.1 is not a candidate either:
`@fission-ai/openspec` 2.4.1 pins it exactly, so that dependency's next release
decides it, and `npm outdated --all` reports nothing.

Past the age and held for deliberate admission. Each is the newest release of
its source that had passed the age, and each belongs to a class
`docs/governance/dependency-maintenance.md` keeps off the automatic path.

| Input          | Locked  | Candidate | Published (UTC)      | Age at 11:52Z | Class                    |
| -------------- | ------- | --------- | -------------------- | ------------- | ------------------------ |
| Renovate image | 45.19.1 | 45.32.2   | 2026-12-13T09:48:44Z | 26 h          | image                    |
| Codex          | 0.175.0 | 0.177.4   | 2026-12-12T22:05:14Z | 38 h          | native client, pre-1.0   |
| Claude Code    | 2.1.341 | 2.1.346   | 2026-12-11T18:45:41Z | 65 h          | native client            |
| Hermes         | v1.0.0  | v1.0.3    | 2026-12-12T20:35:40Z | 39 h          | native client            |

Renovate publishes many releases a day. At the 11:52Z reading the newest was
45.32.3 (2026-12-13T20:45:01Z, inside the age); a later read at 13:24Z found
45.34.3, published 2026-12-14T13:19:33Z, also inside the age. The candidate for
the image is the newest release that had passed the age, which the table names.

Times are read from each source's own release record: `gh release list` for
`uv`, `gh` and goreleaser, the Go module proxy through
`go list -m -json <module>@latest` for the three modules, npm's time record for
`@fission-ai/openspec`, the two clients and `prettier`, `gh api` on
`renovatebot/renovate`, `NousResearch/hermes-agent` and `jdx/mise-action`, and
GitLab's releases API for `glab`. The declared age is 24 hours.

## Goals / Non-Goals

**Goals:** every one of the seven moved rows names its latest admissible stable
release in the repository's own manifest, with the lock recording the same
version; every further behind pin is named with its candidate and the reason it
waits; the repository's checks pass on the moved tree.

**Non-Goals:** no behavior change, no new dependency, no move of a release
inside the age, no move of a deliberate-admission pin, and no widening to the
nine transitive Go modules that have newer versions.

## Decisions

**D1 — The seven rows move; each is latest stable and past the age.** The
candidates were read from each source's release record at 11:52Z, and every age
is between 39 and 124 hours. `mise latest` reports each Mise tool at the
version in the table and no newer stable release; the Go proxy's `@latest` is
the table's version for all three modules; npm's `version` is 2.4.1.

**D2 — Three releases wait for the age to end.** `jdx/mise-action` v5.6.1
(2026-12-14T01:29:49Z), `glab` 1.139.0 (2026-12-14T03:02:15Z) and `prettier`
3.10.3 (2026-12-14T03:00:08Z) are the newest releases of their sources and are
inside the 24-hour age. The scenario "A new release is still inside the
minimum release age" holds them: each keeps its locked version, and the table
names it with the time its age ends.

**D3 — The nine transitive updates are not pinned here.** `go list -m -u all`
reports these newer versions: `go-udiff` v0.4.2, `bitset` v1.30.0,
`charmbracelet/x/errors` v0.0.0-20261213002756-ca85e2449521, `go-md2man` v2.0.7,
`go-cmp` v0.7.0, `goldmark` v1.8.7, `x/exp`
v0.0.0-20261211212107-2c960c75c82f, `x/telemetry`
v0.0.0-20261211134055-24ec0bb290ec and `check.v1`
v1.0.0-20201130134442-10cb98267c6c. No package in the build selects any of those
releases: `go mod why` needs none of them, except `go-udiff`, which only
`bubbles/v2/help.test` reaches. The scenario "A stable transitive update is
available" says an unused transitive update SHALL NOT create a new pin and that
the owning direct dependency and native resolver determine the closure. The
scenario "A transitive locked release advances" requires this calculation to
report the lock refresh that would take an advanced locked release: the nine are
reported here with their candidates, and no lock refresh takes them because no
owning dependency advanced. `github.com/bits-and-blooms/bitset` is the exception in this Change's
own graph: it was absent from the base tree, and `bubbletea` v2.3.0 requires
v1.24.6, so the resolver added it. Its newer v1.30.0 stays one of the nine and
waits the same way.

**D4 — Native resolvers move the locks.** `mise lock` writes the Mise lock,
`go get` the module graph, and `npm install --package-lock-only` the npm lock.
No lock entry is edited by hand. `mise lock` reported "66 targets checked" and
its own line "Pruned 3 stale version entries" naming `gh@2.106.1`,
`github:goreleaser/goreleaser@2.20.5` and `uv@0.13.13`; the lock diff replaces
exactly three `version =` lines and, with each, its `specifiers` line and the
three platforms' checksum, url and url_api entries.

**D5 — Four pins past the age wait for deliberate admission.** The Renovate
image, Codex, Claude Code and Hermes are the newest releases of their sources
past the age, and
`docs/governance/dependency-maintenance.md` keeps native client proposals,
images, pre-1.0 and major versions off the automatic path. This Change names
them with their candidates so the candidate calculation reports them, as the
scenario "A pinned client publishes a newer stable release" requires, and holds
them. Moving one needs its own acceptance: the image needs a rendered pipeline
and a hosted run, and a native client pin needs the client installation and the
journey that measures it. The Change `admission-pins-2026-12-14` takes all four
in its own lane.

## Verification

- `mise install --locked` succeeds and the Mise lock records the three new
  tool versions.
- `go mod verify` and `go build ./...` succeed.
- `npm ci` succeeds from the new lock.
- `mise run check` exits 0 on the final head with its statement coverage and
  dependency gate.

## Risks / Trade-offs

- `go-keyring` v0.2.9 and `bubbletea` v2.3.0 are pre-1.0 or young lines; the
  repository's tests exercise both, and the check runs them.
- The Go resolver may pull a newer transitive version than the table names when
  a module's own go.mod requires it; the lock records whatever it resolves, and
  the change names the resolved values in its commit.
- OpenSpec 2.4.1 is the npm tool that validates this repository's OpenSpec
  documents; a stricter parser could refuse an existing document. The check's
  OpenSpec gate settles it, and a refusal is reported rather than worked around.
- The four deliberately held pins stay behind until their own lane admits them.
  Until then the repository's supply is current on every row the automatic path
  governs and behind on four it does not.

## Migration

One commit moves the three ecosystems and records the CHANGELOG entry; the
lane's check runs on that head.

## Review answers

The first review covered `68a9b0caa..30cae5338` and found one blocking and
three medium defects and three low ones. Each is answered here.

- **The scope claim was false** (`proposal.md`, "Seven inputs are behind"):
  four pins were past the age and neither moved nor named. The proposal now
  names them, the context table gives each candidate and its age, and D5
  records why they wait.
- **Two held releases were unnamed** (scenario "A new release is still inside
  the minimum release age"): the context table names `glab` 1.139.0 and
  `prettier` 3.10.3 with the time each age ends, and D2 states it.
- **D3 was false about `bitset`**: it entered the graph through `bubbletea`
  v2.3.0, which requires v1.24.6 while the base tree carried none of it, and
  its newer v1.30.0 is one of the nine. D3 now says so and cites both
  transitive scenarios.
- **The CHANGELOG repeated "No product behavior changes."**: the duplicate line
  is removed.
- **Task 2.1 named no head and was unticked**: it carries the head and counts of
  the check that runs on the answered tree.
- **"Three stale entries pruned" was not observable**: D4 records that the
  phrase is `mise lock`'s own line, names the three entries it named, and says
  what the lock diff shows for each.
- **D3 cited one transitive scenario**: it now cites "A stable transitive
  update is available" and "A transitive locked release advances".
