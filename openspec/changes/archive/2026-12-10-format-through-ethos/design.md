# Design

## Context

See proposal.md — Why. ETHOS's shipped format ownership
(`.config/checks/format-selection/policy.toml` in the installed runtime) assigns every
path one format owner: Prettier for Markdown, JSON and YAML, Taplo for TOML, OpenSpec
for `openspec/config.yaml`, `openspec/specs/**` and each active Change, the package
manager for its lock files. Its declared format command is
`ethos lane format --apply --authorize --expect-head <current-head>` and its check is
`ethos lane format --check`. It reads this repository's
`.config/checks/prettier/prettier.toml` and `.config/checks/taplo/taplo.toml` as native
increments.

Measured on 2026-12-10 at `2f930ece0`:

- `ethos lane format --check` passed on 75 files, read-only, in 21–22 s at about one
  core, both in this lane and in a fresh clone with no ETHOS state; the clone's `.git`
  and worktree were unchanged afterwards.
- The repository's Prettier inventory held 84 files. The 31 not in ETHOS's selection
  were 27 official OpenSpec Markdown files, `openspec/config.yaml`, one Change's
  `.openspec.yaml`, `package-lock.json` and `.config/checks/renovate/renovate.json5`.
- In a temporary repository, `ethos lane format --check` refused `*emphasized*` in
  `doc.md` as drift and left the same text in `openspec/changes/demo/design.md`
  unflagged, writing nothing.

## Goals / Non-Goals

**Goals:**

- One format owner for every path, read the same way by `mise run check`, `mise run
  fix`, hosted CI and the full proof.
- Remove the repository's own formatter adapter and its scope file.

**Non-Goals:**

- No change to Markdown lint, spelling, links, CUE formatting or the CI projection
  check; CUE files are outside ETHOS's selection here and keep `cue fmt --check`.
- No change to the Prettier or Taplo options themselves.

## Decisions

**The gates call ETHOS rather than read its policy.** The `format` gate runs
`ethos lane format --check` from the repository root. Reimplementing the ownership in
`tools/ci` would recreate the second authority this Change removes.

**Hosted CI runs the same check.** Local proof and hosted verification are independent
and neither replaces the other (owner, 2026-12-10). `http:ethos` joins
`toolchainTools.portableQuality` in `.config/ci/pipeline.cue`, the one list every
quality-running job enables, and the CI files are projected again from it. GitHub's
`mise-action` cache (`cache: true`) and GitLab's job cache, whose key files are
`.config/mise/config.toml` and `.config/mise/mise.lock`, hold the download after a
first run.

**`mise run fix` names the current head itself.** The task runs
`ethos lane format --apply --authorize --expect-head "$(git rev-parse HEAD)"`, so the
head is read in the same command that applies, never typed.

**Taplo keeps lint, ETHOS keeps format.** `check-toml` drops `taplo format --check`;
`taplo lint` stays because ETHOS's format ownership does not lint TOML.

**`.config/checks/prettier/prettier.toml` stays.** ETHOS reads it as the repository's
Prettier increment; only `prettierignore`, which only `format.mjs` read, is removed.

**One focused regression, on the check.** A Go test runs the real
`ethos lane format --check` on a temporary repository: authored Markdown with asterisk
emphasis is refused without mutation, and the same text in an active Change's design is
accepted. `--apply` needs ETHOS write admission and refuses outside a lane
(`root_binding_mismatch`, `protected_lane_prewrite_blocked`, measured 2026-12-10), so
the rewrite journey belongs to ETHOS's own ownership and this repository tests the
check. The Node text test keeps its assertion that this repository's Markdown lint
accepts canonical output, computing it from the same Prettier options file ETHOS reads.

**The Mise lock keeps Taplo's layout check.** ETHOS's format ownership gives `.lock`
files to the package manager and does not format `.config/mise/mise.lock`, measured on a
temporary repository where a compacted lock was reported by no owner. The `toml` gate
therefore keeps `taplo format --check` for that one file, which is the check the
repository had, while authored TOML moves to the `format` gate.

## Risks / Trade-offs

- `renovate.json5` loses its format check: ETHOS's format ownership names no owner for
  `.json5`, although its paradigm declares that file as Renovate's carrier. Its bytes
  are canonical today; until ETHOS adds the extension, a hand edit there is unchecked.
  The gap is reported to ETHOS's owner.
- Each CI job with the portable quality tools downloads 278–390 MB once per cache key →
  the caches above hold it; a Mise lock change refreshes it once.
- `ethos lane format --apply` needs ETHOS write admission, so `mise run fix` works in an
  admitted lane, not in an arbitrary checkout → the check needs no admission, and
  editing happens in a lane.

## Migration Plan

1. Land the gates, task, CI projection, tests and documents together.
2. The first CI run on each runner fills the cache; later runs reuse it.
