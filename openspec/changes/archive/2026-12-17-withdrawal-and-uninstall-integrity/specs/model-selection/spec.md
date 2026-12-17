## MODIFIED Requirements

### Requirement: Disabling a client withdraws only what AIGW wrote

`aigw client disable` SHALL withdraw, through its guarded transaction, only
that client's AIGW-owned configuration and the snapshot it makes stale.
`aigw self uninstall` SHALL first withdraw every client, with or without a
configuration, then remove the program; a refusal stops it before any file is
removed. Both SHALL keep the configuration, Tokens, other clients and
neighboring user state. A withdrawal leaving none enabled SHALL remove its
owned readers as `credential-continuity` requires.

#### Scenario: Disable one client

- **WHEN** an operator disables one enabled client
- **THEN** only that client's AIGW-owned configuration and ownership state are
  withdrawn
- **AND** the other clients, the configuration, credentials and user-authored
  client settings remain unchanged
- **AND** the stale verified snapshot is absent.

#### Scenario: A user extends settings created by AIGW

- **GIVEN** AIGW created a previously absent client settings file
- **AND** the user later added fields outside AIGW's ownership
- **WHEN** the client is disabled or the portable program is uninstalled
- **THEN** those user fields remain and only AIGW-owned fields are withdrawn
- **AND** the file is deleted only when withdrawal leaves it empty.

#### Scenario: Uninstall the portable program

- **WHEN** an operator runs `aigw self uninstall` with one or more enabled
  clients
- **THEN** AIGW's content in every client configuration file is withdrawn
  before the executable and its rollback copy are removed
- **AND** the configuration, credentials, neighboring user state and the
  configuration backup remain available, the backup only as an explicit
  rollback source
- **AND** no verified snapshot continues to claim the withdrawn files.

#### Scenario: Uninstall without a configuration

- **WHEN** an operator runs `aigw self uninstall` and no configuration exists
- **THEN** AIGW SHALL withdraw its content from each client file that it can
  locate without the configuration before the program is removed
- **AND** it SHALL NOT create a configuration
- **AND** a client file that holds none of AIGW's content SHALL remain
  unchanged.

#### Scenario: Uninstall reports what it withdrew

- **WHEN** `aigw self uninstall` succeeds
- **THEN** its success line SHALL say that AIGW's client settings were removed
  only when at least one client file changed
- **AND** when no client file changed it SHALL say that no AIGW client settings
  were found.

#### Scenario: A refused withdrawal stops an uninstall

- **WHEN** the withdrawal in `aigw self uninstall` refuses
- **THEN** the uninstall SHALL stop before removing any program file and SHALL
  report the refusal naming its file.

## ADDED Requirements

### Requirement: A withdrawal without a selection knows the model it projected

Claude Code's withdrawal without a selected model, as `aigw self uninstall`
without a configuration runs it, SHALL accept a top-level `model` the user
changed after projection only when AIGW's record of owned settings holds the
model the projection recorded with its digest and substituting it for the
current model reproduces the managed digest. Otherwise the withdrawal SHALL
refuse the setting as changed outside AIGW.

#### Scenario: Projection records the model it projected

- **WHEN** AIGW projects Claude Code with a selected model
- **THEN** the record of owned settings SHALL hold that model with the digest
  of its encoded JSON value
- **AND** a projection with no model SHALL remove that entry.

#### Scenario: Uninstall keeps the user's later model preference

- **GIVEN** AIGW projected Claude Code with a selected model and recorded it in
  the record of owned settings
- **AND** the user later changed Claude Code's top-level `model`
- **WHEN** Claude Code is withdrawn without a configuration
- **THEN** the withdrawal SHALL remove AIGW's content and keep the user's `model`
- **AND** the record of owned settings SHALL be removed when no entry remains.

#### Scenario: A missing or altered recorded model refuses a changed model

- **GIVEN** the record of owned settings holds no projected model, or its digest
  does not match the model it records
- **AND** the user changed Claude Code's top-level `model` after projection
- **WHEN** Claude Code is withdrawn without a configuration
- **THEN** the withdrawal SHALL refuse, naming the managed Claude settings
  changed outside AIGW
- **AND** the settings file SHALL stay unchanged.
