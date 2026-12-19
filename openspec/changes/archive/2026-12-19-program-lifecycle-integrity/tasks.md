# Tasks

## 1. Archive identity and size limits

- [x] 1.1 `internal/program/artifact` verifies and extracts from one descriptor; archive entries over 128 MiB and
      reads past the limit are errors. Done: `TestReadProgramExtractsFromTheDescriptorItVerified` and
      `TestExtractBinaryRejectsEntryLargerThanTheLimit` pass.
- [x] 1.2 Signer and signature parsing accept exactly one key among blank/comment lines and one bare signature
      block. Done: `TestVerifySignatureAcceptsOneKeyAmongBlankAndCommentLines` and
      `TestVerifySignatureRejectsTwoSignatureBlocks` pass.

## 2. Replacement and admission

- [x] 2.1 Replacement stages beside the target, activates, then rotates the backup; a failed rotation keeps the
      replaced program and names it. Done: `TestProgramReplacementKeepsReplacedProgramOnFailedBackup` and
      `TestRollbackReportsBackupThatCannotBeReplaced` pass.
- [x] 2.2 Portable admission refuses non-regular files and the reserved rollback name, resolves links before
      cleaning `..`, and refuses a link to the same program. Done: FIFO, traversal, reserved-name and link tests in
      `internal/program` pass.
- [x] 2.3 Ownership checks the entry path with its parent resolved and compares layout names without case. Done:
      `TestPortableOwnershipChecksTheEntryPathAndLayoutCase` passes.

## 3. Self commands and release failures

- [x] 3.1 `self install` takes the configuration lock; `self uninstall` refuses empty `--path` and the active
      configuration path; rollback preview refuses a non-regular retained program; status reports byte sizes.
      Done: CLI and self tests pass.
- [x] 3.2 Release-source classification, asset URL and size limit, no-release error and matrix read error. Done:
      `internal/program` update, github, preview and matrix tests pass.

## 4. Specifications and verification

- [x] 4.1 Delta specs modify `program-lifecycle` and `command-line`; `openspec validate
program-lifecycle-integrity --strict` passes.
- [x] 4.2 `mise run check` and `ethos prove --full` pass on the change head. Done: `mise run check`
      passed on 1da8440b9; the full proof runs on the archived head.
