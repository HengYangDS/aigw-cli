# Design

## Context

See proposal.md for why. Five facts in the code shape the approach.

- Each client adapter keeps its own hidden ownership record (`<file>.aigw-state.json`, or the adapter's record) and
  its own early return for a withdrawal that finds none: `claudedesktop.Prepare` returns `ActionUnchanged` when
  `desired == nil && !before.state.Exists`; `codex.prepareCodexRestoreTransition` returns `AlreadyRestored` when the
  state file does not exist; `hermes.PrepareTransition` returns unchanged when neither its state nor its owned
  settings file exists. Claude Code already refuses in `refuseUnrecordedWithdrawal` when `apiKeyHelper` invokes its
  credential command. Claude Desktop's projection path refuses the same missing record in `prepareState` through
  `before.profile.Exists || hasProfileEntry(metadata, profileID)`; Codex's projection refuses in
  `refuseUnrecordedProvider` through `codexProviderRanges`; Hermes's projection refuses through
  `initialOwnership`.
- The credential reader (`internal/cli/credential`) loads `aigw.toml` through `store.LoadCredentialView` and calls
  `CredentialView.TokenProvider`. `TokenProvider` refuses a client whose `clients.<id>.enabled` is not true before it
  compares any fingerprint. The enabled state of a disabled or removed client is therefore already a closed refusal
  for every running or cached caller that invokes an old reader.
- `Synchronizer.commit` writes the configuration snapshot and projects the changed clients. `self uninstall` calls
  `withdrawEveryClient`, which loads the configuration, removes every client from it, and commits the projection with
  subject `uninstall`. Without a configuration `LoadConfiguration` refuses, and the present code skips the withdrawal
  and still prints that it removed the client settings.
- Each adapter already knows its default or discovered target without a configuration: Claude Code uses
  `claude.SettingsPath(host)`; Claude Desktop uses the `LibrarySurface` config path through
  `claudeDesktopTarget(nil, discovered)`; Codex uses `codex.AutoManagedTargets(discovered)`; Hermes uses the
  `hermes-home-default` surface's config path from discovery. A client bound to a custom target is known only from
  the configuration that is now absent.
- `program.RollbackPath` computes `.aigw.previous` beside the executable with
  `executable[:strings.LastIndex(executable, "/")+1]`. For a bare name `LastIndex` is -1 and the copy becomes
  `./.aigw.previous`. `platform.SameFile(left, right)` compares cleaned paths and, for existing files, file identity,
  so a symbolic link or hard link to the running executable is the same program.

## Goals / Non-Goals

**Goals:** every one of the five defects is answered at the semantic owner that already owns its rule: the adapters
own what AIGW wrote in a client file; `self uninstall` owns what it claims and which program it may remove;
`program` owns the rollback path rule; `secret` and `synchronization` own versioned readers. Each fix is pinned by a
test that fails without it.

**Non-Goals:**

- Withdrawing AIGW's content from a client bound to a custom target when the configuration that named it is gone.
  Without the configuration AIGW cannot know that target exists and does not scan arbitrary paths; the uninstall
  reports what it could withdraw.
- Pruning the previous reader digest after `self update` or a normal sync. A client that is still enabled may be
  running a session that started before the update and still calls the previous reader, and
  `CredentialView.TokenProvider` returns its Token; removing it would break that session. Readers are removed only
  when the committed configuration has no enabled client, where `TokenProvider` refuses every caller anyway.
- Scanning arbitrary folders or registry entries for a program AIGW did not record as installed. The uninstall
  admits only the running executable (see below).

## Decisions

### One shared refusal when a withdrawal finds AIGW's content without its record

`adapter.UnrecordedWithdrawal(product, file, record, content, remedy string)` returns a `*ConflictError` whose
message names the client, the file's base name, the content found and the missing record's base name, and whose fix
is `Rerun("Restore <record> in its folder from a copy of it, then run the same command again; or <remedy>")`, with
the adapter's own remedy for removing AIGW's content by hand. Each adapter decides what counts as AIGW's content and checks it before returning its
unchanged plan:

- Claude Code keeps its predicate (`apiKeyHelper` contains ` credential claude `) and gains only the corrected
  remedy, which names `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY`, `ANTHROPIC_MODEL`, `model`
  and `modelOverrides`.
- Claude Desktop refuses when `before.profile.Exists || hasProfileEntry(metadata, profileID)`; the metadata and
  shared settings files are already decoded before the early return, so the check needs no new read. The remedy is
  the existing one: restore the record, or delete the profile file and remove AIGW's `_meta.json` entry and
  `appliedId`.
- Codex refuses when `refuseUnrecordedProvider`'s markers are present: a `[model_providers.aigw]` table from
  `codexProviderRanges`, or a line marked `# managed by AIGW`. The check reuses a small `hasAIGWContent(config []byte)`
  helper that `refuseUnrecordedProvider` also calls, so the projection and withdrawal paths share it.
- Hermes parses the configuration (when it exists) and refuses when the `providers` mapping holds a provider whose ID
  is `aigw` or begins `aigw-`, or whose `key_cmd` invokes Hermes's credential command. The remedy is to restore the
  record or remove those provider entries, the model line AIGW set and the auxiliary slots by hand.

The unchanged early return remains for a file that holds none of AIGW's content, and for a file that does not exist.
A file that cannot be parsed is refused by the parse error the withdrawal already reports.

- Alternative: withdraw from the markers without the record. Rejected: the record holds the original values that a
  withdrawal restores and the record of which lines are AIGW's; without it a withdrawal would guess what the user
  wrote, and the audit's failure is exactly that a missing record must not be treated as absence of AIGW's content.

### A withdrawal without the first record restores no value

In `claude.settingsChange.withdrawal`, `restoreOriginalSettings(document, original)` runs only inside the
`change.stateBefore.Exists` branch. The no-record branch keeps the `refuseUnrecordedWithdrawal` check and then plans
only `planOwnedSettings`, which removes or restores each entry that the record of owned settings
(`<file>.aigw-owned.json`) names, using its own recorded original. Without either record there is nothing AIGW can
prove it wrote, and the unchanged plan is returned.

- Alternative: keep the restore call with a guard inside `restoreOriginalSettings`. Rejected: the function's job is
  to apply a record; the caller knows whether a record exists.

### Uninstall withdraws without a configuration, and claims only what it did

`self uninstall` keeps one path for both states. When `aigw.toml` exists it keeps `withdrawEveryClient`; when it is
absent it builds an in-memory `before` configuration from the admission (`domain.NewConfig(admission)`) with every
admitted client enabled and bound to its default or discovered target, sets `after` to the same configuration with
`Withdraw(&after)` removing every client, and applies and plans through the same adapter contract that a commit
uses, without writing the configuration snapshot. `Synchronizer.UnconfiguredWithdrawal(ctx)`
builds the pair and runs the registry's plan and apply over those configurations; `PreviewUnconfiguredWithdrawal()`
runs the same plan without applying, so the preview (`--dry-run`) and the run agree.

- Alternative: reuse `commit` with a store that discards the snapshot. Rejected: the transaction also plans started
  clients, validates the configuration and records follows/stops; an unconfigured withdrawal has no configuration to
  save and must not create one. The smaller path is one function that plans and applies the withdrawal of named
  clients with the synchronizer's dependencies.
- When a client file refuses (a missing record with AIGW content, an outside edit, JSON or YAML that does not parse), the
  withdrawal fails before any program file is removed; the command reports the refusal naming the file and leaves
  the program in place. When it succeeds, only the files that changed are reported.
- The success line states what happened: when at least one client file changed it says AIGW's client settings were
  removed; when none did it says no AIGW client settings were found. The JSON `withdrawn_clients` already lists the
  enabled clients that were withdrawn.
- Incomplete program removal after a successful withdrawal keeps reporting that the client settings are removed,
  plus the reader cleanup result below.

### Uninstall removes only the running program

`self uninstall` refuses a `--path` whose target is not the running executable, before any client withdrawal or
removal, through `platform.SameFile(target, runtime.Executable)`. A path that names the same file through a symbolic
or hard link in another folder is admitted, because the operator may run the program through a link. The refusal
names the running executable and says to omit `--path` or name that path.

`program.RollbackPath(executable)` becomes `RollbackPath(executable) (string, error)` and returns an error when the
path holds no `/` or `\` separator, so a bare program name never places a rollback copy in the working directory.
Each caller handles the error at the call site where it derives a path from operator input: `PlanUninstall`,
`Install`, `RollbackPath` callers in `self` commands and `program.Update` report it as the refusal of that path.
`InspectInstallation` makes the executable absolute before calling `RollbackPath`, so a bare name inspected there
still resolves beside its absolute folder.

- Alternative: make `RollbackPath` resolve a bare name against the current directory first. Rejected: that is the
  same defect by another name; a program path AIGW cannot place a sibling beside is refused.

### Versioned readers are removed once no client is enabled

`secret.PruneEntrypoints(current)` takes the running program's versioned reader path (from
`ResolveCredentialPath`) and operates on its `credential` namespace folder. It removes only what AIGW can recognise
as an owned pair: a directory whose name is 64 lowercase hex digits, holding exactly the reader file (named as the
current reader) and its `.sha256` receipt, both regular files with owner-only modes and the receipt naming the
digest, inside a namespace folder that is owner-only and owned by the user. Any other entry, including a directory
with extra files or wrong modes, is left and returned as kept (its path and size). After removing pairs it removes
the namespace folder only when it is empty. The result carries the namespace path, removed reader count and bytes,
and kept entries.

`Synchronizer.commit` calls `settleRetiredReaders` after a successful commit whose resulting configuration has no
enabled client, and `previewRetiredReaders` scans for a preview; both record into `Synchronizer.Readers`
(`*CredentialReaders`), which the command reads through `Result()` (the same pattern as `Follows` and `Stops`), so
`aigw client disable` of the last enabled client and `aigw self uninstall` share one call site. The unconfigured
uninstall path calls `settleRetiredReaders` directly after its withdrawal succeeds. A prune failure is returned as
`*RetiredReadersError` beside the committed withdrawal rather than rolling it back.

- Alternative (the audit's second suggestion): prune the previous digest after `self update`. Rejected for the
  reason in Non-Goals: a running session of an enabled client still calls the previous reader, and the credential
  view still returns its Token, so the prune would turn a working session into a failing one.
- Alternative: keep every reader forever, as the earlier policy said. Rejected: once no client is enabled the
  credential view refuses every caller before reading a Token, so the reader files can no longer succeed for any
  cached caller; keeping them only accumulates one program copy per release.
- `security-model.md` and the `credential-continuity` requirement state the revised rule; DR-0011's rationale for
  keeping readers is amended through a new decision record rather than rewriting the old record.

The uninstall output names the reader folder and what the prune did: the readers and bytes removed, or the kept
entries when something could not be removed. A JSON document field (`credential_readers`) carries the same values
for scripts.

### Review answers

To be filled after the independent review.

## Risks / Trade-offs

- A client file restored from a backup without its record now refuses a withdrawal until the operator restores the
  record or removes AIGW's content by hand. That is the intended trade: the refusal names the exact file, record and
  removal remedy instead of silently leaving AIGW's settings wired to a deleted program.
- Uninstall without a configuration cannot withdraw a client bound to a custom target; it reports what it could
  withdraw, and the operator removes AIGW's content from the unknown file using the refusal text or the remedy in
  the documentation.
- Removing readers when the last client is disabled means a configuration rollback after that point relies on the
  projection to reinstall the running program's reader, which `CommitRestore` does as any commit that projects an
  enabled client.
- Refusing `--path` other than the running executable removes the ability to uninstall another copy of AIGW using a
  different binary; the operator runs that copy's own binary to uninstall it, which the refusal says.
