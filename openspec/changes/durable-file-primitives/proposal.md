# Durable File Writes

## Why

The platform helpers that replace, remove and restore every file AIGW owns write the new contents through a
temporary file that is flushed before the rename, but nothing flushes the folder that holds the entry after the
rename, the removal or the restored link. A power loss can therefore leave the old entry, a missing entry or a
missing link that the command already reported as done. The credential store's own file backend already flushes
its folder after every rename and removal; the shared platform helpers that every other owned file goes through
do not.

The same helpers name their temporary file `.aigw-write-*` and delete it only when the write returns an error. A
process that dies between creating the file and renaming it leaves that file in the user's client folder for good.
The credential store clears its own staging files before its next transaction; the platform helpers have no such
recovery.

## What Changes

- After a replacement, a removal or a restored symbolic link, the platform helpers flush the folder that holds the
  path to storage before they report the operation as done, and report a flush that fails as the operation's
  failure.
- Before a replacement creates its temporary file, the platform helpers remove the `.aigw-write-*` regular files
  that an interrupted earlier write left in the same folder, and leave every other entry as it is.
- The credential store's Token files keep their own folder-scoped implementation, because they operate through an
  `os.Root` that confines every path to the Token folder.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The `file-writes` capability gains two added requirements for durability and staging recovery; no accepted
requirement changes.

## Impact

- `internal/platform/files.go`: the replacement, removal, dangling-link removal and link restore flush the parent
  folder; a replacement clears leftover `.aigw-write-*` regular files in its folder first. Every caller of
  `WriteFileAtomic*`, `RemoveFile*`, `RestoreFileAtomicIfPostimage` and `WriteFileAtomicIfUnchanged` —
  the configuration store, client projections and records, and the installed program — gains the durability
  without a caller change.
- Tests force a failed folder flush and find the write, the removal and the restore reporting it, and find a
  leftover staging file cleared by the next write while foreign entries stay.
- Out of scope: the durability of the folder creation itself (`MkdirAll`), the credential store's own file
  transaction, and client projection removals on a resolved path that `file-writes` already excludes.
