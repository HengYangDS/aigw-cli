# file-writes Specification

## Purpose

State where a write to a file AIGW owns lands when its path is or crosses a symbolic link, and what a removal
leaves behind, so that a file a person keeps in a dotfiles repository keeps working as a link after AIGW writes it
and AIGW's withdrawal removes it instead of leaving a stale copy or a link that leads nowhere.

## Requirements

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
file it names, and SHALL then remove the link left leading nowhere. A dangling link SHALL be removed when the preimage
recorded it, and refused as newer state otherwise. A Token file is excepted: the store removes it as given. A client
projection's removal on a resolved path is outside this requirement: Codex's and Hermes's leave the link as they find
it.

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

- **WHEN** a removal or a rollback to absence finds the path a symbolic link whose file is already gone, and the
  preimage recorded that link
- **THEN** it SHALL remove the link and SHALL NOT refuse, because there is nothing left to compare or take.

#### Scenario: A dangling link the preimage did not record

- **WHEN** a removal finds a symbolic link that leads nowhere at the path, and the preimage recorded a regular file
  or no file
- **THEN** the removal SHALL refuse as newer state and SHALL leave the link as it is.

### Requirement: A rollback restores the symbolic link it found

A rollback SHALL return the path to the state its preimage recorded, including a symbolic link that stood there: the
link SHALL stand at the path again and the preimage's bytes SHALL be written to the file it named, however many links
the path crossed. A preimage whose path was a link leading nowhere SHALL be restored as that link, with no file; that
link then refuses the next write at the path, as it did before. A Token file is excepted: the store's transaction
removes and restores it as given.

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

#### Scenario: A link stands where the postimage recorded a regular file

- **WHEN** a replacement's postimage recorded a regular file and a symbolic link to a file with the same bytes
  stands at the path when the rollback runs
- **THEN** the rollback SHALL leave the link as it is and SHALL report that newer state was not overwritten.

#### Scenario: A rollback with no link at the path

- **WHEN** the preimage recorded a regular file, or no file
- **THEN** the rollback SHALL write the file or leave the path absent, as it does today.

### Requirement: A replacement, a removal and a restored link are durable before AIGW reports them

After AIGW replaces a file it owns, removes one, removes a link left leading nowhere, or puts back the symbolic link a
rollback restores, it SHALL flush the folder holding the path to storage before it reports the operation as done. A
flush that fails SHALL be reported as that operation's failure, naming the path and the postimage the path now holds.

#### Scenario: The folder cannot be flushed after a replacement

- **WHEN** AIGW replaces an owned file and flushing the folder that holds it fails
- **THEN** the command SHALL report the write as failed with that error and name the path it replaced
- **AND** it SHALL NOT report the file as written.

#### Scenario: The folder cannot be flushed after a removal or a restored link

- **WHEN** AIGW removes an owned file, removes a link that already led nowhere, or restores the link a rollback
  put back, and flushing the folder fails
- **THEN** it SHALL report that operation as failed with that error.

#### Scenario: A failed flush after the change reached disk reports the installed state

- **WHEN** the folder flush fails after a replacement, a removal or a restored link reached disk
- **THEN** the operation SHALL report the state the path now holds as its postimage with the failure
- **AND** a caller that compensates SHALL restore or remove that postimage, not the preimage.

### Requirement: A replacement removes only its own temporary file

A replacement SHALL create its temporary file in the folder of the file it replaces and SHALL remove that file
when its own write fails; it SHALL NOT remove any other entry of the folder, including a regular file whose name
begins with `.aigw-write-`.

#### Scenario: A sibling staging file survives a replacement

- **WHEN** a regular file whose name begins with `.aigw-write-` stands in the folder of a file AIGW replaces
- **THEN** the replacement SHALL leave that file as it is
- **AND** the replaced file SHALL hold what AIGW wrote.

#### Scenario: A failed replacement removes its own temporary file

- **WHEN** a replacement fails before its temporary file is renamed over the target
- **THEN** its own temporary file SHALL be gone
- **AND** every other entry of the folder SHALL stay as it is.

### Requirement: A guarded write compares the preimage at the path it was given

A guarded replacement SHALL compare the file state at the path it was given, including the symbolic link that
stood there, before it follows the link to write the file it names. A link that names another file than the
preimage's, or a regular file where the preimage recorded a link, SHALL refuse as newer state and SHALL leave the
path and the file it names as they are.

#### Scenario: The link at the path changed after preparation

- **WHEN** a transaction prepared a write at a path that was a symbolic link and, before the write, the link
  names another file or a regular file stands at the path
- **THEN** the guarded write SHALL refuse and report that the preimage changed
- **AND** the link, the regular file and the files they name SHALL stay as they are.

#### Scenario: A guarded write through an unchanged link

- **WHEN** a guarded write runs at a symbolic link whose target and bytes still equal the preimage
- **THEN** the link SHALL stay a link, the file it names SHALL hold what AIGW writes
- **AND** the write SHALL report the postimage with the link's identity.

### Requirement: A path resolves its links before it removes parent segments

A path AIGW admits SHALL resolve the symbolic links that exist before it applies `..` segments, as the operating
system resolves the path, so that a link followed by `..` names a file in the folder the link names, not in the
folder that holds the link.

#### Scenario: A path crosses a link and then a parent segment

- **WHEN** a configured path contains a symbolic link followed by `..` and a name, and the link names a folder
  elsewhere
- **THEN** the admitted path SHALL name the file in the folder that the link names
- **AND** it SHALL NOT name a file in the folder that holds the link.

### Requirement: A blocked path is refused before an operation starts

A file path that a symbolic link leading nowhere or a file in the way blocks SHALL be refused before an operation
starts, with the same classification the operation itself would report.

#### Scenario: A file path is a link that leads nowhere

- **WHEN** a command checks a file path before an operation and the path is a symbolic link whose target is gone
- **THEN** the check SHALL refuse it as a broken symbolic link.
