# Tasks

## 1. The snapshot records the link

- [x] 1.1 `platform.FileSnapshot` carries the link target, and `CaptureFileSnapshot` records it with `Lstat` and
  `Readlink` before it opens the path, including a link that leads nowhere, and records the file the links end in
  while they still lead to it. Done: a test captures a linked path and reads its target and resolved file back, and
  a capture at a resolved path records no link.

## 2. The rollback restores it

- [x] 2.1 `restoreFileAtomicIfPostimage` recreates the link at the path from the preimage before it writes, writes
  the preimage's bytes at the resolved file it recorded, and restores a link that led nowhere as a link with no file.
  Done: a test removes a file through a link, restores the preimage, and finds the link and its file back.
- [x] 2.2 A rollback refuses newer external state: a foreign link at the path, a regular file there, and bytes at
  the resolved file that match neither preimage nor postimage, and the refusal comes before the link is made.
  Done: three tests remove through a link, put each state in place, and find the rollback reporting the refusal
  with that state untouched; a further test restores a chain of links and a relative link with their own texts,
  and one restores a snapshot that resolved no file by the link's own text.
- [x] 2.3 Hermes captures its configuration preimage at the file the plan writes, not at the configured path, so a
  rollback of a linked configuration restores the bytes instead of refusing the link. Done: a test plans and rolls
  back a write through a link and finds the user's bytes back with the link intact.

## 3. The receipt survives a record failure

- [x] 3.1 `applyClient` returns its receipts beside its error and `Registry.Apply` keeps a receipt that arrives with
  one. Done: a test withdraws and records one client whose record write fails, finds its withdrawal receipt kept,
  and the test fails when the receipts are dropped again.

## 4. Spec

- [x] 4.1 The `file-writes` delta states the rollback requirement and its scenarios. Done: `openspec validate
  --strict` passes for the Change.

## 5. Gates

- [x] 5.1 `check` passes, including the full test suite and the coverage floor. Done: `check` at 4c7911f5e,
  statement coverage 95.40% (23067/24178), above the 95.00% floor; the commits after it change this file alone.

## 6. Review

- [x] 6.1 An independent reviewer that did not write the change reads the whole range before the archive. Done:
  three reads over `644d44d3..17bf5486`, `644d44d3..065678d1` and `644d44d3..bba25f646` found the chain-of-links
  data loss, a test green before its fix, a missing guard at the recorded file, an adopted foreign link, refusals
  after the link was recreated, the Hermes capture/restore mismatch, the stale checkpoint scenario and the
  retargeted chain; each is answered in the code or in `design.md`'s Risks, and the archive's receipt covers the
  range that includes this file.
