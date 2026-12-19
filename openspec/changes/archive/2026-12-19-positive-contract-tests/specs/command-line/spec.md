## REMOVED Requirements

### Requirement: The command tree has twelve top-level commands

**Reason**: Its scenario "A removed command is used" named a former command instead of the closed command tree.
**Migration**: Added as 'The command tree is a closed set of twelve top-level commands', which keeps the closed set and refuses an undeclared command.

### Requirement: Flags share one vocabulary

**Reason**: Its scenario "A removed flag is used" named a former flag; the vocabulary itself is unchanged.
**Migration**: Added as 'Flags share one vocabulary across commands' with the vocabulary and its four retained scenarios, and as 'Each command declares only its own flags', which owns the closed flag set and undeclared-flag refusal.

## ADDED Requirements

### Requirement: The command tree is a closed set of twelve top-level commands

AIGW SHALL offer exactly 12 top-level commands, `status`, `use`, `check`,
`model`, `provider`, `client`, `setup`, `sync`, `config`, `self`, `completion`
and `version`, which root help SHALL group as Daily, Models, Providers, Clients
and Maintain. Bare `aigw` SHALL act as `aigw status`, a command outside that
set SHALL be refused as unknown, and the hidden
`aigw credential <client> <fingerprint>` SHALL stay unchanged.

#### Scenario: Root help shows the tree

- **WHEN** `aigw --help` runs
- **THEN** it SHALL list those 12 commands in those groups and no other command
- **AND** the command groups SHALL offer exactly these subcommands: `model`
  list, search, show, add, edit and remove; `provider` list, show, add, edit,
  rotate, balance and remove; `client` list, enable, disable and edit; `config`
  path, export and rollback; and `self` install, update, rollback, uninstall
  and status.

#### Scenario: An undeclared command is used

- **WHEN** `aigw undeclared` runs
- **THEN** AIGW SHALL refuse the unknown command, name `aigw --help` and exit 1
- **AND** it SHALL read no Token and write nothing.

#### Scenario: Bare aigw runs

- **WHEN** `aigw` runs without arguments
- **THEN** it SHALL write what `aigw status` writes
- **AND** without configuration it SHALL name `aigw setup` and exit 0.

#### Scenario: A client file calls the credential command

- **WHEN** a client configuration file runs
  `aigw credential <client> <fingerprint>`
- **THEN** the command SHALL keep its command line and behavior
- **AND** root help SHALL NOT list it.

#### Scenario: The version is requested

- **WHEN** `aigw version` runs
- **THEN** it SHALL print the running AIGW version and exit 0.

### Requirement: Flags share one vocabulary across commands

A flag name SHALL mean the same everywhere: `--provider` a provider ID,
`--client` a client ID, `--model` a `provider/model`, `--protocol` `anthropic`,
`responses` or `chat`, `--depth` an evidence depth, `--family` a family ID,
`--capability` a capability, `--endpoint` `<protocol>=<url>`, `--target` a
client's configuration file and `--path` the program file.

#### Scenario: A protocol has another spelling

- **WHEN** a command receives `--protocol openai_responses`
- **THEN** it SHALL refuse the value and list `anthropic`, `responses` and
  `chat`.

#### Scenario: A filter repeats

- **WHEN** `aigw model list --provider dmxapi --provider ucloud` runs
- **THEN** it SHALL list the models of both providers and no other.

#### Scenario: A query narrows a list

- **WHEN** `aigw model list sonnet 5-5` runs
- **THEN** it SHALL list only the models whose ID or label contains both
  words, ignoring case.

#### Scenario: The program file is named

- **WHEN** `aigw self install --path <file>` runs
- **THEN** AIGW SHALL install the program at that file.

### Requirement: Each command declares only its own flags

A command SHALL declare only the flags of its own contract; a flag it does not
declare SHALL be refused as an unknown flag, naming the command's help as its
Fix. `aigw self install` and `aigw self uninstall` SHALL each declare exactly
`--dry-run`, `--json` and `--path`.

#### Scenario: An undeclared flag is used

- **WHEN** a script runs `aigw check --undeclared`
- **THEN** the command SHALL refuse the unknown flag, name `aigw check --help`
  as its Fix and exit 1
- **AND** it SHALL read no Token and write no configuration or client file.

#### Scenario: A self command declares its flag surface

- **WHEN** the flags of `aigw self install` or `aigw self uninstall` are listed
- **THEN** they SHALL be exactly `--dry-run`, `--json` and `--path`.
