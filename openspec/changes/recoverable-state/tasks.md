# Tasks

## 1. The snapshot records the link

- [x] 1.1 `platform.FileSnapshot` carries the link target, and `CaptureFileSnapshot` records it with `Lstat` and
  `Readlink` before it opens the path, including a link that leads nowhere. Done: a test captures a linked path and
  reads its target back, and a capture at a resolved path records none.

## 2. The rollback restores it

- [x] 2.1 `restoreFileAtomicIfPostimage` recreates the link at the path from the preimage before it writes, writes
  the preimage's bytes at the recorded target, and restores a link that led nowhere as a link with no file. Done:
  a test removes a file through a link, restores the preimage, and finds the link and its file back.

## 3. The receipt survives a record failure

- [x] 3.1 `applyClient` returns its receipts beside its error and `Registry.Apply` keeps a receipt that arrives with
  one. Done: a test whose record write fails finds the client's files restored.

## 4. Spec

- [x] 4.1 The `file-writes` delta states the rollback requirement and its scenarios. Done: `openspec validate
  --strict` passes for the Change.

## 5. Gates

- [ ] 5.1 `check` passes, including the full test suite and the coverage floor.
