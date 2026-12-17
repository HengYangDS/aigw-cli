## MODIFIED Requirements

### Requirement: Portable installation describes its own current files

`aigw self status` SHALL describe the invoked portable program from current
files without mutation, credential reads, valid configuration, or executing a
retained program. Versioned JSON SHALL bind absolute command and payload paths,
version, size, and SHA-256. A rollback copy SHALL use the same identity model;
absence SHALL be explicit. Unreadable or nonregular files SHALL fail at their
boundary. No persisted registry or checkout-only receipt SHALL supply the
result.

#### Scenario: Observe an installed program without source or configuration

- **GIVEN** a portable installation outside its source checkout
- **AND** the configuration is absent or malformed
- **WHEN** the operator runs `aigw self status --json`
- **THEN** it reports the current program's file identity without modifying any
  file, reading credentials or starting a client
- **AND** a missing rollback copy is represented as `null`.

#### Scenario: Observe program replacement and rollback

- **WHEN** the operator observes an installation after update or rollback
- **THEN** the result reflects the files actually present at those paths
- **AND** install, update, rollback, uninstall and observation use one rollback
  path rule rather than parallel naming implementations.

#### Scenario: A rollback path needs a folder

- **WHEN** install, update, rollback or uninstall receives a program path
  without a `/` or `\` separator
- **THEN** it SHALL refuse that path rather than place a rollback copy in the
  working directory
- **AND** observation SHALL make the path absolute before it derives the
  rollback copy.

### Requirement: Program commands preview their effect

`aigw self install`, `aigw self update` and `aigw self uninstall` with
`--dry-run` SHALL report the program file, the version and the rollback copy
that they would write or remove. `aigw self update --dry-run` SHALL read only
public release metadata, and SHALL NOT download, verify or run an archive or
change a Keychain item. `aigw self rollback --dry-run` SHALL report the retained
program, its version and the configuration file that it would stage.

#### Scenario: An update is previewed

- **WHEN** `aigw self update --dry-run` runs while a newer release is available
- **THEN** it SHALL report the installed and the newer version
- **AND** no file, rollback copy or Keychain item SHALL change.

#### Scenario: An uninstall is previewed

- **WHEN** `aigw self uninstall --dry-run` runs
- **THEN** it SHALL report the program file and the rollback copy that it would
  remove
- **AND** both SHALL remain
- **AND** when the withdrawal would leave no client enabled, it SHALL name the
  reader folder and the owned reader pairs it would remove.

#### Scenario: A program rollback is previewed

- **WHEN** `aigw self rollback --dry-run` runs
- **THEN** it SHALL report the retained program, its version and the
  configuration file that it would stage, without running that program
- **AND** no file or Keychain item SHALL change.

#### Scenario: An uninstall meets a directory

- **WHEN** `aigw self uninstall` runs, with or without `--dry-run`, and its
  program path or its rollback copy's path holds a directory
- **THEN** it SHALL refuse before it withdraws any client or removes any file.

#### Scenario: The program path is a dangling symbolic link

- **WHEN** `aigw self uninstall` runs, with or without `--dry-run`, and the
  running executable, its program path, is a symbolic link that leads nowhere
- **THEN** the preview SHALL name that path among the files it removes, and the
  uninstall's JSON SHALL report `program_found` as true
- **AND** uninstalling SHALL remove the link.

#### Scenario: An uninstall without a configuration is previewed

- **WHEN** `aigw self uninstall --dry-run` runs and no configuration exists
- **THEN** it SHALL preview the withdrawal from each client file that AIGW can
  locate without the configuration, the files the program removal would change,
  and the readers it would remove
- **AND** it SHALL change no file and create no configuration.
