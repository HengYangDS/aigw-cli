# Design

## Context

`internal/platform/files.go` holds the one write path for every file AIGW owns outside the credential Token
folder: `WriteFileAtomicIfUnchanged` and `WriteFileAtomicExactModeIfUnchanged` (guarded replacement),
`RemoveFileFollowingIfUnchanged` and `RemoveFileIfUnchanged` (removal), `RestoreFileAtomicIfPostimage` (rollback),
and the unguarded `WriteFileAtomic` and `WriteFileAtomicExactMode` they share. Every multi-file operation — the
configuration store (`store.Commit`, `store.SaveVerifiedCheckpoint`), the Claude Code settings projection, the
Claude Desktop configuration library, the Codex reconciliation and record, the Hermes projection and record, and
the credential reader entrypoint — compensates a failure by restoring each file it wrote from the snapshot the
helper returned (`platform.Restore` / `RestoreFileAtomicIfPostimage`).

The folder flush added by `durable-file-primitives` runs after the mutation reached disk. When it fails, the
guarded helper returns the zero snapshot with the error, so the caller records the preimage as the postimage.
Its compensation then compares the path with the wrong snapshot: it either refuses (`postimage changed`) while
AIGW's own new bytes stay installed, or, where the preimage equals the path's state, restores over a state it
did not write. The credential store's own `os.Root` transaction already returns the postimage it installed
(`writeSecureFile` returns `(postimage, true, err)` when `syncRoot` fails after the rename); the shared platform
helpers do not.

Beside that contract gap:

- `writeFileAtomic` calls `clearStagingFiles`, which removes every `.aigw-write-*` regular file in the target
  folder before creating its own temporary file. Two AIGW processes writing files in one folder delete each
  other's temporary file; a replacement only needs to own its own temporary file, whose removal the deferred
  cleanup already does on failure.
- `FileSnapshot.Equal` compares `Exists`, `SHA256`, `Mode` and `Data` and ignores `LinkTarget` and `LinkFile`.
  `Equal` guards the preimage of a write and the postimage of a rollback, so a symbolic link standing where the
  snapshot recorded a regular file (with equal bytes) compares equal: a rollback would replace the link, and a
  guarded write at a link path would accept a link repointed to another file holding equal bytes.
- `RemoveFileFollowingIfUnchanged` removes any dangling link before comparing the preimage (`danglingAt`), so a
  link another writer left after preparation is removed silently; and when it removes the file a link names and
  then the dangling link, a failure of the second removal or of the flush returns a zero snapshot even when the
  target removal had already committed.
- `writeFileAtomicIfUnchanged` compares the preimage at the path the caller passes and then writes the same
  path; callers resolve the link first with `WriteTarget`, so the guard compares the file the link names and
  never notices that the link at the operator's path changed between capture and write.
- `CanonicalPath` calls `filepath.Clean` before `EvalSymlinks`, so `link/../name` drops `link/..` lexically to
  the folder that holds the link instead of resolving `link` first, as the operating system does.
- Smaller defects in the same package: `WriteTarget` returns any `Lstat` error as "path itself", including a
  permission error; `RefuseBlockedFile` uses `Lstat`, so a dangling link is not refused; `culpritOn` classifies
  a symlink ancestor that is not a folder as a dangling link even when `Stat` failed for another reason, and
  `ClassifyPath` derives `toFile` from `exists` rather than the resolved state; `configurationLink` joins a
  relative link target to the unresolved folder that holds the link; `ConfigPathFor` and `DataDirFor` accept a
  relative `XDG_CONFIG_HOME` / `XDG_DATA_HOME`; `homeTarget` reports a path on another volume as unknown.

The macOS Keychain replacement (`aigwReplaceKeychainItem`) proves that the retained item is readable by running
a second query for the slot (`aigwQueryKeychainItem` over the whole search list) and then modifies the retained
`item` reference. The query can find the item another writer installed after the lookup; the retained item is
then modified with a stale reference, which macOS refuses with `errSecInvalidRecord` (already retried by
`slotChanged`). The check reads a different item than the one it authorizes. Reading the retained item's own
content (`SecKeychainItemCopyContent`) checks the item that will be modified, with no second item resolution.

## Goals / Non-Goals

**Goals:**

- A guarded replacement, removal or link restore that reached disk and then failed to flush its folder reports
  the postimage the path now holds with an error marked committed, and every compensating caller adds that file
  to its rollback list before restoring.
- A replacement removes only its own temporary file.
- `FileSnapshot.Equal` includes the link identity at the path; content-only comparison has one helper.
- A guarded removal and a rollback compare the full snapshot, link included, and a dangling link is removed only
  when the preimage recorded it.
- A guarded write compares the preimage at the path it was given, follows the link only after that comparison,
  and path admission resolves links before it removes `..`.
- The smaller platform defects and the Keychain check are fixed at their owners.

**Non-Goals:**

- The credential store's `os.Root`-confined Token file transaction (`internal/secret/file_transaction.go`),
  which already returns its committed postimage and confines every path to the Token folder.
- A cross-process compare-and-swap: the guard remains best effort between the capture and the rename, as the
  `WriteFileAtomicIfUnchanged` comment states.
- The deferred medium findings, each with its reason and owner, listed under Deferred below.

## Decisions

### One committed marker and one postimage rule

Owner: `internal/platform/files.go`, `internal/platform/failure.go`.

`ErrCommitted` is an exported sentinel. `committedError{err}` wraps the flush failure: `Error()` and `Unwrap()`
return the inner error unchanged, and `Is(ErrCommitted)` is true. It is set at the four places where a mutation
reached disk and only the following `flushFolder` failed: after `os.Rename` in `commitTemporaryFile`, after
`os.Remove` in `removeFileIfUnchanged` and in `removeDanglingLink`, after `os.Symlink` in `restoreLink`. Setting
it at the lowest mutation point makes every helper — guarded and unguarded, including `WriteFileAtomic` and
`RestoreFileAtomicIfPostimage` — carry the marker, and the error text and chain are unchanged. Callers test
`errors.Is(err, platform.ErrCommitted)`.

`writeFileAtomicIfUnchanged` computes the postimage before it writes: `mode` is `defaultMode`, or
`expected.Mode` when the mode is preserved and the preimage existed. When `write` fails with `ErrCommitted`, it
returns that postimage with `fileError(path, false, err)`; when `write` fails otherwise, it returns the zero
snapshot with the error, because nothing reached disk. On success it returns the same postimage. The postimage
copies `LinkTarget` and `LinkFile` from the snapshot captured at the path as given, so `Equal` holds against a
later capture of the same path.

For a removal, the postimage of a committed removal is the zero snapshot (the file is absent), which is what
`removeFileIfUnchanged` returns with the marked error. For a removal through a link that removes the file and
then removes the link left leading nowhere, the postimage is the zero snapshot when both removals committed, and
the snapshot of the dangling link (`LinkTarget` of the preimage, no bytes) when the file removal committed and
the link removal did not. `removeFileIfUnchanged` returns the zero snapshot with its marked error, and
`RemoveFileFollowingIfUnchanged` combines it with the link removal's outcome.

Alternative considered: have `WriteFileAtomic` return a snapshot of what it wrote. Rejected because the
unguarded signature is shared with restores and projections that do not track postimages, and the guarded wrapper
already knows the data and the mode.

### The guarded write takes the path as given

Owner: `internal/platform/files.go`.

`writeFileAtomicIfUnchanged(path, expected, data, defaultMode, preserveExistingMode, write)`:

1. Capture the snapshot at `path` as given; on error return the zero snapshot and `fileError(path, false, err)`.
2. If `!current.Equal(expected)`, refuse with `Changed: true` ("preimage changed for %s; refusing to overwrite
   newer state"). With `Equal` comparing the link identity, a link repointed since preparation, or a link
   replaced by a regular file (or the reverse), is refused here.
3. Resolve `target, err := WriteTarget(path)`; on error return the zero snapshot and `fileError(path, false, err)`.
4. When `path` was a link, a target other than the preimage's `LinkFile` refuses with `Changed: true`, because
   the link changed between the capture and the resolution.
5. Write `target`; on a committed error return the postimage and the marked error, otherwise the zero snapshot
   and the error.
6. Return the postimage (link identity copied from `current`) and nil.

Callers therefore pass the path the operator configured rather than a `WriteTarget`-resolved one: `store.Commit`
and `store.SaveVerifiedCheckpoint` pass `s.path`, `s.backupPath()`, `s.verifiedPath()`; the Claude settings
projection passes `change.path`, `change.keysPath`, `change.statePath`; Claude Desktop passes `change.path`; the
Hermes projection passes `change.path`; the entrypoint passes its target. Codex keeps its resolved `TargetRef`
path because it plans and compares files by that canonical path; its snapshot is captured at the same path, so
the guard is consistent there.

`claude.writeFollowing` and the Claude Desktop `Apply` keep one `WriteTarget` call only to report a blocked link
as `adapter.TargetError` with the operator's path; they then call the guarded writer at the path as given.

### Equality: link identity in `Equal`, bytes in `sameContent`

Owner: `internal/platform/files.go`.

`Equal` compares `Exists`, `SHA256`, `Mode`, `Data`, `LinkTarget` and `LinkFile`. Every guard that compares two
snapshots of the same path — the preimage of a guarded write or removal, the postimage of a rollback,
`store.Snapshot.equal`, the Claude Desktop plan's before/after comparison, the Codex desired-state comparison,
the entrypoint's binary comparison — gets the link identity as part of the state.

Three places compare a snapshot of a link path with the file the link names, which has no link identity: the
check at the target of `RemoveFileFollowingIfUnchanged`, `writeLinkFile`'s check of the file at the recorded
`LinkFile`, and the check that a restored link still leads to the file written. They use the unexported
`sameContent(left, right)` (`Exists`, `SHA256`, `Mode`, `Data`).

`CaptureFileSnapshot` already records `LinkTarget` and `LinkFile`; `NewFileSnapshot` leaves them empty for a
path that was not a link. The Claude Desktop `snapshot` helper copies the preimage's link identity into the
postimage it builds.

### Removal through a link applies the guard to the path as given

Owner: `internal/platform/files.go`.

`RemoveFileFollowingIfUnchanged(path, expected)`:

1. Capture `current` at `path`. If capture fails, return the zero snapshot and `fileError(path, false, err)`.
2. If `!current.Equal(expected)`, refuse with `Changed: true`. This replaces `danglingAt`: a dangling link that
   the preimage did not record is newer state and is refused, and a dangling link that the preimage recorded is
   removed.
3. If `!current.Exists`:
   - If `current.LinkTarget == ""`, the path is already absent: return the zero snapshot and nil.
   - Otherwise `err := removeDanglingLink(path)`. On a committed error return the zero snapshot with
     `fileError(path, false, err)`; on another error return `current` with it; on success return the zero
     snapshot and nil.
4. `target, err := WriteTarget(path)`; on error return `current` and `fileError(path, false, err)`.
5. When `path` was a link, a target other than `current.LinkFile` refuses with `Changed: true`.
6. Capture `atTarget` at `target`; if capture fails or `!atTarget.sameContent(current)`, refuse with
   `Changed: true` (the file the link names changed since the snapshot).
7. `os.Remove(target)`; on error return `current` and `fileError(path, false, err)`.
8. `flushErr := flushFolder(target)`, marked committed when non-nil. When `current.LinkTarget != ""`,
   `linkErr := removeDanglingLink(path)`. When the target removal committed and the link removal failed without
   committing, the postimage is the dangling link (`Exists: false, LinkTarget: current.LinkTarget`). Otherwise
   the postimage is the zero snapshot.
9. Return the postimage and `fileError(path, false, errors.Join(flushErr, linkErr))`.

`removeFileIfUnchanged` (the as-given removal) keeps its guard and returns the zero snapshot with a marked error
when the flush fails after the removal.

### Rollback and link restore

Owner: `internal/platform/files.go`.

`RestoreFileAtomicIfPostimage` compares `current.Equal(postimage)` including link identity. A postimage that
recorded a regular file (no link) refuses a link at the path with `Changed: true`, and a postimage that recorded
a link refuses a different link or a regular file. The non-link preimage removal path marks a failed folder flush
as committed, and the dangling link removal uses `removeDanglingLink`'s marked error. `restoreLink` and
`writeLinkFile` compare content at the recorded `LinkFile` with `sameContent`.

### A replacement removes only its own temporary file

Owner: `internal/platform/files.go`.

`clearStagingFiles`, the `removeStagingFile` seam and the call before `os.CreateTemp` are deleted. The deferred
cleanup in `writeFileAtomic` already removes `tmpName` when the write returns an error, and the existing test
that forces a failed write finds only its own temporary file gone. `stagingPrefix` stays as the prefix
`os.CreateTemp` uses.

### Path admission: resolve links before removing `..`

Owner: `internal/platform/identity.go`.

`CanonicalPath` no longer cleans the input before resolving links: it makes the path absolute by joining the
working directory and the path as given when it is relative, then climbs with a non-cleaning parent/name split
that strips trailing separators except at a root. When `resolveLinks` succeeds, the missing segments appended
back are joined with `filepath.Join` and the result is cleaned; when it fails, the climb uses the same split so
that `link/..` is resolved by the operating system with `link` expanded. `WriteTarget` keeps `Lstat`: a missing
path returns `path, nil`; any other error is classified with `ClassifyPath(path, FileExpected, err)` and returned
unless the classification is absent.

### Classified blocked paths and link fixes

Owner: `internal/platform/classify.go`, `internal/platform/fix.go`.

The cases of `culpritOn` and how they are classified after the change (listed before the decision):

- File path whose entry is a symlink: `Stat(path)` succeeds → `PathOther` (not blocked); fails with
  `fs.ErrNotExist` or `ENOTDIR` → `PathDanglingLink`; fails with permission → `PathPermission` (the failure's
  own condition, so a link whose target is unreadable is not called broken); any other error → `PathOther`.
- Folder path whose own entry or ancestor is a symlink: `Stat` succeeds and is a folder → continue to its parent;
  succeeds and is not a folder → `PathDanglingLink` with `toFile` (a link to a regular file is not a folder);
  fails with `fs.ErrNotExist` or `ENOTDIR` → `PathDanglingLink`; fails with permission → `PathPermission`; other →
  `PathOther`.
- Ancestor that is a regular file → `PathFileInTheWay` (unchanged).
- Ancestor that is a folder → `PathOther` (unchanged).
- `RefuseBlockedFile` uses `os.Stat(path)`: a regular file or a link that resolves is not refused; a dangling
  link or a file in the way is refused with its classification.

`ClassifyPath`'s `toFile` for a dangling link at a file path is set from `Stat(culprit)` succeeding (a link to a
regular file is "a file in the way", not "broken"), which `culpritOn` now reports directly.

`configurationLink` resolves the folder that holds the link with `CanonicalPath(filepath.Dir(failure.Culprit))`
before joining a relative destination; when that folder cannot be resolved the destination is not named.

### Paths and home

Owner: `internal/platform/paths.go`, `internal/platform/home.go`.

`ConfigPathFor` and `DataDirFor` ignore a relative `XDG_CONFIG_HOME` / `XDG_DATA_HOME` and fall back to the
`HOME`-based directory, as the XDG Base Directory specification requires. `homeTarget` reports a path on a
volume other than home's (`filepath.Rel` fails between two absolute paths on Windows) as outside home
(`outside: true`), since it cannot lie under home; a relative or invalid home stays unknown.

### Callers: append the committed file before compensating

Owner: each transaction's owner.

Every compensating caller checks `errors.Is(err, platform.ErrCommitted)` and appends `{path, before, after}` to
its rollback list before calling its restore:

- `store.Commit`: the backup write, the config write and the verified checkpoint removal each set their
  `after` field when committed and then `RestoreSnapshot(before, after)`. A failure of the backup write now
  restores the backup; `restoreSnapshotFile` skips a file whose preimage equals its postimage, so a file the
  commit did not change is neither rewritten nor reported as a conflict.
- `store.SaveVerifiedCheckpoint`: a committed write sets `checkpointAfter` and the existing rollback restores
  the checkpoint; a non-committed error leaves the checkpoint untouched and returns.
- Claude settings `apply`: each of the three steps appends its committed file to `written` before
  `platform.FailedWrite(..., undoWritten(written))`; the first step also reports through `FailedWrite`, whose
  empty restoration leaves its error unchanged.
- Hermes `Plan.Apply`: the committed change is appended to `receipt.files`, and the failure uses
  `receipt.Restore()` (forward order, configuration first) instead of a reverse loop. `RecordPlan.Apply` returns
  the receipt with the committed postimage together with the error; `ApplyRecord` returns the failure through
  `platform.FailedWrite` so the caller's rollback restores the record.
- Claude Desktop `Apply`: the committed change is appended to `receipt.changes` before `receipt.Restore()`.
- Codex `ReconcileConfigs` and `ApplyRecord`: the committed artifact is appended to `committed` before
  `restoreCodexArtifacts`.
- Credential reader entrypoint `install`: a committed first write removes the installed reader with its
  postimage; a committed receipt write runs `removeEntrypointPair(target, post, receiptPost)` and the directory
  cleanup. `removeEntrypointPair`: a committed receipt removal proceeds to remove the binary and restores the
  receipt only when the binary removal failed without committing; a committed binary removal needs no restore
  and keeps the flush error.

### Keychain: prove the retained item readable

Owner: `internal/secret/native/keychain_darwin.go`.

`aigwReplaceKeychainItem(item, value, length)` copies the retained item's own content with
`SecKeychainItemCopyContent(item, NULL, NULL, &previousLength, &previous)` (under the existing deprecated-API
pragma) and frees it with `SecKeychainItemFreeContent`, instead of calling `aigwQueryKeychainItem`. A retained
item that another writer replaced returns `errSecInvalidRecord` from that call, which `slotChanged` already
turns into a new lookup; a readable item is modified as before. The contention tests
(`keychain_contention_darwin_test.go`) force the other writer's change between the lookup and the operation and
require the second lookup; they cover the replacement path.

## Risks / Trade-offs

- A committed failure is still a failure: the command reports it. Callers that compensate now restore or remove
  a file that is on disk; a caller without compensation reports the failure and the next run observes the
  installed state, as before.
- `Equal` comparing link identity is stricter: a transaction that captured a snapshot of a link path and then
  finds the link changed refuses to write or restore, which is the intended fail-closed behavior. The
  `sameContent` helper keeps the comparisons against the file behind a link working.
- The guarded write now resolves the link itself; a path that is a broken link is refused after the preimage
  comparison (as `Changed` when the preimage recorded a file, or as `PathDanglingLink` when the preimage
  recorded the same broken link). The error is a `*FileError` wrapping `*PathConditionError`; the Claude and
  Claude Desktop projections still wrap a blocked link in their `TargetError` through their pre-check.
- Removing the prefix sweep means a temporary file left by an interrupted write stays in the folder until an
  operator removes it; it is named `.aigw-write-*`, as before. This is the cost of not deleting another
  writer's file.
- Reading the retained Keychain item's content may need the keychain unlocked; the mutation runs with user
  interaction off, as the previous query did, so an inaccessible item still fails before the modify.

## Migration Plan

None. The helpers act within one run and keep no persisted state.

## Deferred

The medium findings from the 2026-12-17 review that stay out of this Change, each with its owner and reason:

- `internal/store/checkpoint.go` (post-write check compares the view again; client list against
  `cfg.EnabledClientIDs`): the check semantics belong to `client-verification`, not to the write contract.
- `internal/platform/clone.go` (cancellation only between WalkDir entries): a copy's cancellation cadence, not a
  write transaction.
- `internal/secret/file_transaction.go` (umask of a new Token file; staging-name predicate): the credential
  store's `os.Root` transaction is outside this contract and its staging predicate is its own.
- `internal/secret/native/keychain_list_darwin.go` (newline or NUL in an account name): the listing format is
  owned by `secret-storage`.
- `internal/secret/provider_linux.go` (newline in the joined account), `internal/secret/probe/probe.go`
  (truncated 401/403 body), `internal/secret/program.go` (bounded receipt read), `internal/secret/recovery.go`
  (wording), `internal/secret/selection.go` (file backend directory check): each is an input or message rule of
  its own component.
- `internal/adapter/claudedesktop/configuration.go` (entry order, empty entries array): projection semantics
  belong to `client-adapters`.
- `internal/adapter/codex/reconcile.go` (already-converged with a pending migration; moved-record fallback),
  `internal/adapter/codex/selection.go` (CRLF): Codex projection semantics, owned by `projection-format`.
- `internal/adapter/hermes/selection.go`, `internal/adapter/hermes/verification_home.go`: Hermes selection and
  verification, owned by `client-adapters`.
- `internal/balanceprobe/dmxapi/probe.go`, `internal/diagnostics/probe.go`, `internal/app/synchronization/selection.go`:
  probe and selection behavior outside the write contract.
