# Proposal

## Why

AIGW replaces every file it owns by writing a temporary file beside it and renaming that file over the target
(`platform.writeFileAtomic`). When the target is a symbolic link, the rename replaces the link itself: the file the
link names never receives AIGW's content. A dotfiles-managed `~/.claude/settings.json` therefore stops following the
dotfiles repository, and once that repository writes its copy back, the settings projection refuses every later sync
as an external change. Codex and Hermes already resolve the link before writing (`codex.normalizeCodexTargets`,
`hermes.fileOf`); Claude Code's settings, Claude Desktop's configuration library, the configuration file, its backup
and its verified checkpoint do not.

## What Changes

- Every write to a file AIGW owns follows a symbolic link and writes the file it names. The sites that gain this:
  Claude Code's settings, its ownership state and its keys record; Claude Desktop's configuration library; and the
  configuration with its `.bak`, together with the verified checkpoint beside it.
- Every removal of such a file removes the file that the link names and then the link itself when it is left leading
  nowhere. Without this, a withdrawal leaves AIGW's content in the folder the link points at, and a rollback to
  absence leaves a link that refuses every later write.
- A link that leads nowhere refuses the write with the existing path-condition error naming the path as given, and
  creates nothing in its place; a removal clears such a link and reports the file as absent. A part of the path that
  is a regular file refuses the write or the removal with the same error; nothing is created in its place.
- The credential store keeps refusing links, unchanged: its Token files are checked by `Lstat` and must be regular,
  owner-only and singly linked (`internal/secret/file.go:16`), and its own removal takes the path as given.

## Capabilities

### New Capabilities

- `file-writes`: where a write to a file AIGW owns lands when the path is or crosses a symbolic link, and what a link
  that leads nowhere does. One statement of the rule covers every client and the configuration, while
  `secret-storage` keeps its stricter refusal of links.

### Modified Capabilities

## Impact

- `internal/platform/identity.go` gains `WriteTarget`, the one statement of the rule: the path itself, or, when a
  symbolic link stands at it, the file that the link names in `CanonicalPath`'s form. Hermes's `fileOf`, which held
  the same rule, delegates to it.
- `internal/platform/files.go` gains the removal that follows the same link, `RemoveFileFollowingIfUnchanged`, and the
  restore writes and removes through it, so a rollback to absence leaves neither AIGW's content nor a dangling link.
  `RemoveFileIfUnchanged` stays as it is, and the credential store keeps using it.
- `internal/adapter/claude/settings_apply.go`, `internal/adapter/claudedesktop/configuration.go` and
  `internal/store/store.go` resolve the target with it before their guarded write and their removal; Claude's receipt
  restores through `platform.Restore`, which is the one home for `Store.RestoreSnapshot` and the Desktop restore too.
- A refusal of the link is that client's file failure (`adapter.TargetError`), so a report names the client and the
  path a person configured; a write that fails after the link resolves names the file it resolved to.
- Tests: a link at each site keeps being a link and its target holds the content; a withdrawal removes the file and
  the link; a rollback to absence removes both; the configuration and its backup come back through `RestoreSnapshot`
  with their links intact; the verified checkpoint is written through its link and removed through it when a change
  invalidates it; a broken link refuses and creates nothing; the backup lands beside the configuration as given.
