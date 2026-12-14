## Context

| Fact                   | Value                                                                                                                                                                                                                                                                                           | Read (CST)                                                             |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Declared roles         | `reference`, `explanation`, `how-to`, `policy`, `decision`, `research`, `index` in front matter                                                                                                                                                                                                 | `rg '^role:' docs`, 2026-12-14                                         |
| Accepted obligation    | `repository-organization`, "Semantic documentation architecture", scenario "A document has a single semantic owner"                                                                                                                                                                             | `openspec/specs/repository-organization/spec.md`, 2026-12-14           |
| Glossary reader        | `tools/ci/glossary.go`, `glossaryPath`                                                                                                                                                                                                                                                          | the file, 2026-12-14                                                   |
| Links to moved pages   | `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `docs/README.md`, `architecture/authority-and-projection-boundary.md`, `governance/change-and-release-policy.md`, `governance/text-layout.md`, `guides/team-rollout.md`, `reference/team-file.md`, and the path constant in `tools/ci/glossary.go` | `rg` over tracked files, then every relative link resolved, 2026-12-14 |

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

**D2 — Every directory with two or more pages keeps one local index.** The
repository's documentation gate reports `docs_readme_missing` for a `docs/`
directory with two or more tracked children and refuses an index that does not
link each child (`docs_readme_not_index`), so `reference/` gets an index that
routes its two pages. The accepted scenario "A directory contains multiple
documents" forbids requiring an index for file count alone; it does not forbid
one that carries navigation, and the gate is the repository's own rule. The
first draft of this design read that scenario as allowing no index here; the
readiness proof refused it with the gap above, which is how the gate was
found. The former `operations/` index owns no semantics of its own — its two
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
- The lane's full check passes on the final head.

## Risks / Trade-offs

- A link from outside the repository to an old path breaks. No such consumer is
  known, and the accepted requirement forbids redirect-only copies.
- A relative link could name an old path. Depth-based links survive the move,
  because every page stays at `docs/<group>/<page>.md`; sibling links do not,
  and two of them — the team file's link to the rollout guide and the rollout
  guide's link to the team file — were rewritten. The link-resolution pass is
  what settles it, not that argument alone.
- A link from outside the repository to an old path breaks. No such consumer is
  known, and the accepted requirement forbids redirect-only copies.

## Migration

One commit moves the pages, rewrites the indexes and updates every link, so no
intermediate commit leaves the tree with a broken link. The CHANGELOG entry
follows in the same change.
