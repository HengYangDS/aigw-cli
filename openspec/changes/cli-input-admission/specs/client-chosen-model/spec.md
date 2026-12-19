## MODIFIED Requirements

### Requirement: A rollback names the selections that it restores

`aigw config rollback` SHALL restore each client's selection as the restored configuration holds it, and SHALL name
with the model that it replaces each stored selection that it changes to another model than the client's file
shows, as `selections` in JSON and a section in human output, in its preview and result. A restored selection of the
model that the client's file shows SHALL be a followed selection. A rollback refused before it writes SHALL pass on
the refusal's Fix.

#### Scenario: A rollback over a model chosen in Codex

- **GIVEN** the operator chose another added model in Codex after the configuration that a rollback restores
- **WHEN** `aigw config rollback` runs, or its preview
- **THEN** it SHALL name Codex, the selection that it restores and the chosen model that this replaces
- **AND** the run SHALL write the restored selection to Codex's file, and the preview SHALL write nothing.

#### Scenario: A rollback changes the protocol of a selection

- **WHEN** the restored configuration selects the same model for a client on another protocol than the current
  selection
- **THEN** the selection SHALL carry the restored protocol as `protocol` and the current one as
  `replaces_protocol`
- **AND** human output SHALL name each protocol after its model, as
  `<model> (<protocol>), in place of <model> (<protocol>)`.

#### Scenario: A rollback meets the model that the client's file shows

- **GIVEN** a client's file selects a model whose provider has no Token that AIGW can use
- **WHEN** a rollback runs and the restored configuration selects that model for the client
- **THEN** it SHALL record the choice, bring AIGW's record of the file to it without writing the file, and name it
  as a followed selection, not among `selections`
- **AND** the model that the record named before, selected in the client again, SHALL be a choice that a later
  synchronization keeps.

#### Scenario: A rollback restores another model while the client waits for a Token

- **GIVEN** a client's file selects a model of its own and the client waits for the Token of its selection's provider
- **WHEN** a rollback restores another model for it
- **THEN** the model chosen in the client SHALL stay in its file
- **AND** the rollback SHALL save the restored selection as that client's, waiting for its Token, name it with the
  chosen model that it replaces, and bring AIGW's record of the file to what the file shows
- **AND** when the restored configuration holds the client on other files, every file that it drops SHALL be
  restored to what it held before AIGW wrote it, record and all, whether or not the client's provider has a Token
  that AIGW can use: a file that the client no longer has cannot keep AIGW's settings, and its withdrawal needs
  none
- **AND** the synchronization after the Token is stored SHALL write the restored selection.

#### Scenario: A rollback restores a client without a selection

- **WHEN** the restored configuration selects no model for a client that has one now
- **THEN** the entry SHALL carry `client` and `replaces` and omit `model`.

#### Scenario: A rollback restores the model that the client chose

- **GIVEN** the client's file chose the model that the restored configuration selects for that client, while the
  stored configuration selects another
- **WHEN** the operator runs `aigw config rollback`
- **THEN** the restored selection SHALL be stored and AIGW's record of the file SHALL name it
- **AND** when another of the client's files is refused the rollback SHALL be refused with that file's step, with
  or without a Token, and SHALL NOT report success while the replaced selection stays stored.

#### Scenario: A rollback meets a model that AIGW has not added

- **WHEN** a rollback would write a client's file whose selection names a model that AIGW has not added
- **THEN** the rollback and its preview SHALL fail with the Fix that restores the recorded selection
- **AND** configuration and client files SHALL remain unchanged.

### Requirement: A Token that its store cannot observe makes its clients wait

Every command SHALL judge a provider's Token as usable, absent, or not observable, in one place. A Token that cannot
be observed SHALL count as an absent one for each client that uses it: a command SHALL end as it ends when that Token
is absent, so a command that changes several clients SHALL NOT be refused for it, and the result SHALL name the
store's failure and the fix that the failure names for itself.

#### Scenario: Another provider's Token file is refused

- **GIVEN** Hermes selects a model of one provider and AIGW has models of a second provider whose Token file the file
  store refuses
- **WHEN** a command synchronizes Hermes
- **THEN** Hermes SHALL be written for its selection without the second provider's models, as for a provider without
  a Token
- **AND** AIGW's record of Hermes's file SHALL name the model that the file selects.

#### Scenario: The selected provider's Token cannot be observed

- **GIVEN** the store cannot tell whether the selected provider's Token is there, as a locked keychain cannot
- **WHEN** `aigw sync` or its preview runs
- **THEN** the client SHALL wait for its Token as it does when the Token is absent, the other clients SHALL be
  synchronized, and the result SHALL name the store's failure and its fix
- **AND** the command SHALL end as it ends when that Token is absent.

#### Scenario: A client waits for its Token

- **GIVEN** a selected client's provider has no Token that AIGW can use, absent or not observable
- **WHEN** `aigw sync` runs
- **THEN** the result SHALL say that the client's files wait for its Token and SHALL NOT say that the client
  configuration is aligned.

#### Scenario: A waiting client's sync preview names the reason

- **GIVEN** an enabled client waits for its Token while the configuration is not deferred
- **WHEN** `aigw sync --dry-run` plans no client file change
- **THEN** the preview SHALL say that no client file changes until a waiting client's Token is stored
- **AND** SHALL NOT say that no client file needs changing.
