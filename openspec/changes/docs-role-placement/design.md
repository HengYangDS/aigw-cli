## Context

| Fact                   | Value                                                                                                                                                                                                                                                                                                               | Read (CST)                                                             |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Declared roles         | `reference`, `explanation`, `how-to`, `policy`, `decision`, `research`, `index` in front matter                                                                                                                                                                                                                     | `rg '^role:' docs`, 2026-12-14                                         |
| Accepted obligation    | `repository-organization`, "Semantic documentation architecture", scenario "A document has a single semantic owner"                                                                                                                                                                                                 | `openspec/specs/repository-organization/spec.md`, 2026-12-14           |
| Glossary reader        | `tools/ci/glossary.go`, `glossaryPath`                                                                                                                                                                                                                                                                              | the file, 2026-12-14                                                   |
| Links to moved pages   | `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `docs/README.md`, `architecture/authority-and-projection-boundary.md`, `governance/change-and-release-policy.md`, `governance/text-layout.md`, `guides/README.md`, `guides/team-rollout.md`, `reference/team-file.md`, and the path constant in `tools/ci/glossary.go` | `rg` over tracked files, then every relative link resolved, 2026-12-14 |

## Goals / Non-Goals

**Goals:** every page under `docs/` sits in the directory of the role its front
matter declares; every page stays reachable from the root map; every tracked
link and the glossary reader resolve to the moved pages.

**Non-Goals:** no page's content changes; the `governance/`, `decisions/` and
`research/` trees keep their layout; archived Changes keep the paths they cite;
no redirect or compatibility copy is created.

## Decisions

**D1 — The directory is the declared role.** The owner's documentation
decision of 2026-12-14 places a page by the role its front matter declares:
reference material under `reference/`, explanation under `architecture/`, and
how-to procedures under `guides/`; policy stays with its existing owner in
`governance/`, and decisions and research keep their registers. Five pages
move. The alternative, renaming `concepts/` and `experience/` to keep their
contents, was rejected because it would leave two directories whose names
repeat roles other directories already own.

**D2 — Every directory with two or more documents keeps one local index.** The
repository's documentation gate reports `docs_readme_missing` for a `docs/`
directory whose children number two or more, and `docs_readme_without_local_route`
for an index that has children and no local link to any of them;
`docs_readme_not_index` is the role check — an index must declare
`role: index` — and is not about links. The children are the front-matter
registry's documents plus the `.toml`/`.json` metadata files under `docs/`, not
every tracked file. So `reference/` gets an index that declares its role and
routes the pages it lists. The accepted scenario "A directory contains multiple
documents" forbids requiring an index for file count alone; it does not forbid
one that carries navigation. The first draft of this design read that scenario
as allowing no index here; the readiness proof refused it with the gap above,
which is how the gate was found. The former `operations/` index owns no semantics of its own — its two
rows are how-to pages, now in `guides/` — so they fold into `guides/README.md`,
which keeps its subject, how a team distributes and operates AIGW.

**D3 — The glossary reader follows its page.** `tools/ci/glossary.go` names the
page by one path constant; the constant moves with the page. Its tests read the
constant, so no test knows the old path literally.

**D4 — The team file moves although the relayed list named four pages.** It
declares `role: reference` and sits under `guides/`, the same defect as the
product vocabulary; one instance brings its kind.

**D5 — Archived records keep their paths.** Archived OpenSpec Changes cite the
old paths as the state of their day; rewriting them would falsify history.

## Verification

- Every relative link in the moved pages and their referrers resolves: the
  change lists every link target under `docs/` and fails on one that does not
  resolve, and checks the three root documents the same way.
- `tools/ci`'s glossary and quality tests pass with the new constant.
- The root map reaches every page under `docs/`: checked by listing the pages
  and following the links from `docs/README.md` and the group indexes.
- A pass that resolves every `](target)` under `docs/` and in `README.md`,
  `CONTRIBUTING.md` and `AGENTS.md` printed eight unresolved targets after the
  moves — four in `docs/README.md` that a first replacement had missed, and one
  each in `architecture/authority-and-projection-boundary.md`,
  `governance/text-layout.md`, `guides/team-rollout.md` and
  `reference/team-file.md` — and prints none after the fixes.
- The full check passes on `3b9fac8d8`: `check-c2` exits 0 with 95.45%
  statement coverage (22995/24090) and `dependencies:check` 0; the run is
  `build/ethos/claude-210a1fe7/check-c2.log` in the lane.

## Risks / Trade-offs

- A relative link could name an old path. Depth-based links survive the move,
  because every page stays at `docs/<group>/<page>.md`; sibling links do not,
  and two of them — the team file's link to the rollout guide and the rollout
  guide's link to the team file — were rewritten. The link-resolution pass is
  what settles it, not that argument alone.
- A link from outside the repository to an old path breaks. No such consumer is
  known, and the accepted requirement forbids redirect-only copies.

## Migration

Two commits. The first moves the pages, rewrites the indexes and updates every
link; the repository's documentation gate then refuses it because `reference/`
holds two documents and no index (`docs_readme_missing`), which the readiness
proof reports before the check can start. The second adds the index and
corrects this design, and the tree passes from there. No link is broken in
either commit — the first's links were already resolved; what it lacked was the
index. Released CHANGELOG sections keep their text, so the `[0.11.0]` section's
backticked `docs/guides/team-file.md` stays as history; it is prose, not a
resolved link.
