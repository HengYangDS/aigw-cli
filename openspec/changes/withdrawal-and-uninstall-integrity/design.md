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
(`<file>.aigw-owned-keys.json`) names, using its own recorded original. Without either record there is nothing AIGW can
prove it wrote, and the unchanged plan is returned.

- Alternative: keep the restore call with a guard inside `restoreOriginalSettings`. Rejected: the function's job is
  to apply a record; the caller knows whether a record exists.

### A withdrawal without a selection knows the model it projected

`self uninstall` without a configuration withdraws with an empty `domain.Runtime`, so Claude Code's withdrawal
receives no selected model. Projection records the projected model in the owned-settings record
(`<file>.aigw-owned-keys.json`) under the reserved entry `aigw.projectedModel`, holding the model and the digest
of its JSON encoding, and removes the entry when the projection has no model. A withdrawal whose selected model is
empty and whose first record exists reads that entry when its digest matches and accepts a top-level `model` that
the user changed after projection by the substitution `acceptModelPreference` already makes; a record without a
valid entry, or any other change, still refuses.

- Alternative: add the projected model to `.aigw-state.json`. Rejected: the previous published release decodes
  that record strictly, so a new field would make its synchronization refuse after a rollback, and
  `owned_keys_contract_test.go` pins the shape. The owned-settings record's reader keeps an entry it does not
  know, which the previous release already does.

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
as an owned pair: inside an owner-private namespace folder, a real folder named by 64 lowercase hex digits that
holds exactly the reader file (named as the current reader) and its `.sha256` receipt, each a regular file owned by
the user with link count one and the recorded mode (0700 for the reader, 0600 for the receipt), whose bytes match
the digest and whose receipt names it. Before removing anything, `removeRetiredReader` reads the pair anew by the
same rules and removes nothing when it changed. Any other entry, including a folder with extra files or wrong
modes, is left and returned as kept (its path and the bytes of the regular files it holds). After removing pairs it
removes the namespace folder only when it is empty. The result carries the namespace path, removed reader count
and bytes, and kept entries.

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

An independent review of the range returned four items to change and five smaller notes. Each item's change is in
the code and pinned by a test, unless the answer says otherwise.

- **A, blocking — an unconfigured withdrawal refused a model the user changed.** Uninstall without a configuration
  withdrew with an empty runtime, so Claude Code's withdrawal received no previous model. `.aigw-state.json` keeps
  its shape because the previous release reads it strictly; the projected model is recorded in the owned-settings
  record instead, as described in "A withdrawal without a selection knows the model it projected", and
  `TestSettingsWithdrawalWithoutSelectionRecognizesLaterModelPreference` and
  `TestUnconfiguredWithdrawalRecognizesAUserClaudeModelChange` cover the accepted, preserved and refused cases.
- **B, blocking — an unparsable Codex configuration without a record was reported already restored.** The restore
  transition now checks the TOML parse before its unchanged plan, so the file is refused instead.
- **C — the unrecorded-conflict title.** Codex's withdrawal uses `adapter.UnrecordedWithdrawal`, so its message
  names the client, the file, the content and the missing record as the requirement lists.
- **D — the impact line after a partial uninstall.** `uninstallReadersError` states the client settings were removed
  only when a client file changed, as the success line does.
- **m1 — success and impact lines without assertions.** `uninstall_test.go` now asserts each line of the configured,
  unconfigured and kept-readers cases.
- **m2 — the unconfigured withdrawal is checked at the synchronization level for Claude Code only.** Claude Desktop
  and Hermes keep their adapter-level withdrawal tests, including a withdrawal without a selection where the
  adapter holds it; a synchronization-level unconfigured withdrawal for those two is unproved and left out of this
  change.
- **m3 — validate again before removing a reader pair.** `removeRetiredReader` calls `ownedPairAt` on a fresh read;
  `TestRemoveRetiredReaderRefusesAChangedPair` covers a pair changed after the scan.
- **m4 — the record's wording matched looser checks.** DR-0015 now states the checks `ownedPairAt` and
  `validatePrivateFile` make: the namespace folder's privacy, the digest folder, exactly the reader and its
  receipt, regular user-owned files with link count one, modes 0700 and 0600, matching bytes and receipt.
- **m5 — a kept folder reported its inode's size.** `entryBytes` sums the regular files below a kept entry, as a
  removed pair's bytes are its two files, and the prune test asserts the sum.

A second review of the range, after those answers, returned four minor items and one note about the previous
release's records:

- **The incomplete-uninstall remedy named a refused command.** `incompleteUninstall` asked the operator to run
  `aigw self uninstall --path <path>` from another verified AIGW program, which `admitUninstallTarget` now refuses.
  The remedy says to make the files removable and run `aigw self uninstall` again from the same program, or remove
  the retained files by hand; the acceptance assertion and `terminal-experience.md` say the same.
- **A relative target with a folder was refused as having none.** `planInstall` derived the rollback path from the
  cleaned target, so `--path ./aigw` was cleaned to `aigw` and refused. It derives the rollback path from the target
  as given; `TestRelativeTargetWithAFolderInstallsBesideItsOwnFolder` and
  `TestInstallCommandAcceptsARelativePathWithAFolder` cover the preview and install.
- **A refused reader scan lost its folder.** `ScanEntrypoints` and `PruneEntrypoints` return the namespace beside an
  error, so the uninstall impact, JSON `credential_readers.folder` and reader failure next step name the folder;
  `TestScanEntrypointsReportsItsNamespaceOnFailure` and `TestUninstallReportsTheReaderFolderWhenScanRefuses` cover it.
- **An unconfigured Hermes withdrawal refused a listed native choice.** Without a configuration there is no
  selection to start from, so the selection drift check refused a file that selected another listed model of an
  owned entry, which a configured withdrawal follows. A withdrawal with no starting selection now admits a listed
  model and still refuses an edited address or mode, an unlisted model and a foreign provider;
  `TestWithdrawalWithoutASelectionAcceptsAListedNativeChoice` covers the cases.
- **A previous release's record leaves two limits.** The note is in Risks / Trade-offs; neither losses data.

### The projected-model requirement belongs to `model-selection`

"A withdrawal without a selection knows the model it projected" states how a projection records the model it
selected and how a withdrawal without a configuration reads that record. It first went to `client-adapters`, beside
the withdrawal refusal; archived there, that specification reached 502 non-blank lines against the 500-line ceiling,
and the proof's static analysis refused it. In `model-selection`, beside "Disabling a client withdraws only what
AIGW wrote", it holds 499. The two remaining added withdrawal requirements stay in `client-adapters`.

- Alternative: shorten `client-adapters` to make room. That rewrites accepted requirements that this Change does
  not otherwise touch, and leaves the model-projection record in a specification about adapters.

## Risks / Trade-offs

- A release before this change records the model it projected in the owned-settings record, but projecting a later
  model in that release does not update that record. If the operator then selects another listed model in the
  client, deletes `aigw.toml` and runs a new-version uninstall, the withdrawal uses the recorded model, which no
  longer matches the record's digest, and the outside-edit refusal keeps every file and asks that the edit to the
  managed model be undone. A withdrawal in that older release also leaves the owned-settings record holding only
  its projected-model entry; the new version tolerates it and removes it with its next write.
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
