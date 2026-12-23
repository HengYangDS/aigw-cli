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
- `[screen].modules` declares the tracked files that write screen output.
- The state store moves to the beta.18 schema.

**Non-Goals:**

- Changing any command output, product behavior or the release.
- Changing any other locked tool.

## Decisions

**D1 — The pin changes in place.** Only the version string in `.config/mise/config.toml`
changes; the `github:` form and `locked_verify_provenance` stay as beta.15 wrote them.
`mise lock github:HengYangDS/ethos` (or the writer's lock) rewrites the three platform
entries; no other tool entry moves.

**D2 — The screen declaration follows the beta.18 scan.** The paradigm scan names every
tracked file whose forms write standard output or standard error. The declaration lists
the presentation modules that own those writes, not every file that prints. The design
owner document carries the `screen-surface` anchor.

**D3 — The runtime moves through the product's own route.** After `mise install --locked`
installs beta.18, the common-dir selection is rebound with its rollback digest recorded,
so a revert has a named preimage rather than `git revert`.

## Observed after the upgrade

The beta.18 paradigm scan (`ethos lane repair-paradigm --json`) reports no `screen-output` or
`structured-logging` gap and no design-owner gap, so `.ethos/profile.toml` gains no `[screen]`
section and no design document is added. It still plans the 38 document front-matter repairs
that beta.15's Change deferred (relations and research state that left the paradigm), as
reported-only obligations; they stay unapplied, as in that Change.

**D4 — The format ownership fixture follows beta.18's narrower OpenSpec ownership set.** beta.18
limits `official-openspec` to `openspec/config.yaml`, `openspec/specs/**` and
`openspec/changes/*/.openspec.yaml`; an active Change's `design.md` is now Prettier-owned. The
format gate's test therefore uses `openspec/specs/demo/spec.md` as the official carrier whose
asterisk emphasis Prettier must leave alone.

## Risks / Trade-offs

- The `[screen]` section is invalid on beta.15, so the declaration lands only after
  beta.18 is installed and selected.
- A beta release can change gate behavior → `mise run check` and the full proof run on
  beta.18 before the Change lands.
