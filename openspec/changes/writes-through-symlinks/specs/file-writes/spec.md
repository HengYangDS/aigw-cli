# file-writes Specification

## Purpose

State where a write to a file AIGW owns lands when its path is or crosses a symbolic link, so that a file a person
keeps in a dotfiles repository keeps working as a link after AIGW writes it.

## ADDED Requirements

### Requirement: A write follows a symbolic link to the file it names

A write to a file AIGW owns SHALL follow a symbolic link and write the file the link names; the link SHALL stay a
link. A path that leads nowhere, or a part of it through a regular file, SHALL refuse the write, naming the path as
given, and SHALL create nothing in its place. A Token file is excepted: the credential store refuses a link, as
`secret-storage` states.

#### Scenario: Claude Code's settings are a symbolic link

- **WHEN** Claude Code's settings file is a symbolic link to a file elsewhere and a command writes the settings
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes
- **AND** the next command SHALL find no change that it did not make.

#### Scenario: Claude Desktop's configuration library is a symbolic link

- **WHEN** Claude Desktop's configuration library is a symbolic link to a folder or file elsewhere and a command
  writes it
- **THEN** the link SHALL stay a link and what it names SHALL hold what AIGW writes.

#### Scenario: The configuration or its backup is a symbolic link

- **WHEN** the configuration file or the backup beside it is a symbolic link and a command writes it
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes.

#### Scenario: The link leads nowhere

- **WHEN** a file AIGW owns is a symbolic link that leads nowhere and a command writes it
- **THEN** the command SHALL refuse, SHALL name the path as given as a `broken symbolic link`, and SHALL create no
  file in its place.

#### Scenario: A Token file is a symbolic link

- **WHEN** a Token file's path is a symbolic link
- **THEN** the credential store SHALL refuse it as `secret-storage` states, whatever this requirement says of other
  files.
