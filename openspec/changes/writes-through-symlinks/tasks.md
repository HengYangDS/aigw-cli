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

- [x] 5.1 The `file-writes` capability states the rule and its scenarios, for a write and for a removal. Done:
  `openspec validate --strict` passes for the Change.

## 6. Gates

- [x] 6.1 The repository's checks pass on the Change's tree (`mise run check` under a host-admission ticket). Done
  when it reports no gaps. 49203dffd passed (rc0, statement coverage 95.42%); d094acb52, 8ec40c8d9 and a5976d4e3
  before it.
- [x] 6.2 Two independent reviews of the whole Change answer their findings in code or in this design. Done: the
  first review's eight findings landed as fixes, tests and changes to this design and the `file-writes` spec; the
  second review's five are answered by section 7, and the four findings of its own read of that work by 7.5 and 7.6,
  by the removal requirement and by the decisions on removal and rollback.

## 7. Removal and rollback through a link

- [x] 7.1 `platform.RemoveFileFollowingIfUnchanged` removes the file a link names, then the link, and
  `RemoveFileIfUnchanged` keeps the strict removal for the credential store. Done:
  `TestRemoveFollowingRemovesTheFileAndItsLink` and `TestRemoveIfUnchangedRemovesALinkAsGiven` pass.
- [x] 7.2 The restore's absence branch resolves through `WriteTarget`, removes the file and drops the link, so
  Claude's receipt, the Desktop restore, `SaveVerifiedCheckpoint`'s compensation and `Store.RestoreSnapshot` share
  one rollback. Done: `TestRestoreToAbsenceBehindALinkLeavesNoLink` and `TestRestoreThroughALinkKeepsTheLink` pass.
- [x] 7.3 A withdrawal removes the linked settings, state and keys files and their links; a broken link refuses
  with the client's file named. Done: `TestSettingsWithdrawalRemovesTheLinksAndTheirFiles` and
  `TestSettingsBrokenLinkRefusesAndCreatesNothing` pass.
- [x] 7.4 The checkpoint's invalidation and rollback follow its link. Done:
  `TestVerifiedCheckpointFollowsALinkAndItsInvalidationDropsIt` passes.
- [x] 7.5 A link that already leads nowhere is cleared by a removal and by a rollback to absence instead of
  refusing, so `Store.Commit` still invalidates a checkpoint whose target was removed outside AIGW. Done:
  `TestRemoveFollowingClearsALinkThatAlreadyLeadsNowhere` and `TestRestoreToAbsenceClearsALinkThatAlreadyLeadsNowhere`
  pass.
- [x] 7.6 The documents state the dangling case, which path a failure names, and that invalidating a checkpoint ends
  its link's life. Done: the design's non-goals and risks, the `file-writes` spec, and `openspec validate --strict`.
