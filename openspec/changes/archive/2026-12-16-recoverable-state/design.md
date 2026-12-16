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
- **Recreate the link, then write at the file the capture resolved.** After the removal the path is absent, and the
  links between it and the file may lead nowhere: a chain `path -> a.json -> b.json` loses `b.json` and leaves
  `a.json` dangling, so resolving the path again fails and the preimage's bytes would be lost. The snapshot records
  the resolved file (`LinkFile`) at capture, the one moment the chain still leads to it, and the rollback writes
  there. When the capture could not record that file, which happens only if the resolution raced the removal, the
  rollback falls back to resolving the link's own text: one step still restores, and a chain ends in a refusal
  rather than a wrong write.
- **Refuse newer state at every step of the rollback.** A link at the path that names something other than the
  preimage's target, a regular file where the preimage had a link, and bytes at the resolved file that match neither
  the preimage nor the removal's postimage are all reported as newer external state and left as they are. A link
  between the path and the file that someone re-points after the removal cannot be seen before the write, so the
  rollback resolves the path again afterwards and reports that it no longer leads to the recorded file.
- **Keep `Equal` as it is, and say what it ignores.** It answers whether the file's content changed, and both
  sides of the removal's comparison are the same file read two ways, so it compares existence, bytes, digest and
  mode and leaves `LinkTarget` and `LinkFile` out.
- **Keep the receipt, not a second record.** `applyClient` already holds the receipt when the record write fails;
  returning it with the error costs no new state, and `Registry.Apply` then compensates like any other failure.

## Risks / Trade-offs

- A path that held a regular file when the rollback runs, after the preimage recorded a link there, is refused as
  newer state; the rollback reports it rather than turn the file back into a link.
- Restoring a preimage whose link already led nowhere puts that link back as it was, and the next write at the path
  is then refused until the link points at a file. This is the state the preimage recorded, not a regression of the
  rollback, and AIGW reports the refusal when the write happens.
- An external edit to the file the link names, made after the removal, keeps its bytes: the rollback refuses to
  overwrite them and reports the refusal.
- A link between the path and the file that someone re-points after the removal is found only after the recorded
  file is written; the rollback reports that the path no longer leads to it, and the bytes stay at the file the
  capture recorded.

## Migration Plan

None. A receipt lives for the transaction that made it, so no snapshot is persisted across runs.
