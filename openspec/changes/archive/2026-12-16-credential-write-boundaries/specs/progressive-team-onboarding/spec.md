## MODIFIED Requirements

### Requirement: Setup has one explicit commit boundary

Setup SHALL own configuration, credential slots, backend selection, client
configuration files, verified snapshots, locks, and temporary files as one
transaction until persistence and every participating client configuration file
succeed. A configuration write SHALL NOT establish completion. Failure SHALL
compensate only unchanged postimages, preserve concurrent user changes, and
report the original cause plus unresolved resources. Presentation SHALL remain
outside the transaction.

#### Scenario: Setup fails before commit

- **WHEN** guided or team-file setup fails before the configuration and every
  selected client's configuration file are written, including after the
  configuration file is written
- **THEN** compensation restores unchanged owned preimages and removes that
  attempt's new resources wherever recovery succeeds, except a Token, and the
  backend choice that holds it, that `secret-storage`'s "A Token stays while a
  client file may still read it" keeps
- **AND** any failed recovery or concurrent postimage conflict remains explicit
  without overwriting newer user state or claiming complete restoration.

#### Scenario: Setup output fails after commit

- **WHEN** setup commits configuration, credentials, backend selection, and
  client configuration files but result rendering fails
- **THEN** the committed product state remains available
- **AND** the command reports only the output failure rather than claiming that
  setup was rolled back.
