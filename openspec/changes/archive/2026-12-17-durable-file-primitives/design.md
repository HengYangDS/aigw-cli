# Design

## Context

`writeFileAtomic` in `internal/platform/files.go` creates `.aigw-write-*` in the target's folder, writes it, sets
its mode, flushes the file with `orderedSync` (an `F_BARRIERFSYNC` on darwin, `Sync` elsewhere) and renames it over
the target. It returns right after `os.Rename`. `removeFileIfUnchanged`, `removeDanglingLink` and `restoreLink`
call `os.Remove` or `os.Symlink` and return. A directory entry that is not flushed can be lost by a power failure
while the renamed file's bytes are durable, so the target can revert to its preimage or disappear after a
successful return.

The credential store's `replaceSecureFile` and `deleteSecureFile` call `syncRoot` after the rename or removal, and
`recoverCredentialStaging` removes `.token-*` staging files at the start of every transaction. They work through
an `os.Root` bound to the Token folder.

## Goals / Non-Goals

**Goals:**

- A platform replacement, removal, dangling-link removal or restored link is durable before the helper returns.
- A failed folder flush is reported as the operation's failure.
- A `.aigw-write-*` regular file left by an interrupted write is cleared by the next replacement in that folder.

**Non-Goals:**

- Changing the credential store's `os.Root`-confined transaction. Its confinement depends on resolving no path by
  name outside the root; the platform helper takes a path.
- Flushing the creation of a parent folder made with `os.MkdirAll`.
- Removing anything in the folder other than a regular file whose name starts with `.aigw-write-`.

## Decisions

- **One folder-flush helper, called after every directory entry change.** `syncDirectory(dir string) error` opens
  the folder read-only and calls `Sync`, which is `F_FULLFSYNC` on darwin; the secret store's `syncRoot` does the
  same through `os.Root`. The file's own flush is an ordered barrier because a barrier is enough before the rename;
  the folder flush follows the rename, so the entry itself has to reach the disk. A package variable seam
  (`syncDirectory` assigned in a test) forces its failure, the way `fcntl` is a seam for the darwin barrier test.
- **Flush the folder of the path that was changed, not of the resolved file.** `writeFileAtomic` renames inside
  `filepath.Dir(path)`; removals and link creation change the entry at the path the caller gave. When the path is a
  symbolic link the caller already resolved the target (`WriteTarget`) before calling the helper, so the entry that
  changes is in the folder of the `path` the helper received.
- **A flush failure is returned after the change is visible.** The file or entry already changed; the helper names
  the target and reports the flush's error, so the caller's compensation runs as it does for a failed removal in
  the credential store. It does not try to undo the change: the helper holds no preimage beyond the guarded
  callers, and a flush failure is a storage failure that a second write cannot repair.
- **Staging recovery runs inside the replacement, after `MkdirAll` and before `CreateTemp`.** It lists the target's
  folder, removes each entry whose name starts with `.aigw-write-` and is a regular file by `Lstat` (a link or a
  folder with that name is foreign and stays); the replacement's own flush after the rename makes that removal
  durable when the write finishes. A removal error fails the write, as `recoverCredentialStaging` fails the
  credential transaction. Every command that writes an owned
  file holds the configuration lock, so no other AIGW process has a live staging file there; a crash is the case
  this recovers.

## Risks / Trade-offs

- On darwin every replacement, removal and restore adds one `F_FULLFSYNC` of the folder, about 240 such calls per
  second on a host (measured 2026-11-29 for the file barrier). A command that writes many files pays one folder
  flush for each; that is the cost of the durability the credential store already pays with `syncRoot`.
- A failed folder flush leaves the replacement, removal or restored link in place and reports the failure. Callers
  that compensate on error, such as the guarded transaction paths, undo their own change; callers without
  compensation, such as a projection write, report the failure and the next run observes the new state.
- A folder that cannot be opened or flushed fails the write where the same write succeeded before. The folder is
  the one AIGW just created the temporary file in, so it is normally readable.
- Staging recovery removes any regular file named `.aigw-write-*` in the target's folder, including one a person
  created by hand with that name. The prefix is reserved for AIGW's temporary files; a link or a folder of that
  name is left as it is.

## Migration Plan

None. The folder flush and the staging recovery act within one run and keep no persisted state.
