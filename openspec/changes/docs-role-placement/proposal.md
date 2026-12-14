# Documentation Roles Place Every Page

## Why

Each page under `docs/` declares its role in its front matter, but the
directory does not always follow it: the product vocabulary and the team file
declare `role: reference` yet sit under `concepts/` and `guides/`; the terminal
experience declares `role: explanation` yet sits under `experience/`; and the
two how-to procedures under `operations/` are the only pages left in a
directory whose name is no role of the information model. A reader who follows
a role, or a link copied from a sibling repository, lands in the wrong place.
The accepted `repository-organization` requirement "Semantic documentation
architecture", scenario "A document has a single semantic owner", states the
obligation: a document's directory and filename identify that owner.

## What Changes

- Move `product-concepts.md` and `team-file.md` to `docs/reference/`.
- Move `terminal-experience.md` to `docs/architecture/`.
- Move `forge-operations.md` and `real-client-acceptance.md` to `docs/guides/`.
- Fold the operations index into the guides index, and remove `concepts/`,
  `experience/` and `operations/`. No new local index is added: the accepted
  scenario says file count alone does not require one, and the documentation
  root routes both reference pages directly.
- Update the documentation root's domain map, every tracked link to the moved
  pages, the glossary reader's path and the CHANGELOG in the same change.

## Capabilities

### New Capabilities

None. No new product capability is declared.

### Modified Capabilities

None. No accepted requirement or scenario changes. This Change sets
`skip_specs` because the accepted requirement above already states the
obligation it satisfies; it brings the documentation tree into conformance
with it.

## Impact

Documentation only. The released program, the projections, the checks'
subjects and the accepted specifications do not change. Archived Changes keep
the paths they cite, because historical records are not rewritten, and GitHub
serves the old documentation URLs as absent rather than as a compatibility
copy.

Out of scope: the content of the moved pages, the `governance/`, `decisions/`
and `research/` trees, and any product or tool behavior other than the
glossary reader's path.
