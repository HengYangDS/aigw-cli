# Tasks: Release 0.19.0

## 1. Preparation

- [ ] 1.1 `VERSION` names 0.19.0.
- [ ] 1.2 `CHANGELOG.md` carries the `[0.19.0]` section for the UTC day of the preparation (2026-12-20),
      Unreleased holds no entry that section should carry, and the entries keep their meaning.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head under one host ticket; record the head, ticket, coverage and
      `dependencies:check`.
