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
  (`internal/secret/file_transaction.go:158`) does not go through the platform writer.
- Removing a link. A removal keeps the path as given; this change is about writes.
- Resolving paths in a plan or a message. Only the write's target is resolved; receipts, plans and errors keep naming
  the path the person configured.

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
- **One named local helper per package that needs two or more uses.** The Claude adapter writes three files and
  restores them through one receipt, so it gains `writeFollowing` and `restoreFollowing` on top of the write
  functions its tests substitute; the desktop adapter resolves in its own apply loop, and the store resolves its
  configuration, backup and checkpoint writes where each happens.
- **The configuration, its backup and the verified checkpoint are resolved separately.** `Store.Commit` resolves the
  configuration path for the configuration write and the backup path for the backup write; `SaveVerifiedCheckpoint`
  resolves the checkpoint path. The `.bak` and `.verified.json` names stay derived from the configuration path as
  given, so a backup sits beside the configuration the person sees rather than beside a dotfiles target they may not
  know about.
- **Rollback resolves in one place, `platform.Restore`.** It restores through `WriteTarget` and reports at the path as
  given, for `Store.RestoreSnapshot`, the Claude receipt and the Desktop restore alike. Restoring a file that is still
  a link therefore does not replace the link either.

## Risks / Trade-offs

- A person who made `~/.claude/settings.json` a link to a file on a volume that is not mounted meets a refusal naming
  the link as given instead of a silent replacement; the fix names the path and the remedy. A write that fails after
  the link resolves names the target it resolved to, which is the file that failed.
- `settings.json` gains a second write path (resolved target). A test that substitutes `writeGuarded` now sees the
  resolved path; the adapter's own tests name the exact target they expect.
- Resolving twice (write and restore) costs one extra `EvalSymlinks` per file per command, which is negligible against
  the rename and fsync already done.
