# Fast Format Gates And The Product Executable

## Why

A lane runs the gates the quality graph marks fast (`go run ./tools/ci fast`) before each commit and before it
queues a host check. On 2026-12-16 and again on 2026-12-20 a lane passed those gates and then failed
`ethos lane format --check` inside the check ticket: the `format` gate is not marked fast, so a table alignment
Prettier fixes in seconds waited in the host queue first. `cue-format` is in the same position for CUE edits.

`mise run fix` is the repository's repair for that drift: it fills the release age and runs
`ethos lane format --apply`. While another Change is active it refuses with `openspec_active_change_ambiguous`,
naming both Changes; and when the format patch touches a Markdown document whose console examples run `aigw`, it
refuses with `product_reference_not_admitted_at_baseline:executable:aigw`, because no declaration in the
repository admits the product's own executable. The first gap clears when the Change is selected through
`ETHOS_CHANGE`, which the repository's contributor guidance does not say; the second needs a declaration.

## What Changes

- Mark the `format` and `cue-format` gates fast in `tools/ci/quality.go`, so `go run ./tools/ci fast` runs them in
  the graph's order beside the other fast gates.
- Declare the product executable `aigw` as natively owned in `system/surfaces.toml` and classify that file in the
  architecture carrier policy.
- State in `CONTRIBUTING.md` that `mise run fix` needs `ETHOS_CHANGE=<change>` while more than one Change is
  active.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None; the existing `product-quality` requirement speaks of the marked gates without naming them, and its text
stays true. The Change records the new marks in its design.

## Impact

`tools/ci/quality.go`, `system/surfaces.toml`, `.config/checks/architecture/policy.toml`, `CONTRIBUTING.md` and
the quality tests. The `format` gate now runs on every commit and before every queued check; it reads the
working tree through `ethos lane format --check` and changes nothing. No product behavior changes, so there is no
changelog entry.
