# Proposal

## Why

The owner asked on 2026-12-27 that every governed repository delete the OpenSpec archived
Changes dated before 2026-10-01 and keep only those from 2026-10-01 onward. This repository holds
134 archived Changes dated 2026-08-01 to 2026-09-27 under `openspec/changes/archive/`.

## What Changes

- Delete the 134 archived Change directories dated 2026-08-01 to 2026-09-27 under
  `openspec/changes/archive/`.
- Keep every archived Change dated 2026-10-01 or later (235 directories).

**BREAKING**: none to the product. The removed records stay in Git history. Files outside the
archive that cite a removed archived path are left as they are unless a gate requires a change.

Out of scope: the active Changes, the specs under `openspec/specs/` and the other archived
Changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None (`skip_specs: true`). The Change removes archived records only.

## Impact

`openspec/changes/archive/` only.
