## Context

`.config/mise/config.toml:72` pins `github:HengYangDS/ethos` at `0.2.0-beta.15` and
`.config/mise/mise.lock` locks its three platform archives. `ethos/runtime/CURRENT` in
the Git common-dir selects runtime `fda39382a918af5f`. ETHOS 0.2.0-beta.18 was published
2026-12-22T13:51:32Z; its release notes name the `[screen]` section, the `screen-output`
and `structured-logging` reporting obligations, and the `screen-surface` required anchor
on the design owner document.

## Goals / Non-Goals

**Goals:**

- The pin, lock and selected runtime name 0.2.0-beta.18.
- The beta.18 scan is answered: no screen gap exists, and the planned front-matter repairs
  are applied.
- The state store moves to the beta.18 schema.

**Non-Goals:**

- Changing any command output, product behavior or the release.
- Changing any other locked tool.

## Decisions

**D1 — The pin changes in place.** Only the version string in `.config/mise/config.toml`
changes; the `github:` form and `locked_verify_provenance` stay as beta.15 wrote them.
`mise lock github:HengYangDS/ethos` (or the writer's lock) rewrites the three platform
entries; no other tool entry moves.

**D2 — The beta.18 scan needs no `[screen]` declaration here.** The paradigm scan names
every tracked file whose forms write standard output or standard error. For this repository
it reports none, so `.ethos/profile.toml` keeps its current shape with no `[screen]`
section and no design owner document is added. The scan's 38 planned front-matter repairs
are applied through the product's own `ethos lane repair-paradigm --apply`.

**D3 — The runtime moves through the product's own route.** After `mise install --locked`
installs beta.18, the common-dir selection is rebound with its rollback digest recorded,
so a revert has a named preimage rather than `git revert`.

## Observed after the upgrade

The beta.18 paradigm scan (`ethos lane repair-paradigm --json`) reports no `screen-output` or
`structured-logging` gap and no design-owner gap, so `.ethos/profile.toml` gains no `[screen]`
section and no design document is added. Its 38 planned document front-matter repairs
(34 `repository_paradigm_document_relation_departed`, 4
`repository_paradigm_document_state_departed`) include the 36 that beta.15's Change deferred
(32 relation and 4 state) and two further relation departures. beta.15's Change said those
repairs were due before this repository's next ETHOS pin move, and that the move would read
ETHOS's answer first on owning the `aigw` executable through `system/surfaces.toml`. No
answer was needed for this move: beta.18's own `ethos lane repair-paradigm --apply` admitted
the 38-edit patch directly under `ETHOS_CHANGE=bind-ethos-beta-18`, so the repairs are
applied and no `system/surfaces.toml` declaration is added. The scan's 42 remaining
`report_only` obligation entries (positive-contract, decision-record-form, release-age,
pipeline-proof) stay reported-only and unapplied.

**D4 — The format ownership fixture follows beta.18's narrower OpenSpec ownership set.** beta.18
limits `official-openspec` to `openspec/config.yaml`, `openspec/specs/**` and
`openspec/changes/*/.openspec.yaml`; an active Change's `design.md` is now Prettier-owned. The
format gate's test therefore uses `openspec/specs/demo/spec.md` as the official carrier whose
asterisk emphasis Prettier must leave alone.

## Risks / Trade-offs

- A beta release can change gate behavior → `mise run check` and the full proof run on
  beta.18 before the Change lands.
