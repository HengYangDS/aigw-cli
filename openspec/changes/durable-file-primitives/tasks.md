# Tasks

## 1. Durability of a replaced, removed or restored entry

- [ ] 1.1 `internal/platform` gains one folder-flush helper, called after `os.Rename` in the replacement, after
  each `os.Remove` of an owned entry or dangling link, and after `os.Symlink` in the link restore; a failed flush
  is reported as the operation's failure naming the target path. Done: tests force the flush to fail and find the
  replacement, the removal and the restore reporting it, and find a successful replacement calling it on the
  target's folder.
- [ ] 1.2 A replacement removes `.aigw-write-*` regular files left in the target's folder by an interrupted write,
  before it creates its own temporary file, and leaves a link, a folder or any other name as it is; a removal error
  fails the write. Done: tests place a leftover staging file and foreign entries in the folder and find only the
  leftover gone after a replacement, and find a refused removal reported.

## 2. Spec

- [ ] 2.1 The `file-writes` delta states the durability requirement and the staging-recovery requirement with their
  scenarios. Done: `openspec validate --strict` passes for the Change.

## 3. Gates

- [ ] 3.1 `mise run check` passes for the lane head.
