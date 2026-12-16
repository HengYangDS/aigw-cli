# file-writes Specification

## Purpose

State where a write to a file AIGW owns lands when its path is or crosses a symbolic link, what a removal leaves
behind, and what a rollback returns the path to, so that a file a person keeps in a dotfiles repository keeps
working as a link after AIGW writes it, loses it when AIGW withdraws it, and gets it back when that withdrawal is
compensated.

## ADDED Requirements

### Requirement: A rollback restores the symbolic link it found

A rollback SHALL return the path to the state its preimage recorded, including a symbolic link that stood there:
the link SHALL stand at the path again and the preimage's bytes SHALL be written to the file it named, however many
links the path crossed. A preimage whose path was a link leading nowhere SHALL be restored as that link, with no
file; that link then refuses the next write at the path, as it did before. A Token file is excepted: the store's
transaction removes and restores it as given.

#### Scenario: A rollback after a removal through a link

- **WHEN** a transaction removes a file AIGW owns through a symbolic link and its compensation later restores the
  preimage
- **THEN** the link SHALL stand at the path again, pointing where it did
- **AND** the file it names SHALL hold the bytes the preimage recorded.

#### Scenario: A rollback of a link that led nowhere

- **WHEN** the preimage recorded a symbolic link at the path whose file was already gone
- **THEN** the rollback SHALL restore the link and SHALL create no file.

#### Scenario: A rollback refuses state written after the removal

- **WHEN** the file the link named holds bytes other than the preimage's and other than the removal's postimage,
  or the path holds a link or a file that the preimage did not record
- **THEN** the rollback SHALL leave that state as it is and SHALL report that newer state was not overwritten.

#### Scenario: A rollback with no link at the path

- **WHEN** the preimage recorded a regular file, or no file
- **THEN** the rollback SHALL write the file or leave the path absent, as it does today.

## MODIFIED Requirements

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
- **AND** a rollback after that SHALL restore the link and write the checkpoint at the file it named.

#### Scenario: The link already leads nowhere

- **WHEN** a removal or a rollback to absence finds the path a symbolic link whose file is already gone
- **THEN** it SHALL remove the link and SHALL NOT refuse, because there is nothing left to compare or take.
