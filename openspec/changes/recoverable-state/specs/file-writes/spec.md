# file-writes Specification

## Purpose

State where a write to a file AIGW owns lands when its path is or crosses a symbolic link, what a removal leaves
behind, and what a rollback returns the path to, so that a file a person keeps in a dotfiles repository keeps
working as a link after AIGW writes it, loses it when AIGW withdraws it, and gets it back when that withdrawal is
compensated.

## ADDED Requirements

### Requirement: A rollback restores the symbolic link it found

A rollback SHALL return the path to the state its preimage recorded, including a symbolic link that stood there:
the link SHALL stand at the path again and the preimage's bytes SHALL be written to the file it names. A preimage
whose path was a link leading nowhere SHALL be restored as that link, with no file. A Token file is excepted: the
store's transaction removes and restores it as given.

#### Scenario: A rollback after a removal through a link

- **WHEN** a transaction removes a file AIGW owns through a symbolic link and its compensation later restores the
  preimage
- **THEN** the link SHALL stand at the path again, pointing where it did
- **AND** the file it names SHALL hold the bytes the preimage recorded.

#### Scenario: A rollback of a link that led nowhere

- **WHEN** the preimage recorded a symbolic link at the path whose file was already gone
- **THEN** the rollback SHALL restore the link and SHALL create no file.

#### Scenario: A rollback with no link at the path

- **WHEN** the preimage recorded a regular file, or no file
- **THEN** the rollback SHALL write the file or leave the path absent, as it does today.
