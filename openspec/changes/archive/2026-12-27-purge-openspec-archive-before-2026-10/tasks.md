# Tasks

## 1. Delete the archive

- [x] 1.1 Remove the 134 archived Change directories dated before 2026-10-01 from
      `openspec/changes/archive/`; done when `ls openspec/changes/archive` lists only names dated
      2026-10-01 or later. (2026-12-27: deleted 134 directories dated 2026-08-01 to 2026-09-27;
      234 archived Changes dated 2026-10-01 or later remain.)
- [x] 1.2 Commit the deletion with the Change; done when the Lane format check passes.
      (2026-12-27 on commit 799058a1e: `ethos lane format --check --json` passes.)

## 2. Verification

- [x] 2.1 Check the repository; done when the check and the readiness proof pass. (2026-12-27 on
      commit 799058a1e: `mise run check` passed under host-admission ticket 83399, queued
      21:27:55, admitted 21:42:11, released 21:59:23, exit 0; the readiness proof reports
      `pass observed`.)
