## Context

Moved by this Change. Each row is the newest stable release of its source that
had passed the 24-hour age at the 2026-12-14 11:52Z reading.

| Input                               | From          | To            | Published (UTC)      | Age at 11:52Z |
| ----------------------------------- | ------------- | ------------- | -------------------- | ------------- |
| `uv`                                | 0.13.13       | 0.13.15       | 2026-12-12T10:36:16Z | 49 h          |
| `gh`                                | 2.106.1       | 2.107.0       | 2026-12-10T22:12:56Z | 86 h          |
| `github:goreleaser/goreleaser`      | 2.20.5        | 2.20.6        | 2026-12-10T12:57:24Z | 95 h          |
| `charm.land/bubbletea/v2`           | v2.2.0        | v2.3.0        | 2026-12-09T08:17:17Z | 124 h         |
| `github.com/mattn/go-runewidth`     | v0.0.31       | v0.0.33       | 2026-12-11T15:38:46Z | 68 h          |
| `github.com/zalando/go-keyring`     | v0.2.8        | v0.2.9        | 2026-12-12T12:04:35Z | 48 h          |
| `github.com/bits-and-blooms/bitset` | v1.24.6       | v1.30.0       | 2026-11-19T05:29:10Z | 606 h         |
| `@fission-ai/openspec`              | 2.3.0         | 2.4.1         | 2026-12-12T21:06:54Z | 39 h          |
| `tar` (override)                    | 8.1.6         | 8.1.8         | 2026-12-12T18:01:50Z | 42 h          |

Held by the release age. Each is the newest release of its source and still
inside the 24-hour age; a later lane may take it once that age ends.

| Input             | Locked    | Held release | Published (UTC)      | Age ends             |
| ----------------- | --------- | ------------ | -------------------- | -------------------- |
| `jdx/mise-action` | v5.6.0    | v5.6.1       | 2026-12-14T01:29:49Z | 2026-12-15T01:29:49Z |
| `glab`            | 1.138.0   | 1.139.0      | 2026-12-14T03:02:15Z | 2026-12-15T03:02:15Z |
| `prettier`        | 3.10.2    | 3.10.3       | 2026-12-14T03:00:08Z | 2026-12-15T03:00:08Z |
| Mise image        | 2026.12.7 | 2026.12.8    | 2026-12-14T11:51:57Z | 2026-12-15T11:51:57Z |

The Mise image's time is its registry tag's own record (Docker Hub reports the
tag last updated at 2026-12-14T11:51:57Z); the GitHub release of the same
version dates 11:49:23Z, three minutes earlier. Mise's own `latest` answer for
`glab` is still 1.138.0; GitLab's release record dates 1.139.0 at
2026-12-14T03:02:15Z, and the policy takes the publisher's record over a
registry's silence.

Past the age and held for deliberate admission. Each is the newest release of
its source that had passed the age, and each belongs to a class
`docs/governance/dependency-maintenance.md` keeps off the automatic path.

| Input          | Locked  | Candidate | Published (UTC)      | Age at 11:52Z | Class                  |
| -------------- | ------- | --------- | -------------------- | ------------- | ---------------------- |
| Renovate image | 45.19.1 | 45.32.2   | 2026-12-13T09:48:44Z | 26 h          | image                  |
| Codex          | 0.175.0 | 0.177.4   | 2026-12-12T22:11:15Z | 38 h          | native client, pre-1.0 |
| Claude Code    | 2.1.341 | 2.1.346   | 2026-12-11T18:50:09Z | 65 h          | native client          |
| Hermes         | v1.0.0  | v1.0.3    | 2026-12-12T20:35:40Z | 39 h          | native client          |

For the two native clients the time is the platform package's own publish time
(`0.177.4-darwin-arm64` at 22:11:15Z, `2.1.346-darwin-arm64` at 18:50:09Z), as
the scenario "A release publishes its packages at different times" requires.
Ages are rounded to the nearest hour. At the 11:52Z reading the newest Renovate
release was 45.34.0 (2026-12-14T10:02:04Z), inside the age; a later read at
13:24Z found 45.34.3 (13:19:33Z), also inside it. The candidate is the newest
release that had passed the age, which the table names.

npm's remaining outdated rows are named and not moved here. `skills` 1.10.1
(2026-12-04T03:29:53Z) and `re2js` 2.11.0 (2026-12-11T09:10:48Z) are each
pinned exactly by their owning dependency (`@fission-ai/openspec` 2.4.1 pins
`skills` 1.9.1, `markdownlint` 0.42.2 pins `re2js` 2.9.1), so the owner's next
release decides them; an override would be a new deliberate decision. Every
other row that carries a version is a major jump (`ora`, `commander`,
`cross-spawn` and others), which the policy keeps for deliberate admission; the
`@types/node` rows `npm outdated` lists are absent optional peers, not versions
this repository declares.

Times are read from each source's own release record: `gh release list` for
`uv`, `gh` and goreleaser, the Go module proxy through
`go list -m -json <module>@latest` and its `.info` for `bitset`, npm's time
record for `@fission-ai/openspec`, the two clients, `prettier`, `skills` and
`re2js`, `gh api` on `renovatebot/renovate`, `NousResearch/hermes-agent` and
`jdx/mise-action`, Docker Hub's tag record for the Mise image, and GitLab's
releases API for `glab`. The declared age is 24 hours.

## Goals / Non-Goals

**Goals:** every one of the nine moved rows names its latest admissible stable
release in the repository's own manifest, with the lock recording the same
version; every declared pin still behind is named with its candidate and the
reason it waits, and every Go module in the build closure is either moved or
named; the repository's checks pass on the moved tree.

**Non-Goals:** no intended user-facing behavior change, no new direct
dependency, no move of a release inside the age, no move of a deliberate
admission pin, and no move of the eight transitive Go modules that no package
in the build selects.

## Decisions

**D1 — The nine rows move; each is latest stable and past the age.** The
candidates were read from each source's release record at 11:52Z, and every age
is between 39 and 606 hours. `mise latest` reports each Mise tool at the
version in the table and no newer stable release; the Go proxy's `@latest` is
the table's version for the three declared modules and `bitset`; npm's
`version` is 2.4.1 and `tar`'s is 8.1.8.

**D2 — Four releases wait for the age to end.** `jdx/mise-action` v5.6.1
(2026-12-14T01:29:49Z), `glab` 1.139.0 (2026-12-14T03:02:15Z), `prettier`
3.10.3 (2026-12-14T03:00:08Z) and the Mise image 2026.12.8
(2026-12-14T11:51:57Z) are the newest releases of their sources and are inside
the 24-hour age. The scenario "A new release is still inside the minimum
release age" holds them: each keeps its locked version, and the table names it
with the time its age ends.

**D3 — The eight remaining transitive modules are not moved.** `go list -m -u
all` reports newer versions for `go-udiff` v0.4.2, `charmbracelet/x/errors`
v0.0.0-20261213002756-ca85e2449521, `go-md2man` v2.0.7, `go-cmp` v0.7.0,
`goldmark` v1.8.7, `x/exp` v0.0.0-20261211212107-2c960c75c82f, `x/telemetry`
v0.0.0-20261211134055-24ec0bb290ec and `check.v1`
v1.0.0-20201130134442-10cb98267c6c. No package in the build selects any of
those releases: `go list -deps ./...` reaches none of them, and `go mod why`
reaches `go-udiff` only through `bubbles/v2/help.test`. The scenario "A stable
transitive update is available" says an unused transitive update SHALL NOT
create a new pin, and the scenario "A transitive locked release advances"
requires this calculation to report the lock refresh that would take an
advanced locked release: the eight are reported here with their candidates, and
no lock refresh takes them because no owning dependency advanced.

`github.com/bits-and-blooms/bitset` was in the same list and does not stay: it
is not unused. `go mod why` reaches it through `internal/terminal` → `huh` →
`bubbletea` → `x/ansi/sixel`, and `go list -deps ./...` reports it, so the
build selects it. Its v1.30.0 was published 2026-11-19T05:29:10Z, long past the
age, and the repository already pins such an indirect above its parents'
requirement — `go-runewidth` v0.0.33 against the v0.0.31 the parents ask for.
It moves for the same reason, in this Change.

**D4 — Native resolvers move the locks.** `mise lock` writes the Mise lock,
`go get` the module graph, and `npm install --package-lock-only` the npm lock.
No lock entry is edited by hand. `mise lock`'s output named `gh@2.106.1`,
`github:goreleaser/goreleaser@2.20.5` and `uv@0.13.13` as pruned; that output
is no longer retained, and a later `mise lock --dry-run` reports "0 of 66
platform entries would change", which the lock diff agrees with: exactly three
`version =` lines are replaced, each with its `specifiers` line and the three
platforms' checksum, url and url_api entries. The `tar` override takes the highest stable release at
the age, and no advisory is cited for it here; the dependency scan reports no
known advisory against the final lock.

**D5 — Four pins past the age wait for deliberate admission.** The Renovate
image, Codex, Claude Code and Hermes are the newest releases of their sources
past the age, and `docs/governance/dependency-maintenance.md` keeps native
client proposals, images, pre-1.0 and major versions off the automatic path.
This Change names them with their candidates so the candidate calculation
reports them, as the scenario "A pinned client publishes a newer stable
release" requires, and holds them. Moving one needs its own acceptance: the
image needs a rendered pipeline and a hosted run, and a native client pin needs
the client installation and the journey that measures it. The Change
`admission-pins-2026-12-14` takes all four in its own lane.

## Verification

- `mise install --locked` succeeds on the moved tree and the Mise lock records
  the three new tool versions.
- `go mod verify` and `go build ./...` succeed, and `go mod tidy -diff` is
  empty.
- `npm ci` succeeds from the new lock.
- `mise run check` exits 0 on the head task 2.1 names, with its statement
  coverage and the dependency gate.

## Risks / Trade-offs

- `go-keyring` v0.2.9 and `bubbletea` v2.3.0 are pre-1.0 or young lines, and
  `bubbletea` is a runtime dependency of the terminal UI through `huh`. The
  repository's tests exercise it; that is coverage, not a proof that the
  rendering behavior is identical, so the Change does not claim behavior
  identity.
- The Go resolver may pull a newer transitive version than the table names when
  a module's own go.mod requires it; the lock records whatever it resolves, and
  the change names the resolved values in its commit. `charm.land/cvt v1.0.0`
  entered `go.sum` this way with `bubbletea` v2.3.0.
- OpenSpec 2.4.1 is the npm tool that validates this repository's OpenSpec
  documents; a stricter parser could refuse an existing document. The check's
  OpenSpec gate settles it, and a refusal is reported rather than worked around.
- The four deliberately held pins stay behind until their own lane admits them.
  Until then the repository's supply is current on every row the automatic path
  governs and behind on four it does not.

## Migration

The moves span four commits: `917078f13` moves the three ecosystems together,
`30cae5338` settles `go.sum`, `ea507fbe7` moves the `tar` override and
`ea2a0f10e` moves `bitset`; the review answers follow in their own commits. The
check ran on `ca27d3a4`, `ea507fbe7` and `ea2a0f10e`, each named in task 2.1.

## Review answers

Three reviews read this Change. Each round's findings are answered here.

**Round 1** covered `68a9b0caa..30cae5338` and found the scope claim false, two
held releases unnamed, a false `bitset` sentence, a duplicated CHANGELOG line,
an unticked task and a misdescribed lock diff. The proposal now names the four
deliberately held pins; the held table names `glab` and `prettier`; the
CHANGELOG duplicate is gone; task 2.1 names its head and counts; D4 states the
lock diff's shape.

**Round 2** covered the answered range and found the `tar` override behind and
unnamed, the Mise image's new release unnamed, nine modules without candidates,
tasks 1.1–1.4 unticked, a check not on the final head, an overstated lock
diff, a Renovate note read after the reading time, unrecorded installs, held
pins without an owning Change, and `skills` unmentioned. `tar` moved; the Mise
image joined the held table; the modules gained candidates; the tasks are
ticked; the Renovate note carries its read time; the owning Change is named;
`skills` is named.

**Round 3** covered the answered range and found `bitset`'s criterion false
(the build reaches it), `skills` named without its candidate and with a false
`npm outdated` claim, the wrong "newest" Renovate release at 11:52Z, installs
recorded before the moves, npm candidates missing, three count mistakes and
the behavior claim too strong. `bitset` moved to v1.30.0; `skills` and `re2js`
carry candidates with their exact-pinning owners; the Renovate note names
45.34.0 at 11:52Z; `mise install --locked` and `npm ci` are recorded on the
moved tree; the npm majors are named; the counts and the behavior claim are
corrected.
