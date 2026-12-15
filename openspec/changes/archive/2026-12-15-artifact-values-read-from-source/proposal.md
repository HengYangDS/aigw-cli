# Proposal: artifact values read from their source

## Why

The 2026-12-15 retrospective traced the day's failures to one class, four days running: a value, a file or a route
written from memory or from a command's echoed summary instead of read from its owner in the step that wrote it. Two
of that day's instances were a test whose literal lines carried `[REDACTED]` placeholders copied from summarized
output, and a Change metadata file missing `skip_specs` because it was written from memory rather than from a
sibling Change. The artifact rules in `openspec/config.yaml` state what each artifact must contain; none says where
each stated value must come from.

## What Changes

- Add one `operations.apply.guidance` item to `openspec/config.yaml`: every value an artifact, a test, a
  configuration file or a report states is read from its owner — the file, the command's output or the record — in
  the step that writes it, and names that owner; one self-read of every row against its source runs before a
  reviewer is invited.
- No breaking change. The rule is advisory text injected into `openspec instructions apply`, not a new gate.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product; it changes how agents write artifact values. Its
`.openspec.yaml` sets `skip_specs: true` for that reason.

## Impact

`openspec/config.yaml` only. No code, API, dependency or client behavior changes. `openspec instructions apply`
carries one more guidance item; the lane driver calls no `openspec instructions` command itself, so the item reaches
the agent through the `next` line each step prints.
