# Adapter Ownership Receipts and Verification Truth

## Why

The review of 2026-12-17 (`ponytail` and `open-code-review`, findings g4a and g4c) found that a client's ownership
record and verification reports can state less than AIGW relies on:

- An ownership record with a missing `original` snapshot passes decoding, so a withdrawal restores zero values as
  originals: Claude Code's `model`, `apiKeyHelper` and `ANTHROPIC_*` variables and Claude Desktop's shared settings
  can be overwritten or deleted from an incomplete record.
- Claude Code's client-depth check runs the primary route without comparing the model the session reports with the
  selected one, so a session that resolves another model still passes. Synchronization's refusal and the metadata
  warning are judged on the whole output instead of on the record that carries them.
- Claude Desktop loses the presence of an originally empty `entries` array, moves an unchanged profile entry to the
  end, misses a renamed entry beside a duplicate, and silently drops unknown properties of a model entry.
- Claude Code's settings inspection decodes a non-string `model` as empty, validates an owned-settings record only on
  the path that status reports, and ignores a restored setting whose original value drifted.
- The adapter contract checks files only after a whole observation, discovery treats any executable permission bit as
  runnable, and a missing selected model makes verification reach for a zero runtime.

## What Changes

- Claude Code's settings state and Claude Desktop's ownership record require every field of their original snapshot;
  an incomplete record is refused as unreadable and a withdrawal changes no file.
- Claude Code's client-depth check compares the model the session reports with the selected upstream model on the
  primary route and with the auxiliary model on the `haiku` alias.
- Native diagnostics are classified record by record: an owned key on any record fails, and the model-metadata
  warning fails only on the record that names the selected model; a descendant key is reported by the declared key.
- Claude Desktop keeps the presence and order of profile entries, compares every property of each model entry, and
  treats a renamed entry beside a duplicate as drift.
- Claude Code's inspection reports a non-string `model` as unreadable settings, runs the owned-settings record and
  restore drift through synchronization's guard, and verification isolates a projection without a zero runtime when
  no model is selected.
- The adapter contract checks the fixture after each observation step, discovery checks execute access under the
  effective credentials, and a report keeps a bounded number of client lines in one pass.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-adapters`: incomplete ownership records are refused before any file changes; Claude Desktop keeps profile
  entries and compares every model property; Claude Desktop records the presence of `entries` for older records.
- `client-verification`: diagnostics are classified per record; a Claude Code session that reports another model
  fails verification.
- `auxiliary-models`: the Claude Code alias check fails on a model-metadata warning naming the auxiliary model.
- `client-chosen-model`: a non-string Claude Code `model` is unreadable settings, not an empty preference.
- `cli-readiness`: readiness runs synchronization's guards on Claude Code's owned-settings record and restore drift.

## Impact

Claude Code, Claude Desktop, Codex and Hermes ownership records decode under the stricter validation; a record an
earlier release wrote from a complete snapshot stays readable, and an incomplete one becomes an unreadable record
that blocks withdrawal instead of restoring wrong values. Claude Code's client-depth check gains a failure for a
session that reports another model. Claude Desktop records one new optional field, `entries_exists`, which the
previous release's non-strict reader accepts. Diagnostics, contract checks and discovery change only in the
edge cases named above.
