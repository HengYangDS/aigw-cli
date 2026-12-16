# Proposal

## Why

Change `writes-through-symlinks` made every removal of a file AIGW owns follow a symbolic link: the removal takes
the file the link names and then the link itself. Nothing puts either back. A preimage captured at the path holds
the target's bytes but not the fact that the path was a link, so a rollback finds the path absent, its postimage
guard passes, and `WriteTarget` on an absent path returns the path itself: the old bytes land as a regular file
where the link was. A dotfiles-managed `~/.claude/settings.json` therefore loses the file in the dotfiles
repository, loses the link, and is told that the prior state was restored.

Beside it, a client withdrawal whose record write fails returns no receipt, and the registry drops a receipt that
arrives with an error. The withdrawal already removed the client's files, and the compensation has nothing to
restore, so the run reports a failure and leaves the state half-applied until the next run heals it.

## What Changes

- A file snapshot records the target of a symbolic link at the path, when one stands there.
- A rollback that restores such a preimage recreates the link at the path, writes the file the link names, and
  restores a link that led nowhere as a link with no file. The path returns to what it was.
- A client withdrawal keeps its receipt when the record write fails, so the compensation restores the files the
  withdrawal removed.
- The comparison between a preimage and the file at the path is unchanged. A snapshot read through a link and one
  read at the resolved path still compare equal, because the removal compares them that way today.

## Capabilities

### New Capabilities

### Modified Capabilities

- `file-writes`: a rollback restores the symbolic link a removal took away, with the file it named.

## Impact

- `internal/platform/files.go`: `FileSnapshot` gains the link target and the file the links resolved to;
  `CaptureFileSnapshot` records both; the restore recreates the link and writes the recorded file, refusing newer
  state at the path and at that file; `Equal` keeps comparing existence, bytes, digest and mode.
- `internal/adapter/hermes/projection.go`: the configuration's preimage is captured at the file the plan writes, so
  a rollback restores the bytes of a linked configuration instead of refusing the link.
- `internal/adapter/record.go`, `internal/adapter/registry.go`: `applyClient` returns its receipts beside its error,
  and `Registry.Apply` keeps a receipt that arrives with one.
- Tests: a rollback after a removal through a link restores the link and its file; a rollback of a path that was a
  link leading nowhere restores the link alone; a removal still takes both; a failed record write still restores
  the client's files.
