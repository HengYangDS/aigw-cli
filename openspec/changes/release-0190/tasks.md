# Tasks: Release 0.19.0

## 1. Preparation

- [x] 1.1 `VERSION` names 0.19.0.
- [x] 1.2 `CHANGELOG.md` carries the `[0.19.0]` section for the UTC day of the preparation (2026-12-20),
      Unreleased holds no entry that section should carry, and the entries keep their meaning. The heading sits
      at line 14 below an empty `[Unreleased]` and above `[0.18.3]`; the changelog and format gates pass.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head under one host ticket; record the head, ticket, coverage and
      `dependencies:check`. `b27b55b1a`: `check=0` at 21:43:43, coverage 95.13% (24356/25602) over the 95.00%
      floor, `dependencies:check=0`; ticket `check-rel0190` queued 13:30:37Z, admitted 13:31:43Z, released
      13:43:43Z.
