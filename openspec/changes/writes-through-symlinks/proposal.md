# Proposal

## Why

AIGW replaces every file it owns by writing a temporary file beside it and renaming that file over the target
(`internal/platform/files.go:235`). When the target is a symbolic link, the rename replaces the link itself: the file
the link names never receives AIGW's content. A dotfiles-managed `~/.claude/settings.json` therefore stops following
the dotfiles repository, and once that repository writes its copy back, the settings projection refuses every later
sync as an external change. Codex and Hermes already resolve the link before writing
(`internal/adapter/codex/targets.go:64`, `internal/adapter/hermes/projection.go:445`); Claude Code's settings, Claude
Desktop's configuration library, the configuration file and its backup do not.

## What Changes

- Every write to a file AIGW owns follows a symbolic link and writes the file it names. Four sites gain this:
  Claude Code's settings and ownership state, Claude Desktop's configuration library, `aigw.toml`, and its `.bak`.
- A link that leads nowhere, or a part of the path that is a regular file, refuses the write with the existing
  path-condition error naming the path as given; nothing is created in its place.
- The credential store keeps refusing links, unchanged: its Token files are checked by `Lstat` and must be regular,
  owner-only and singly linked (`internal/secret/file.go:16`).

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
- `internal/adapter/claude/settings_apply.go`, `internal/adapter/claudedesktop/configuration.go` and
  `internal/store/store.go` resolve the target with it before their guarded write and their restore.
- The paths that receipts, rollback records and error messages name stay the paths as given, so a person sees the file
  they know.
- Tests: a link at each site keeps being a link and its target holds the content; a broken link refuses the write and
  creates nothing; the configuration's backup lands beside the configuration as given.
