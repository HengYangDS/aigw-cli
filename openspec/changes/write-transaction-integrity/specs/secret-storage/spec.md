## MODIFIED Requirements

### Requirement: Credential compensation is postimage-guarded

A failed credential mutation that became externally visible SHALL restore the exact preimage only while compensation
observes AIGW's own postimage. If compensation observes another writer's state, AIGW SHALL preserve it and report that
compensation was not applied. Successful cleanup SHALL leave no owned temporary file or partial Token; cleanup failure
SHALL retain the exact owned resource and original failure without claiming restoration.

#### Scenario: Durable replacement or deletion fails

- **WHEN** AIGW changes a credential slot but cannot prove the change durable
- **THEN** it applies guarded restoration of the exact preimage and cleanup of
  files owned by that attempt
- **AND** successful recovery restores the preimage and leaves no owned staging
  residue; failure reports the unresolved resource and every retained cause.

#### Scenario: The credential changes before compensation

- **WHEN** the current slot no longer equals AIGW's own postimage
- **THEN** compensation refuses to overwrite or delete the newer state
- **AND** the error identifies both the failed operation and the incomplete
  compensation.

#### Scenario: The backend choice changes before compensation

- **WHEN** a replacement must compensate after another writer changes the backend
  choice
- **THEN** compensation restores its unchanged credential in the original backend
  and credential kind
- **AND** preserves the newer backend choice and reports its compensation conflict.

#### Scenario: The reader entrypoint write fails after it reached disk

- **WHEN** installing the credential reader or its receipt fails to flush the
  folder after the file reached disk
- **THEN** the install removes the installed file it knows is there and restores
  a receipt it removed, reporting the flush failure and any cleanup failure
- **AND** a receipt removal that reached disk is not restored; the installed
  reader is removed with it.
