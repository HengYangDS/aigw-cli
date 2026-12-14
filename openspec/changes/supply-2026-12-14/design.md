## Context

| Input                           | From     | To      | Published (UTC)                | Age at 2026-12-14 11:52Z |
| ------------------------------- | -------- | ------- | ------------------------------ | ------------------------ |
| `uv`                            | 0.13.13  | 0.13.15 | 2026-12-12T10:36:16Z           | 49 h                     |
| `gh`                            | 2.106.1  | 2.107.0 | 2026-12-10T22:12:56Z           | 86 h                     |
| `github:goreleaser/goreleaser`  | 2.20.5   | 2.20.6  | 2026-12-10T12:57:24Z           | 95 h                     |
| `charm.land/bubbletea/v2`       | v2.2.0   | v2.3.0  | 2026-12-09T08:17:17Z           | 124 h                    |
| `github.com/mattn/go-runewidth` | v0.0.31  | v0.0.33 | 2026-12-11T15:38:46Z           | 68 h                     |
| `github.com/zalando/go-keyring` | v0.2.8   | v0.2.9  | 2026-12-12T12:04:35Z           | 48 h                     |
| `@fission-ai/openspec`          | 2.3.0    | 2.4.1   | 2026-12-12T21:06:54Z           | 39 h                     |
| `jdx/mise-action` (held)        | v5.6.0   | —       | v5.6.1 at 2026-12-14T01:29:49Z | 10 h                     |

Times are read from each source's own release record: `gh release list` for
`uv`, `gh` and goreleaser, the Go module proxy through
`go list -m -json <module>@latest` for the three modules, `npm view
@fission-ai/openspec time` for OpenSpec. The declared age is 24 hours.

## Goals / Non-Goals

**Goals:** every one of the seven rows names its latest stable release in the
repository's own manifest, with the lock recording the same version; the
repository's checks pass on the moved tree.

**Non-Goals:** no behavior change, no new dependency, no move of a release
inside the age, and no widening to the nine transitive Go modules that have
newer versions.

## Decisions

**D1 — The seven rows move; each is latest stable and past the age.** The
candidates were read from each source's release record at 11:52Z, and every age
is between 39 and 124 hours. `mise latest` reports each Mise tool at the
version in the table and no newer stable release; the Go proxy's `@latest` is
the table's version for all three modules; npm's `version` is 2.4.1.

**D2 — `jdx/mise-action` stays at v5.6.0.** v5.6.1 was published
2026-12-14T01:29:49Z, ten hours before this reading, and the age forbids it. It
becomes eligible at 2026-12-15T01:29:49Z; a later lane moves it then. The
scenario "A new release is still inside the minimum release age" is the one
that holds it.

**D3 — The nine transitive updates are not pinned here.** `go list -m -u all`
reports newer versions for `go-udiff`, `bitset`, `charmbracelet/x/errors`,
`go-md2man`, `go-cmp`, `goldmark`, `x/exp`, `x/telemetry` and `check.v1`. The
accepted scenario "A stable transitive update is available" says an unused
transitive update SHALL NOT create a new pin and that the owning direct
dependency and native resolver determine the closure. None becomes newly
reachable through the seven moves alone; a later lane may take them with the
owning dependency.

**D4 — Native resolvers move the locks.** `mise lock` writes the Mise lock,
`go get` the module graph, and `npm install --package-lock-only` the npm lock.
No lock entry is edited by hand.

## Verification

- `mise install --locked` succeeds and the Mise lock records the three new
  tool versions.
- `go mod verify` and `go build ./...` succeed.
- `npm ci` succeeds from the new lock.
- `mise run check` exits 0 on the final head, with its statement coverage and
  package counts.

## Risks / Trade-offs

- `go-keyring` v0.2.9 and `bubbletea` v2.3.0 are pre-1.0 or young lines; the
  repository's tests exercise both, and the check runs them.
- The Go resolver may pull a newer transitive version than the table names when
  a module's own go.mod requires it; the lock records whatever it resolves, and
  the change names the resolved values in its commit.
- OpenSpec 2.4.1 is the npm tool that validates this repository's OpenSpec
  documents; a stricter parser could refuse an existing document. The check's
  OpenSpec gate settles it, and a refusal is reported rather than worked around.

## Migration

One commit moves the three ecosystems and records the CHANGELOG entry; the
lane's check runs on that head.
