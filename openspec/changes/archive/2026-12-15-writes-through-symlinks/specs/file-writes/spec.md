# file-writes Specification

## Purpose

State where a write to a file AIGW owns lands when its path is or crosses a symbolic link, and what a removal
leaves behind, so that a file a person keeps in a dotfiles repository keeps working as a link after AIGW writes it
and AIGW's withdrawal removes it instead of leaving a stale copy or a link that leads nowhere.

## ADDED Requirements

### Requirement: A write follows a symbolic link to the file it names

A write to a file AIGW owns SHALL follow a symbolic link and write the file the link names; the link SHALL stay a
link. A path that leads nowhere, or a part of it through a regular file, SHALL refuse the write, naming the path as
given, and SHALL create nothing in its place. A Token file is excepted: the credential store refuses a link, as
`secret-storage` states.

#### Scenario: A Claude Code settings file is a symbolic link

- **WHEN** Claude Code's settings file, its ownership state or its keys record is a symbolic link to a file elsewhere
  and a command writes it
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes
- **AND** the next command SHALL find no change that it did not make.

#### Scenario: Claude Desktop's configuration library file is a symbolic link

- **WHEN** Claude Desktop's configuration library file is a symbolic link to a file elsewhere and a command writes it
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes.

#### Scenario: The configuration, its backup or the verified checkpoint is a symbolic link

- **WHEN** the configuration file, the backup beside it or the verified checkpoint is a symbolic link and a command
  writes it
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes
- **AND** a rollback to content that existed before SHALL restore it through the same link without replacing the
  link, while the link still resolves.

#### Scenario: The link leads nowhere

- **WHEN** a file AIGW owns is a symbolic link that leads nowhere and a command writes it
- **THEN** the command SHALL refuse, SHALL name the path as given as a `broken symbolic link`, and SHALL create no
  file in its place.

#### Scenario: A Token file is a symbolic link

- **WHEN** a Token file's path is a symbolic link
- **THEN** the credential store SHALL refuse it as `secret-storage` states, whatever this requirement says of other
  files.

### Requirement: A removal follows the same link, and the link goes with the file it names

A removal of a file AIGW owns, or a rollback to absence, SHALL follow a symbolic link at the path, SHALL remove the
file it names, and SHALL then remove the link left leading nowhere. A link that already leads nowhere SHALL be
removed, not refused; its file is gone. A Token file is excepted: the store removes it as given. A removal a
client's projection performs on a path it already resolved is outside this requirement: Codex's and Hermes's leave
the configured link as they find it.

#### Scenario: A withdrawal removes a linked settings file

- **WHEN** a withdrawal or an uninstall removes Claude Code's settings file, its ownership state or its keys record,
  and that path is a symbolic link
- **THEN** the file the link names SHALL be gone
- **AND** the link SHALL be gone.

#### Scenario: A rollback to absence behind a link

- **WHEN** a command rolls back a write whose file did not exist before, and the path is a symbolic link
- **THEN** the file the link names SHALL be gone
- **AND** the link SHALL be gone.

#### Scenario: A verified checkpoint is invalidated

- **WHEN** the configuration a verified checkpoint belongs to changes and the checkpoint's path is a symbolic link
- **THEN** the file the link names SHALL be gone, so no stale checkpoint is left
- **AND** the link SHALL be gone
- **AND** a rollback after that SHALL write the checkpoint at the configured path, because the link is gone.

#### Scenario: The link already leads nowhere

- **WHEN** a removal or a rollback to absence finds the path a symbolic link whose file is already gone
- **THEN** it SHALL remove the link and SHALL NOT refuse, because there is nothing left to compare or take.
