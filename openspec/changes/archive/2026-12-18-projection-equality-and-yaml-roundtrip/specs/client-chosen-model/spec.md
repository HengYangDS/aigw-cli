## MODIFIED Requirements

### Requirement: A model chosen in Codex or Hermes is that client's selection

When Codex's or Hermes's own selection names another added model, and nothing else that AIGW owns in that client's
file changed, every command SHALL work from that model as the client's selection, matched by its exact ID with the
provider and protocol of Hermes's provider entry or of Codex's selection. A command that saves the configuration
SHALL record it only together with AIGW's record of the client's file; under every other requirement that is no
change of selection.

#### Scenario: The operator picks another listed model in Hermes

- **GIVEN** AIGW wrote several models into Hermes' catalog
- **WHEN** the operator selects another of them in Hermes and runs `aigw sync`
- **THEN** Hermes's selection SHALL name the matching `provider/model`
- **AND** Hermes SHALL keep the operator's choice
- **AND** other clients, credentials and Hermes sessions SHALL remain unchanged.

#### Scenario: The operator picks another model of the same provider in Codex

- **GIVEN** AIGW wrote a model into Codex's configuration
- **WHEN** the operator selects the ID of another added model of the same provider and protocol in Codex and runs
  `aigw sync`
- **THEN** Codex's selection SHALL name that model
- **AND** Codex SHALL keep the operator's model
- **AND** a following preview SHALL report no change.

#### Scenario: The pick is written in another spelling of the file's format

- **GIVEN** the operator writes the model in Codex's file as a TOML literal string, without spaces around the sign
  or with a comment after it, or in Hermes's file with the model or the provider as a quoted YAML scalar
- **WHEN** a command or a report reads the file
- **THEN** the choice SHALL be read, followed and recorded as the same pick in the spelling that AIGW writes
- **AND** files of one client that name the same model in different spellings SHALL count as selecting one model.

#### Scenario: A command changes the client's own settings

- **GIVEN** the operator selected another added model in Codex or Hermes
- **WHEN** a command changes another setting of that client, such as `aigw client edit` of its retry budget or its
  forwarding
- **THEN** the command SHALL succeed with its own change
- **AND** the client SHALL keep the operator's model, and the client's selection SHALL name it
- **AND** the edit SHALL be judged against the stored selection: `aigw client edit --direct` after a choice that
  ended the stored forwarding SHALL save the choice without that forwarding, report `changed` and name the followed
  selection, so that the stored model, picked again, does not forward again.

#### Scenario: An edit asks for what is stored already

- **GIVEN** no file of the client chose a model
- **WHEN** `aigw client edit` asks for settings that the stored selection of the client already has
- **THEN** it SHALL report that nothing changed
- **AND** it SHALL write neither the configuration, a client file nor AIGW's record of one.

#### Scenario: A command about something else records the choice

- **WHEN** a command saves a change that names nothing of the client whose model the operator chose
- **THEN** it SHALL record the choice as that client's selection
- **AND** it SHALL bring AIGW's record of that client's file to the chosen model, which the file keeps, and name
  the client among those whose files it wrote
- **AND** the earlier model, selected in the client again afterwards, SHALL be followed as any other choice.

#### Scenario: The chosen model's provider waits for a Token

- **WHEN** the provider of the chosen model has no Token that AIGW can use and a command saves the configuration
- **THEN** it SHALL record the choice as that client's selection, and bring AIGW's record of the client's file to
  it without writing the file, the catalog or a credential reader
- **AND** `aigw status` and every list and view SHALL name the chosen model for that client, and the client as
  waiting for the Token of its selection's provider
- **AND** the synchronization after the Token is stored SHALL write the file, with the selection that the record
  names.

#### Scenario: Codex has several files

- **WHEN** one or more of Codex's files name the same other added model and the others show the recorded one
- **THEN** that model SHALL be Codex's selection, `aigw status` and `aigw check` SHALL report Codex as configured,
  and a command that records it SHALL write it to every file
- **AND** files that name different models SHALL be followed by no command; a command that writes them SHALL fail
  with the step that restores the recorded selection.

#### Scenario: Every list and view names the model that the client uses

- **GIVEN** a client whose file selects a model whose provider has no Token that AIGW can use
- **WHEN** `aigw client list`, `aigw model list`, `aigw model show`, `aigw provider list` or `aigw provider show` runs
- **THEN** it SHALL name the chosen model as that client's, as `aigw status` does, and not the stored selection
- **AND** it SHALL save nothing and write no client file.

#### Scenario: The removal guards see the chosen model as the selection

- **WHEN** a command would remove the chosen model, its provider, or the protocol or endpoint that the choice runs
  on, with or without `--dry-run`
- **THEN** it SHALL be refused with the client and the model named and a step that selects a model for the client
- **AND** configuration and client files SHALL remain unchanged
- **AND** removing the model that the stored selection named before SHALL record the choice in the same transaction,
  name no step back to a model that is gone, and leave the client's file as it is while its Token is missing
- **AND** a withdrawal of that client and an explicit selection for it SHALL NOT be refused for the choice
- **AND** while a file of the client is refused, so that the choice cannot be recorded, removing the model that the
  stored selection names SHALL be refused with that file's own refusal and its step, and not with a validation
  message about the removed model.

#### Scenario: A command changes the settings of a client whose provider has no Token

- **GIVEN** the operator selected in Hermes a model whose provider has no Token that AIGW can use
- **WHEN** a command changes another setting of that client, such as `aigw client edit hermes --via` or `--target`
- **THEN** an edit that drops one of the client's configuration files SHALL withdraw AIGW's settings and record
  from each dropped file, which needs no Token, and SHALL end as it ends with the Token
- **AND** an edit that names the files that the client has, or adds one, SHALL be saved on the chosen model, which
  the command's result names, and the client's file SHALL be left as it is: nothing is dropped, and AIGW's record
  of each file follows what the file shows without a Token
- **AND** the synchronization after the Token is stored SHALL write the file with what the edit saved.

#### Scenario: Another file of the client cannot be written

- **WHEN** a command that names nothing of the client saves while another of that client's files is missing or
  refused
- **THEN** the command SHALL succeed as it does without the choice
- **AND** it SHALL leave the choice in the client's file alone, with the stored selection and AIGW's record of the
  file as they were
- **AND** it SHALL do so whether or not the chosen model's provider has a Token that AIGW can use.

#### Scenario: A command that names the client meets a file that is refused

- **GIVEN** a client's file chose another added model while another of that client's files is missing, has no
  readable record, was edited outside, or selects a different model
- **WHEN** a command that names that client runs, such as `aigw sync` or `aigw client edit` for it
- **THEN** the command SHALL be refused with the step that the refused file gives, and nothing SHALL change
- **AND** it SHALL be refused alike whether or not the client's provider has a Token that AIGW can use.

#### Scenario: The record follows the file at every commit

- **GIVEN** a client's file selects a model that AIGW's record of that file does not name, and nothing else that
  AIGW owns in the file changed
- **WHEN** any command commits, whether or not it names that client or writes that client's file
- **THEN** AIGW's record of the file SHALL name the model that the file selects when the command ends
- **AND** this SHALL hold when the file selects the model that the configuration already stores, as after a
  selection that waited for its Token while the operator picked that model in the client
- **AND** a later pick of the model that the record named before SHALL be followed as a choice.

#### Scenario: Any command after a choice

- **WHEN** a command that neither selects a model for that client nor rolls the configuration back runs after such
  a choice
- **THEN** it SHALL NOT fail or refuse because of the choice, at any depth of `aigw check`
- **AND** a check of every client that passes SHALL write its verified snapshot.

#### Scenario: A client is withdrawn after a choice

- **GIVEN** AIGW's record of each of the client's files is in place
- **WHEN** the operator runs `aigw client disable` for that client, or `aigw self uninstall`
- **THEN** AIGW SHALL withdraw its settings from the client's file, the selection included, as from a file that shows
  the recorded model
- **AND** it SHALL do so whether or not the chosen model's provider has a Token that AIGW can use, and remove its
  record of the file.

#### Scenario: Other managed settings changed

- **WHEN** a managed Hermes provider entry, endpoint or credential command, the address or mode of Hermes's own
  selection, or Codex's provider selection, provider table, scheduler, catalog or credential command changed outside
  AIGW, with or without a model change
- **THEN** no command SHALL follow that client's model
- **AND** a command that would write that client's files SHALL refuse without changing configuration or client
  files.

#### Scenario: A dropped file does not hold back a retained file's record

- **GIVEN** a client keeps one configured file and the transition drops another whose record is missing or unreadable
- **WHEN** a command commits without writing that client's files
- **THEN** AIGW's record of the retained file SHALL follow the selection its file shows
- **AND** the dropped file's record SHALL play no part in that decision.

#### Scenario: A dropped file is withdrawn while the client waits for its program

- **WHEN** a transition drops one of a client's files while the client's program is not installed
- **THEN** the dropped file SHALL be restored to what it held before AIGW wrote it, record and all
- **AND** the files that the client keeps SHALL wait for its program.

#### Scenario: Adoption validates each file against its own recorded model

- **GIVEN** one of Codex's files selects another added model while its record names a different model from the records of the other files
- **WHEN** aigw resolves the client's followed selection
- **THEN** it SHALL validate that file against its own record, and treat that record as the followed model
- **AND** a record of any file that cannot be read SHALL be refused by its path, not taken for no record.

### Requirement: A file of Codex or Hermes is one file however its path is spelled

Every decision of a command about which of Codex's or Hermes's configuration files it keeps, drops or adds SHALL
compare files by one judgement: two configured paths that both exist SHALL name one file when the operating system
reports one file, and otherwise when they resolve to the same path. A file kept in another spelling SHALL NOT be
treated as dropped, with or without the provider's Token.

#### Scenario: A rollback meets the file in another spelling

- **WHEN** the configuration that a rollback restores names a client's file by a symbolic link and the current one
  names it by its resolved path, or the reverse, and the provider's Token is not stored
- **THEN** the rollback SHALL keep that file as the client's file and SHALL NOT remove AIGW's settings or record from it
- **AND** a model that the person chose in that file SHALL be treated as it is when both name the file alike.

#### Scenario: An edit names the file in another spelling

- **WHEN** `aigw client edit <client> --target` names the file that the client already has, in another spelling
- **THEN** the edit SHALL end the same way with the provider's Token and without it.

#### Scenario: A file that does not exist yet

- **WHEN** a configured path names no existing file
- **THEN** it SHALL name the same file as another path only when their deepest existing folders are one folder by
  the operating system and the names below those folders are equal
- **AND** a path through a linked folder, or through the folder named in another case on a volume that ignores case,
  and the path through the folder itself SHALL name the same file.

#### Scenario: Hermes's file is a symbolic link

- **WHEN** Hermes's configuration file is a symbolic link to a file elsewhere and a command writes it
- **THEN** the link SHALL stay a link and the file it names SHALL hold what AIGW writes.

#### Scenario: Codex's file is a symbolic link

- **WHEN** Codex's configuration file is a symbolic link to a file elsewhere and AIGW reads or writes its model catalog or its record
- **THEN** the catalog beside the resolved file SHALL be the one that AIGW reads and writes
- **AND** a record left beside the link SHALL be kept and migrated beside the resolved file, the migration reported as an update.
