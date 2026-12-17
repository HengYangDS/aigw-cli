# Write Transaction Integrity

## Why

AIGW replaces, removes and restores every file it owns outside the credential Token folder through the guarded
helpers in `internal/platform`, and each multi-file operation — the configuration store, the Claude Code, Claude
Desktop, Codex and Hermes projections, and the credential reader entrypoint — compensates a failure by restoring
the files it wrote from the snapshots the helpers return. When the folder flush after a rename, a removal or a
restored link fails, the change has already reached disk, but the helper returns an empty snapshot with the
error. The caller records the preimage as the postimage; its compensation then compares the wrong state and
either refuses to restore while AIGW's own new bytes stay installed, or overwrites a state it did not write.

The same helpers have four related gaps. A replacement removes every `.aigw-write-*` regular file in the target
folder before it writes, so it can delete a temporary file another writer created for its own replacement.
Snapshot equality ignores the symbolic link that stood at the path, so a rollback accepts a link where its
postimage held a regular file, and a guarded write at a link path accepts a link that was repointed after
preparation. A guarded removal clears any dangling link at the path without comparing the preimage, so a link
another writer left after preparation is removed silently. Path admission cleans a path before it resolves its
links, so `link/../name` names the wrong file. Several smaller defects sit beside these: a blocked-path check
reads a link instead of its target, a link-fix message joins a relative target to the unresolved folder, a Linux
path fallback accepts a relative XDG directory, a home check reports another volume as unknown, and the macOS
Keychain replacement proves its slot readable by a second lookup that can find another writer's item instead of
the item it is about to modify.

## What Changes

- Every guarded operation that reached disk and then failed to flush its folder reports the state the path now
  holds together with the error, marked as committed, and every caller adds that file to its compensation list
  before restoring.
- A replacement removes only its own temporary file; the prefix sweep over `.aigw-write-*` is removed.
- Snapshot equality includes the link identity the path recorded, and content comparison has its own helper for
  the comparisons against the file a link names.
- A guarded removal and a rollback compare the full snapshot, link included; a dangling link is removed only when
  the preimage recorded it.
- A guarded write compares the preimage at the path it was given before it follows the link, and path admission
  resolves links before it removes `..`.
- The smaller platform defects are fixed at their owners, and the Keychain replacement reads the retained item's
  own value to prove it readable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `file-writes`: the durability requirement states that a failed flush reports the installed state; the removal
  requirement compares the preimage at the path as given and refuses a link the preimage did not record; the
  rollback requirement compares the link identity; the replacement requirement states that a replacement removes
  only its own temporary file, replacing the staging sweep requirement; the guarded write and path admission
  state the link identity and resolution order; a blocked path is refused before an operation starts.
- `secret-storage`: the reader entrypoint compensates the postimage of a change that reached disk, and a
  credential mutation that reached the Keychain is compensated with its postimage.
- `native-credential-store`: a Keychain replacement proves the retained item readable before it modifies it.

## Impact

- `internal/platform`: `files.go` (the committed marker, the postimage on a committed failure, `Equal` with link
  identity, content comparison, the guarded write at the path as given, the guarded removal, the link restore,
  the staging sweep removed), `failure.go`, `identity.go` (`CanonicalPath`, `WriteTarget`), `classify.go`
  (`RefuseBlockedFile`, `culpritOn`), `paths.go`, `fix.go`, `home.go`.
- Callers that record postimages for compensation: `internal/store/store.go`, `internal/store/checkpoint.go`,
  `internal/adapter/claude/settings_apply.go`, `internal/adapter/hermes/projection_apply.go` and
  `selection_record.go`, `internal/adapter/claudedesktop/configuration.go`, `internal/adapter/codex/reconcile.go`
  and `selection_record.go`, `internal/secret/entrypoint.go`.
- `internal/secret/native/keychain_darwin.go`: the replacement verifies the retained item's own content.
- Tests: `internal/platform/file_io_test.go`, `identity_test.go`, and the callers' transaction tests.
- Out of scope: the credential store's `os.Root`-confined Token file transaction, which already reports a
  committed postimage; a cross-process compare-and-swap for the guarded writes.
