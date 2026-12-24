## 1. Preparation

- [x] 1.1 `VERSION` names 0.20.0. Evidence: `VERSION` is `0.20.0`; the changelog and format gates
      passed in the lane commit `5e1c82ed7`.
- [x] 1.2 `CHANGELOG.md` carries the `[0.20.0]` section for the UTC day of the preparation
      (2026-12-24), Unreleased holds no entry that section should carry, and the entries keep their
      meaning. The heading sits at line 14 below an empty `[Unreleased]` and above `[0.19.0]`; the
      changelog and format gates pass. Evidence: `[0.20.0] - 2026-12-24` sits at line 14 below the empty
      `[Unreleased]` and above `[0.19.0]` at line 36; `[Unreleased]` holds no entry.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head under one host ticket; record the head, ticket,
      coverage and `dependencies:check`.
      Evidence: passed on `5e1c82ed7` under ticket `check-rel0200` (queued 2026-12-24T07:16:51Z, admitted
      07:32:43Z, released 07:45:44Z, exit 0); statement coverage 95.14% (24457/25707, required > 95.12%);
      `dependencies:check` passed.
