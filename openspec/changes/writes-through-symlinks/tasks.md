# Tasks

## 1. The rule

- [x] 1.1 `platform.WriteTarget` states when a write follows a link, and Hermes's `fileOf` delegates to it. Done:
  `TestWriteTargetFollowsOnlyALinkAtThePath` passes, and the Hermes tests pass unchanged.

## 2. Claude Code settings

- [x] 2.1 `settingsChange.apply` and `undoWritten` resolve each settings file with `platform.WriteTarget` before
  their guarded write and restore, and keep the path as given in receipts. Done:
  `TestSettingsWriteFollowsLinksAtEveryPath` passes for the settings, the ownership state and the keys record.

## 3. Claude Desktop

- [x] 3.1 `Plan.Apply` and `Receipt.Restore` resolve `change.path` the same way. Done:
  `TestProjectionWritesAndRestoresThroughLinks` passes.

## 4. The configuration, its backup and the checkpoint

- [x] 4.1 `Store.Commit` resolves the configuration and the backup separately, `SaveVerifiedCheckpoint` resolves the
  checkpoint, and `RestoreSnapshot` restores each through its link, so `.bak` stays beside the path as given. Done:
  `TestSaveFollowsALinkAtTheConfigurationPath` and `TestRestoreSnapshotFollowsLinks` pass.

## 5. Spec

- [x] 5.1 The `file-writes` capability states the rule and its scenarios. Done: `openspec validate --strict` passes
  for the Change.

## 6. Gates

- [ ] 6.1 The repository's checks pass on the Change's tree (`mise run check` under a host-admission ticket). Done
  when it reports no gaps. a5976d4e3 passed; the review's fixes carry their own head and need their own check.
- [x] 6.2 An independent review of the whole Change answers its findings in code or in this design. Done: its eight
  findings each landed as a fix, a test or a change to this design and the `file-writes` spec.
