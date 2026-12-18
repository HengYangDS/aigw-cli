# Tasks

## 1. Platform write contract

- [x] 1.1 `internal/platform` marks a mutation that reached disk and only its folder flush failed with an
  exported sentinel, and a guarded replacement returns the installed postimage with that error. Done: tests
  force a folder flush to fail after a replacement, a removal, a dangling-link removal and a restored link and
  find the error marked committed and the postimage the path now holds.
- [x] 1.2 `FileSnapshot.Equal` compares the symbolic link identity and one unexported helper compares content
  alone. Done: tests find a link and a regular file with equal bytes not equal, and the comparisons against the
  file a link names still passing.
- [x] 1.3 A guarded replacement removes only its own temporary file; the prefix sweep and its seam are gone.
  Done: tests find a sibling `.aigw-write-*` file surviving a replacement and a failed replacement removing
  only its own temporary file.
- [x] 1.4 The guarded replacement compares the preimage at the path as given before it follows the link; the
  guarded removal applies the preimage guard to a dangling link and to the file a link names, and returns the
  state it left when a folder flush fails. Done: tests refuse a dangling link where the preimage had a file, a
  repointed link, and a link where the preimage had a file; and remove a link the preimage recorded.
- [x] 1.5 A rollback compares the postimage's link identity and restores or refuses accordingly. Done: tests
  find a rollback refusing a link where the postimage held a regular file and restoring a recorded link.
- [x] 1.6 `CanonicalPath` resolves links before removing `..`; `WriteTarget` classifies a `Lstat` error;
  `RefuseBlockedFile` uses `Stat`; `culpritOn` distinguishes a permission or other failure from a dangling link;
  `configurationLink` resolves the link's folder before joining a relative target; a relative
  `XDG_CONFIG_HOME` / `XDG_DATA_HOME` falls back to `HOME`; `homeTarget` reports another volume as outside.
  Done: one test per case passes.

## 2. Callers

- [x] 2.1 The configuration store and the verified checkpoint pass the path as given and restore a committed
  backup write, config write or checkpoint removal. Done: tests force a committed failure at each step and
  find the file restored or removed.
- [x] 2.2 The Claude settings projection, Claude Desktop configuration, Hermes projection and record, Codex
  reconciliation and record, and the credential reader entrypoint add a committed file to their rollback list
  before restoring. Done: tests force a committed failure in each transaction and find the installed file
  undone.
- [x] 2.3 The macOS Keychain replacement proves the retained item readable by reading its own content. Done:
  the contention tests pass and a replacement against a readable retained item succeeds.

## 3. Spec

- [x] 3.1 The `file-writes`, `secret-storage` and `native-credential-store` deltas state the changed behavior
  with their scenarios. Done: `openspec validate --strict` passes for the Change.

## 4. Gates

- [x] 4.1 The lane's format check, fast gates and `mise run check` pass at the change's head. Done: `check` at
  48b5cfc85, statement coverage 95.12% (23312/24508), above the 95.00% floor; the commit after it changes this
  Change's own tasks alone.

## 5. Review

- [x] 5.1 An independent reviewer reads the whole range before the archive and its findings are answered in
  code or in `design.md`. Done: `ocr` (provider `ucloud-gpt`, model `gpt-6.3-astra`) reviewed
  `45cfdd7e3..335f0401f` and reported 7 findings — unclean `..` paths classified lexically, a relative link
  target joined lexically, a partial link removal reported uncommitted, an unguarded link file write, a Hermes
  restore stopping at a committed config restore, a link not put back after a committed flush failure, and the
  Claude Desktop rollback — answered in e6da3bb74; a fresh agent reader's findings — the partial link removal
  (already fixed in e6da3bb74), Codex desired snapshots omitting link identity and a prune leaving an emptied
  reader folder — are answered in 489815add.
