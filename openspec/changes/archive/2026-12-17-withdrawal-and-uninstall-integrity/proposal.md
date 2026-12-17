# Withdrawal keeps what AIGW wrote, uninstall removes every owned setting and reader, and uninstall names only the program it runs

## Why

The audit of 2026-12-16 found five defects in withdrawal and uninstall at dev `25f19d8e1`.

- A client file that lost AIGW's hidden ownership record still holds AIGW's own settings, and Claude Desktop, Codex
  and Hermes answered a withdrawal with an unchanged plan. A file copied between machines or restored from a backup
  therefore stays wired to AIGW while `aigw self uninstall` says it removed AIGW's client settings and deletes the
  program. Only Claude Code refused.
- `aigw self uninstall` withdrew client settings only while `aigw.toml` existed, and printed "Removed AIGW's client
  settings" either way. With the configuration directory gone, a client file still naming AIGW stayed wired to a
  program that no longer existed.
- Claude Code's withdrawal without the ownership record ran its restore with an empty record, which deleted `model`
  and every managed environment key, the user's own `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY` and `ANTHROPIC_MODEL`
  included. The refusal that tells a person to delete the record never named those keys.
- `aigw self uninstall --path ./aigw` removed a program AIGW never installed and whatever `./.aigw.previous` was.
  `program.RollbackPath` derives the sibling from the last `/` of the path, which is before the name for a bare
  program name.
- Every release installs a new content-addressed credential reader under `<dataDir>/credential/<digest>/`. Nothing
  removed a reader after the clients using it were withdrawn, and uninstall named neither the folder nor its size.

## What Changes

- A withdrawal refuses a client file that still holds AIGW's own content while AIGW's ownership record of it is
  missing, naming the file, the record and how to resolve it. The refusal is one shared rule; Claude Code's existing
  refusal uses it too. A file that holds none of AIGW's content stays unchanged.
- Claude Code's withdrawal without the ownership record restores no original value and removes only the entries that
  AIGW's record of owned settings names. Its refusal now names every managed environment key that a hand removal
  must include.
- `aigw self uninstall` withdraws AIGW's client settings when `aigw.toml` is absent as well, from each client file
  that AIGW can locate without the configuration, without creating a configuration. A refusal stops the uninstall
  before any program file is removed. The success line states only what happened: a run that changed no client file
  says that no AIGW client settings were found.
- `aigw self uninstall` refuses a `--path` that is not the running executable before it withdraws any client or
  removes any file. `program.RollbackPath` refuses a program path without a folder separator instead of placing the
  rollback copy in the working directory.
- After a successful withdrawal that leaves no client enabled, AIGW removes its versioned credential reader pairs,
  and the `credential` folder when it is empty. `aigw self uninstall` reports that folder's path, the readers and
  bytes it removed, and any entry it left untouched. While any client remains enabled, every reader stays, because
  a running session started under an earlier release may still call it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-adapters`: a withdrawal refuses a file that still holds AIGW's content while its record is missing, and a
  withdrawal without the first record restores no user value.
- `model-selection`: "Disabling a client withdraws only what AIGW wrote" covers an uninstall with no configuration,
  what the success line may claim, and the reader cleanup of a withdrawal that leaves no client enabled. One added
  requirement, "A withdrawal without a selection knows the model it projected", records the projected model so an
  uninstall without a configuration keeps the user's later `model`.
- `credential-continuity`: "Upgrade evidence preserves each existing caller's credential" keeps readers while a
  client remains enabled and removes owned reader pairs once a withdrawal leaves none enabled.
- `program-lifecycle`: "Program commands preview their effect" previews the unconfigured and reader-removal effects;
  "Portable installation describes its own current files" requires a folder separator for a rollback copy path.
- `command-line`: "Arguments are checked before any change" refuses an uninstall target that is not the running
  executable before any effect.

## Impact

- Code: `internal/adapter/conflict.go` and `internal/adapter/{claude,claudedesktop,codex,hermes}`; `internal/cli/self/uninstall.go`;
  `internal/program/install.go` and its callers; `internal/secret/entrypoint.go` and `internal/app/synchronization`.
- Tests beside each package and the script fixtures that cover uninstall and disable.
- `docs/architecture/security-model.md` states the reader removal policy; `CHANGELOG.md` records the fixes.
- No configuration format, client file format, dependency or credential store changes. A configuration rollback
  after a withdrawal installs the running program's reader again as any projection does.
