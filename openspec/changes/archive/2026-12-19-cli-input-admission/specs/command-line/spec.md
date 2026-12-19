## MODIFIED Requirements

### Requirement: Arguments are checked before any change

Every command SHALL check its positional arguments, required flags, flag
combinations and argument shapes before it takes the configuration lock, reads
a Token, sends a request or runs its operation. A refusal SHALL name the
missing argument or flag, or the command's help, never an unrelated command.
An explicitly empty value of a text flag SHALL be refused as a missing value, a
boolean flag SHALL count as an action only when it is true, and a path SHALL be
used as given.

#### Scenario: Self update receives invalid archive options

- **WHEN** `aigw self update` receives a blank `--archive` or `--checksums`
  path, or one of them without the other
- **THEN** it SHALL refuse before creating configuration storage or updating.

#### Scenario: Setup receives invalid team file arguments

- **WHEN** `aigw setup --from` receives a blank path, `--token-stdin` without
  `--provider`, or a blank or invalid `--provider`
- **THEN** setup SHALL refuse before creating configuration storage, reading
  the team file or prompting.

#### Scenario: A team file path carries surrounding space

- **WHEN** `aigw setup --from` receives a path with a leading space, or a path
  of spaces alone
- **THEN** the path SHALL be used as given, so the first is not the file that
  it resembles and the second is refused as a missing path before creating
  configuration storage.

#### Scenario: A client command receives invalid arguments

- **WHEN** `aigw client enable` or `aigw client edit` names an unknown client, receives a blank `--program`,
  `--extensions`, `--target` or `--via`, receives both `--program` and `--extensions`, or receives `--extensions` for
  Claude Desktop or Hermes
- **THEN** the command SHALL refuse before creating configuration storage,
  reading credentials or discovering clients.

#### Scenario: Enabling a client admits its declared targets

- **WHEN** `aigw client enable <client>` runs without `--target` while the
  client declares targets
- **THEN** the targets it declares SHALL be the ones admitted and kept
- **AND** a declared target that no client can read SHALL refuse the enable
  before anything changes.

#### Scenario: A provider or model command receives invalid arguments

- **WHEN** `aigw provider add` receives an invalid provider ID or no valid
  `--endpoint <protocol>=<url>`, `aigw provider edit` `--balance-user-id`
  without `--balance-token-stdin`, or a model command a malformed
  `provider/model`
- **THEN** it SHALL refuse before configuration, lock or credential access.

#### Scenario: An edit names nothing to change

- **WHEN** `aigw provider edit`, `aigw model edit` or `aigw client edit` runs
  without a flag that changes something, or with a blank provider label or
  endpoint
- **THEN** it SHALL refuse before configuration access, naming its help
- **AND** `aigw model edit <provider/model> --label ""` SHALL still clear the
  model's label.

#### Scenario: An edit receives only a false boolean flag

- **WHEN** `aigw client edit` receives `--direct=false` or `--native-retries=false`,
  `aigw model edit` `--default-context-window=false`, or `aigw provider edit`
  `--no-balance-token=false` or `--balance-token-stdin=false`
- **THEN** it SHALL refuse as naming nothing to change, before configuration
  access, naming its help.

#### Scenario: Check receives an explicitly empty filter

- **WHEN** `aigw check` receives `--depth=` or `--depth` with a blank value, or
  `--model=` or `--model` with a blank value
- **THEN** it SHALL refuse before reading configuration, credentials or sending
  a request, naming `aigw check --help`.

#### Scenario: Self uninstall names another program

- **WHEN** `aigw self uninstall --path <path>`, with or without `--dry-run`,
  names a path that is not the running executable
- **THEN** it SHALL refuse before withdrawing any client, reading the
  configuration or removing any file, naming the running executable that
  uninstalls itself
- **AND** a symbolic or hard link that names the running executable SHALL be
  admitted.

#### Scenario: Self uninstall receives an empty path or the configuration path

- **WHEN** `aigw self uninstall --path ""` runs, or `--path` names the active
  configuration file or a path that resolves to it
- **THEN** it SHALL refuse before withdrawing any client, reading credentials or
  removing any file.

#### Scenario: Self install runs while another mutation holds the lock

- **WHEN** `aigw self install` runs without `--dry-run` while another AIGW
  mutation holds the configuration lock
- **THEN** it SHALL report the busy configuration and SHALL NOT write the
  program file.

### Requirement: Every failure names one fix

Every failure SHALL say what happened as its Problem and give one Fix: an exact
command; a command with placeholders, when the user must choose a value; or a
sentence on what to change or how to learn it, when no `aigw` command fixes the
cause. JSON SHALL carry the last two as `next_detail`, so `next_action` stays
exact. A Fix SHALL NOT be unrelated to the cause or a command that would fail
the same way, and a failure SHALL NOT add generic impact text; impact that adds
a specific fact MAY stay.

#### Scenario: A provider rejects the Token

- **WHEN** `aigw check` receives HTTP 401 from UCloud for Hermes
- **THEN** Hermes's Problem SHALL say that the provider rejected the Token
- **AND** its Fix SHALL be `aigw provider rotate ucloud`, with no generic
  impact text.

#### Scenario: A refused Token asks for the right input

- **WHEN** a provider refuses a Token that a command read through
  `--token-stdin`, or a command ran without `--token-stdin` or with
  `--token-stdin=false`
- **THEN** the first Fix SHALL ask to pipe a Token into the command
- **AND** the second Fix SHALL ask to run the command again and enter a Token.

#### Scenario: The Fix needs the user's choice

- **WHEN** a client has no selected model and AIGW cannot choose one
- **THEN** the Fix SHALL be `aigw use <client> <provider/model>` with the
  client filled in and a placeholder for the model
- **AND** JSON SHALL carry it as `next_detail`, with no `next_action`.

#### Scenario: The configuration does not load

- **WHEN** reading, parsing or validating the configuration fails
- **THEN** the Fix SHALL name the failed stage and `aigw config path`
- **AND** it SHALL NOT name `aigw check` or another command that fails the same
  way.

#### Scenario: An argument is missing

- **WHEN** `aigw provider show` runs without its `<provider>` argument
- **THEN** the Problem SHALL name the missing argument
- **AND** the Fix SHALL be `aigw provider show --help`, not `aigw check`.
