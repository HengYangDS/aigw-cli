# client-chosen-model Specification

## Purpose

Define what a model that a person chooses inside Codex or Hermes means to every AIGW command: when it becomes that
client's selection, how AIGW's record of the client's file follows it, how commands and reports name it, and where
AIGW refuses to follow it.

## Requirements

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

### Requirement: Commands and reports name a followed selection

A command that records a followed selection, its preview, `aigw status`, `aigw check` and bare `aigw` SHALL name each
model that they follow from a client's own file, the selection that AIGW held before, and the command that selects
that one again. JSON documents SHALL carry them as `followed_selections`; human output SHALL name them in a section
ahead of the next step. A report SHALL write nothing, and any other command SHALL name none.

#### Scenario: A saving command names what it recorded

- **GIVEN** the operator selected another added model in Codex
- **WHEN** a command saves the configuration
- **THEN** its result SHALL name Codex, the followed model, the earlier selection and
  `aigw use codex <provider/model>` for the earlier one
- **AND** a later command SHALL name nothing, because the selection is recorded.

#### Scenario: A preview names what the run would record

- **WHEN** such a command runs with `--dry-run`
- **THEN** its preview SHALL name the same followed selection
- **AND** configuration and client files SHALL remain unchanged.

#### Scenario: Status and check after a choice

- **GIVEN** the operator selected another added model in Codex or Hermes
- **WHEN** `aigw status` or `aigw check <client> --depth local` runs
- **THEN** the client's row SHALL name that model, and the check SHALL pass for it, unless the choice ended a
  setting that the client's file still holds (the next scenario)
- **AND** the output SHALL name the followed selection, also when the check fails for another reason
- **AND** configuration and client files SHALL remain unchanged.

#### Scenario: The choice ended a forwarding that Hermes's file still holds

- **GIVEN** the stored selection of Hermes forwards, and the operator selected in Hermes a model whose upstream the
  forwarding grammar cannot name, such as a model on another protocol than Responses
- **WHEN** `aigw status` or `aigw check hermes --depth local` runs
- **THEN** the output SHALL name the followed selection with `forwarding_cleared`
- **AND** the check SHALL report that Hermes's file differs from the selected model, with `aigw sync` as its step,
  because the file still holds the forwarding address
- **AND** `aigw sync` SHALL then write the file without the forwarding and save the choice, and a following check
  SHALL pass.

#### Scenario: The fields of an entry

- **WHEN** a JSON document names a followed selection
- **THEN** its entry SHALL carry `client`, `model` and `earlier`, and for a client that speaks several protocols
  `protocol` and `earlier_protocol`
- **AND** it SHALL carry `returns_with`, the command that selects the earlier model again, while the configuration
  holds that model and a shell passes its ID unquoted
- **AND** `forwarding_cleared` SHALL be true when the client's forwarding ended because the grammar cannot name the
  followed model's upstream, and `retries_cleared` when its retry budgets ended with the earlier provider, and human
  output SHALL say so.

#### Scenario: A command that fails names none

- **WHEN** a command that would have recorded the choice fails
- **THEN** its output SHALL name no followed selection, in text or JSON
- **AND** a report that fails, such as a check that stops at a depth, SHALL still name what it follows.

#### Scenario: An explicit selection replaced the choice

- **WHEN** `aigw use <client> <provider/model>` runs for the client whose model the operator chose
- **THEN** neither its preview nor its result SHALL name a followed selection for that client
- **AND** when it names the chosen model itself, it SHALL record that model and report, in preview and result, that
  the configuration changes.

#### Scenario: The command removes the earlier model

- **WHEN** the command that records the choice removes the earlier selection's model
- **THEN** the entry SHALL omit `returns_with`
- **AND** human output SHALL say that the configuration no longer holds that model.

#### Scenario: The earlier model cannot be named in a shell

- **WHEN** the earlier selection's model ID would need quoting in the platform's shells
- **THEN** the JSON entry SHALL omit `returns_with`
- **AND** human output SHALL give the step in prose.

### Requirement: A client's model that AIGW has not added is reported, not followed

When a client's own selection names no added model within the client's reach, and nothing else that AIGW owns
changed, a command that would write that client's files SHALL fail without changing configuration or client files;
any other command SHALL leave that client as recorded. The Fix SHALL restore the recorded selection with
`aigw use <client> <provider/model>`, and the failure SHALL name the command that adds and selects the named model
when AIGW wrote that model's provider.

#### Scenario: Codex names a model that its provider has not added

- **WHEN** Codex's root model names an ID that is not an added model of Codex's provider and protocol, and
  `aigw sync` runs
- **THEN** synchronization SHALL fail without changing configuration or client files
- **AND** its Fix SHALL be `aigw use codex <provider/model>` for the recorded selection
- **AND** it SHALL name `aigw use codex <provider>/<that ID>` as the command that adds the model
- **AND** the Fix, run as printed, SHALL write the recorded model, after which `aigw sync` SHALL succeed.

#### Scenario: Hermes names a model that its provider entry does not list

- **WHEN** Hermes's selection names a model that the selected provider entry does not list, and `aigw sync` runs
- **THEN** synchronization SHALL fail without changing configuration or client files
- **AND** its Fix SHALL be `aigw use hermes <provider/model>` for the recorded selection, with its protocol
- **AND** the Fix, run as printed, SHALL write the recorded model, after which `aigw sync` SHALL succeed.

#### Scenario: Another command and a withdrawal meet the same file

- **WHEN** a command that changes that client's settings, or `aigw client disable` for it, runs while its selection
  names such a model
- **THEN** it SHALL fail with the same Fix and change nothing.

#### Scenario: A preview is refused in the same words

- **WHEN** the preview of such a command meets the same file
- **THEN** it SHALL fail with the problem and the Fix that the command itself gives
- **AND** both SHALL say that configuration and client files are unchanged.

#### Scenario: Status names the same Fix

- **WHEN** `aigw status` or `aigw check` runs while a client's selection names such a model
- **THEN** the client's row SHALL name the model that the client's file selects and the recorded selection
- **AND** its next action SHALL be the same Fix.

#### Scenario: Another Codex file holds an outside edit

- **WHEN** one Codex file names such a model and another, before or after it, holds an outside edit of the settings
  that AIGW manages
- **THEN** every surface SHALL give the recovery of the outside edit and SHALL NOT name the restoring command, which
  that edit would refuse
- **AND** once the edit is undone, the restoring command SHALL be the Fix and SHALL run as printed.

#### Scenario: The recorded model cannot be named in a shell

- **WHEN** the recorded selection's model ID would need quoting in the platform's shells
- **THEN** the Fix SHALL be prose in `next_detail`, and `next_action` SHALL be absent.

### Requirement: An explicit selection replaces the client's own

`aigw use <client> <provider/model>` for Codex or Hermes SHALL write the named model whatever model the client's own
selection names, a model that AIGW has not added included, when nothing else that AIGW owns in the client's file
changed.

#### Scenario: An explicit selection names another model

- **WHEN** the operator runs `aigw use <client> <provider/model>` for Hermes or Codex after choosing a different
  model in that client
- **THEN** AIGW SHALL write the named model, not the client's choice.

#### Scenario: An explicit selection returns to the stored model

- **GIVEN** the stored selection forwards to a local address or carries retry budgets, and the operator then picked
  a model of another provider in the client
- **WHEN** `aigw use` selects the stored model again
- **THEN** the forwarding and the retry budgets of the stored selection SHALL be kept
- **AND** the result SHALL NOT report them as cleared
- **AND** without `--protocol` the selection SHALL keep the stored protocol, not the protocol of the model that the
  client chose in between.

#### Scenario: An explicit selection of another upstream after a choice

- **GIVEN** the stored selection forwards to a local address, and the operator then picked another model in the
  client
- **WHEN** `aigw use` selects a model of another upstream for that client
- **THEN** the forwarding SHALL stay with its destination following that upstream, or the selection SHALL be refused
  naming `aigw client edit <client> --direct` when the grammar cannot name it, as without the choice.

#### Scenario: An explicit selection over a model that AIGW has not added

- **WHEN** the client's selection names a model that AIGW has not added and the operator runs
  `aigw use <client> <provider/model>`
- **THEN** AIGW SHALL write the named model and the client's files SHALL match the selection.

#### Scenario: Hermes's selection has an edited address

- **WHEN** the address or mode of Hermes's own selection differs from its provider entry and the operator runs
  `aigw use hermes <provider/model>`
- **THEN** AIGW SHALL refuse as for any other managed setting changed outside AIGW.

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

### Requirement: Claude Code's own model is reported as it stands

When Claude Code's settings name a model of their own while the connection that AIGW wrote is intact, `aigw status`
and `aigw check` SHALL name that value beside AIGW's selection, in human output and as `client_model` in JSON. A
command that writes none of Claude Code's settings SHALL leave that model as the file holds it. A `model` value that
is not a string SHALL make the settings unreadable rather than count as no model preference.

#### Scenario: A command that writes none of Claude Code's settings leaves its model

- **GIVEN** Claude Code's settings name `opus[1m]`, which AIGW's selection does not name
- **WHEN** a command that writes none of Claude Code's settings runs
- **THEN** the settings SHALL hold `opus[1m]` afterwards, as they did before.

#### Scenario: A command rewrites Claude Code's settings

- **GIVEN** Claude Code's settings name `opus[1m]` and a command rewrites another value that they hold, such as the
  provider's endpoint or the forwarding
- **WHEN** the command runs
- **THEN** whether it replaces `opus[1m]` with AIGW's selection SHALL be decided by the Change about Claude Code's
  own model, and this requirement SHALL neither permit nor forbid it.

#### Scenario: Status names Claude Code's own model

- **GIVEN** Claude Code's settings name `opus[1m]` and AIGW selected another model for it
- **WHEN** `aigw status` runs
- **THEN** Claude Code's row SHALL name `opus[1m]` as its own model preference, and AIGW's selection
- **AND** the JSON document SHALL carry both values.

#### Scenario: The model value is not a string

- **GIVEN** Claude Code's settings hold `"model": 7` while the rest of AIGW's connection is intact
- **WHEN** `aigw status` or `aigw check` inspects the settings
- **THEN** it SHALL report the settings as unreadable and SHALL NOT report the model as absent.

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
