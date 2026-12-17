## ADDED Requirements

### Requirement: A replacement, a removal and a restored link are durable before AIGW reports them

After AIGW replaces a file it owns, removes one, removes a link left leading nowhere, or puts back the symbolic
link a rollback restores, it SHALL flush the folder that holds the path to storage before it reports the operation
as done. A flush that fails SHALL be reported as that operation's failure, naming the path the operation was asked
to change.

#### Scenario: The folder cannot be flushed after a replacement

- **WHEN** AIGW replaces an owned file and flushing the folder that holds it fails
- **THEN** the command SHALL report the write as failed with that error and name the path it replaced
- **AND** it SHALL NOT report the file as written.

#### Scenario: The folder cannot be flushed after a removal or a restored link

- **WHEN** AIGW removes an owned file, removes a link that already led nowhere, or restores the link a rollback
  put back, and flushing the folder fails
- **THEN** it SHALL report that operation as failed with that error.

### Requirement: A leftover staging file is cleared by the next write

Before a replacement creates its temporary file, it SHALL remove each regular file in the target's folder whose
name begins with `.aigw-write-`, the name an interrupted write of AIGW leaves behind, and SHALL leave every other
entry of the folder as it is, including a link or a folder with that name. A failure to remove one SHALL fail the
replacement before it writes anything.

#### Scenario: An interrupted write left a staging file

- **WHEN** a `.aigw-write-` regular file stands in the folder of a file AIGW is about to replace
- **THEN** the replacement SHALL remove it
- **AND** a file of another name, a link named `.aigw-write-…` and a folder named `.aigw-write-…` SHALL stay as
  they are.
