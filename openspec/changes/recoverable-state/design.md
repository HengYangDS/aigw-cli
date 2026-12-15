# Design

## Context

The removal `RemoveFileFollowingIfUnchanged` resolves the path with `WriteTarget`, removes the file the link names,
and removes the link left leading nowhere. `removeFileIfUnchanged` returns an absent snapshot as the postimage, so
the restore's guard accepts the absence; the restore then resolves the absent path, which is the path itself, and
writes the preimage there as a regular file. The link and the file it named are both gone, and the compensation
reports a clean restoration.

`FileSnapshot` holds existence, bytes, digest and mode. `CaptureFileSnapshot` opens the path, so it reads through a
link and never learns that the path was one. `Equal` compares those four fields.

## Goals / Non-Goals

**Goals:**

- A rollback after a removal through a link returns the path to exactly its prior state: the link, and the file it
  names with the bytes it held.
- A failed record write during a withdrawal leaves a receipt the compensation can use.

**Non-Goals:**

- Making `Equal` aware of links. The removal compares a snapshot read at the configured path with one read at the
  resolved path; a link-aware comparison would refuse every removal through a link, which is the behaviour this
  change exists to keep.
- Recovering a link that an earlier run already destroyed. The file system no longer holds its target.

## Decisions

- **Record the link target in the snapshot, read with `Lstat` and `Readlink` before the open.** The resolution has
  to survive the removal's own deletion of the link, and the snapshot is the only value that crosses from the
  removal to the restore.
- **Recreate first, then write at the recorded target rather than resolving the path again.** After the removal the
  path is absent; resolving it again returns the path, which is what produced a regular file.
- **Keep `Equal` as it is.** It answers whether the file's content changed, and both sides of the removal's
  comparison are the same file read two ways.
- **Keep the receipt, not a second record.** `applyClient` already holds the receipt when the record write fails;
  returning it with the error costs no new state, and `Registry.Apply` then compensates like any other failure.

## Risks / Trade-offs

- A preimage captured on a path that was a link and later became a regular file now restores the link instead of a
  file. The guard still compares bytes and mode, so a newer external edit is still refused; only the link identity
  follows the preimage, which is the state the rollback is meant to return to.

## Migration Plan

None. A receipt lives for the transaction that made it, so no snapshot is persisted across runs.
