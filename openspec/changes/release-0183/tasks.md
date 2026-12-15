## 1. Preparation

- [x] 1.1 `VERSION` names 0.18.3.
- [x] 1.2 `CHANGELOG.md` carries the `[0.18.3]` section for the UTC day of the preparation (2026-12-15), Unreleased holds no entry that section should carry, and the section's `Fixed` entry states the auxiliary-model rule of `derived-values-one-owner`.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head under one host ticket: `38f690d16`, `check=0`, statement coverage 95.45% over the 95.00% floor, `dependencies:check=0` (ticket `check-check-0183b`).
