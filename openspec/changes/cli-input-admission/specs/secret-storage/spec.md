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

#### Scenario: The report of an incomplete rollback

- **WHEN** a command that stored a Token then fails to save its configuration
  and the credential rollback does not complete
- **THEN** the report SHALL say that the credential rollback did not complete
- **AND** SHALL NOT claim where the Token stays stored.

### Requirement: Interactive Token input is never echoed

A prompt for a Token or balance token at an interactive terminal SHALL read it
with terminal echo disabled in every prompt mode, including the accessible mode
that `NO_COLOR` or `AIGW_ACCESSIBLE` selects, and SHALL NOT write it to the
prompt output. Such input that is not an interactive terminal SHALL be read
without being written to the prompt output.

#### Scenario: An accessible prompt reads a Token at a terminal

- **WHEN** `NO_COLOR` or `AIGW_ACCESSIBLE` selects accessible prompts and the
  operator types a Token at an interactive terminal
- **THEN** the terminal does not echo the Token
- **AND** the prompt output contains only the prompt label and a line ending.

#### Scenario: An accessible prompt reads a Token from a pipe

- **WHEN** accessible prompts read a Token from standard input that is not a
  terminal
- **THEN** the Token is read as one line
- **AND** the prompt output does not contain it.

#### Scenario: A balance token is prompted at a terminal

- **WHEN** `aigw provider edit <provider> --balance-user-id <id>` runs with
  `--balance-token-stdin` at an interactive terminal
- **THEN** it prompts for the balance token with terminal echo disabled
- **AND** the prompt output contains only the prompt label and a line ending.

#### Scenario: A hidden Token prompt keeps the input as typed

- **WHEN** the operator types a Token at a hidden prompt
- **THEN** the value SHALL be kept as typed without trimming
- **AND** an empty value SHALL be refused as an empty token, and a character
  outside visible ASCII SHALL be refused as a Token that must contain one
  visible ASCII value.
