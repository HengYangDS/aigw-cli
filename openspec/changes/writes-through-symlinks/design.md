# Design

## Context

AIGW replaces every file it owns by writing a temporary file beside it and renaming that file over the target
(`platform.writeFileAtomic`). A rename replaces a symbolic link rather than the file the link names, so the link's
target never receives AIGW's content and the guard that compares preimages later sees an external change.

Codex and Hermes already resolve the link before writing (`codex.normalizeCodexTargets`, `hermes.fileOf`). Claude
Code's settings, state and keys record (`adapter/claude.settings_apply`), Claude Desktop's configuration library
(`adapter/claudedesktop.configuration.Apply`), and the configuration, its backup and the verified checkpoint
(`store.Commit`, `store.SaveVerifiedCheckpoint`) do not.

The repository already owns the resolution and its refusals: `platform.CanonicalPath` resolves the part of a path
that exists, keeps the names below it, and refuses a link that leads nowhere or a path through a regular file at the
path as given. Snapshot capture already follows links (`CaptureFileSnapshot` opens the path), so a preimage read
through a link and a write to the link's target compare and replace the same file.

## Goals / Non-Goals

**Goals:**

- A write to a file AIGW owns lands on the file a symbolic link names, and the link stays a link, at the four sites
  this change names.
- A link that leads nowhere refuses the write with the existing path-condition error, naming the path as given, and
  creates nothing.

**Non-Goals:**

- Token files. The credential store keeps refusing links (`internal/secret/file.go:16`), and its own transaction
  (`internal/secret/file_transaction.go:158`) does not go through the platform writer; its removal takes the path as
  given.
- Codex's and Hermes's removals. Both hold a resolved path from their own resolution and leave the configured link in
  place when they remove a file; this change does not reach those removal paths.
- Resolving paths in a plan or a message. Only the file a write or a removal reaches is resolved; receipts and plans
  keep naming the path the person configured. A refusal names that path; a failure after a write or a removal
  resolved the link names the target it resolved to, which is the file that failed.

## Decisions

- **Resolve at the write call site, not inside `platform.writeFileAtomic`.** The credential entrypoint writes through
  the same atomic writer (`internal/secret/program.go:73`), so a resolution inside it would let a link redirect a
  credential write — the one place the owner's rule forbids. A second family of "following" variants of the four
  public atomic writers was rejected: four public functions where three call sites need one resolution each, and the
  choice of policy would sit in a layer that cannot tell a credential from a settings file.
- **The rule lives once, in `platform.WriteTarget`.** It follows a link only when a link stands at the path
  itself, and then returns the file it names in `CanonicalPath`'s form; any other path is returned as given. A link in
  a parent folder needs no resolution, because a rename into the folder reaches the folder's real file. Hermes's
  `fileOf` already held this rule and now delegates to it, so one statement covers every client.
- **One home per rule in a package.** The Claude adapter writes three files and restores them through one receipt, so
  it gains `writeFollowing` on top of the write function its tests substitute, and restores through `platform.Restore`;
  the desktop adapter resolves in its own apply loop, and the store resolves its configuration, backup and checkpoint
  writes where each happens.
- **The configuration, its backup and the verified checkpoint are resolved separately.** `Store.Commit` resolves the
  configuration path for the configuration write and the backup path for the backup write; `SaveVerifiedCheckpoint`
  resolves the checkpoint path. The `.bak` and `.verified.json` names stay derived from the configuration path as
  given, so a backup sits beside the configuration the person sees rather than beside a dotfiles target they may not
  know about.
- **A removal follows the same link, and the link goes with the file it names.** `RemoveFileFollowingIfUnchanged`
  removes the file the link names, then the link when it is left leading nowhere; the restore's absence branch does
  the same, so a rollback to absence leaves neither content nor a link. Without it, a withdrawal left AIGW's records
  in the person's dotfiles file, and a rollback to absence deleted the content but left a link that refuses every
  later write. A link that already leads nowhere leaves nothing to take, so the removal clears the link and reports
  absence rather than refusing: `Store.Commit` invalidates a checkpoint whose target was removed outside AIGW, and a
  refusal there fails the whole commit. `RemoveFileIfUnchanged` keeps the stricter removal of the path as given for
  the credential store.
- **Rollback resolves in one place, `platform.RestoreFileAtomicIfPostimage`.** It writes or removes the file that
  `WriteTarget` names, drops a link it leaves dangling, and reports through `platform.Restore` at the path as given,
  for `Store.RestoreSnapshot`, the Claude receipt, `SaveVerifiedCheckpoint`'s compensation and the Desktop restore
  alike.

## Risks / Trade-offs

- A person who made `~/.claude/settings.json` a link to a file on a volume that is not mounted meets a refusal naming
  the link as given instead of a silent replacement; the fix names the path and the remedy. A write that fails after
  the link resolves names the target it resolved to, which is the file that failed.
- `settings.json` gains a second write path (resolved target). A test that substitutes `writeGuarded` now sees the
  resolved path; the adapter's own tests name the exact target they expect.
- Resolving twice (write and restore) costs one extra `EvalSymlinks` per file per command, which is negligible against
  the rename and fsync already done.
- Invalidation ends the link's life: once `Store.Commit` has removed a checkpoint and the link that named it, a
  rollback inside the same command restores the checkpoint at the configured path as a regular file, because there is
  no link left to restore through. The window is a concurrent edit inside `Commit`, and the alternative — keeping a
  link to a file the person's own tooling removed — is the defect this change exists to fix.
