## MODIFIED Requirements

### Requirement: The client decides a model's protocol

A model that `aigw use` adds, or an added model with none of the client's
protocols, SHALL gain one of them after the catalog check, and the result SHALL
say so. When several protocols are possible, those the model and the client
share or, for a gain, those the client and the provider share, `aigw use` SHALL
keep the client's current or recommended protocol or require a choice through a
prompt or `--protocol`, and SHALL NOT infer one from a catalog or a name.

#### Scenario: Codex uses a model that lacks its protocol

- **GIVEN** `ucloud/gpt-6.1-sol` declares only `chat`, and UCloud has a
  `responses` endpoint
- **WHEN** the operator runs `aigw use codex ucloud/gpt-6.1-sol`
- **THEN** the model SHALL gain `responses` after the catalog check
- **AND** the result SHALL say that the model gained a protocol.

#### Scenario: The provider serves none of the client's protocols

- **WHEN** the named model's provider has no endpoint for any protocol that
  the client speaks
- **THEN** the command SHALL fail before credential access, network access or
  any write
- **AND** SHALL name the client, the model and the protocols the client speaks.

#### Scenario: Hermes selects a multi-protocol model

- **WHEN** Hermes selects a model with several compatible protocols and no
  current or recommended protocol applies
- **THEN** a selection in a terminal SHALL offer each compatible protocol
- **AND** a non-interactive selection SHALL refuse with the Fix
  `aigw use <client> <provider/model> --protocol <a|b>`, with the client, the
  model and the compatible protocols filled in
- **AND** a failed or incompatible choice SHALL leave every selection
  unchanged.

#### Scenario: A selected protocol requires a new Token

- **WHEN** a selection in a terminal obtains a missing Token for a client with
  several compatible protocols
- **THEN** validation SHALL probe only the chosen protocol and endpoint
- **AND** a failed probe SHALL NOT store the Token or change the selection.

#### Scenario: A protocol narrows the interactive choices

- **WHEN** `aigw use --protocol <protocol>` prompts for a client, or prompts
  for a model after a client
- **THEN** the client list SHALL offer only clients that speak that protocol,
  and the model list only added models that can serve the client on it
- **AND** when none remains the command SHALL say that no client speaks that
  protocol, or that no added model can serve the client on it, instead of
  prompting.

### Requirement: The client list shows each client's state

`aigw client list` SHALL list every client that AIGW supports, each with the program that it uses, as declared,
resolved from its declared extensions directory or found by discovery, or that it is not installed; the extensions
directory that it declares; whether it is enabled; and its selected `provider/model` or that it has none. Its JSON item
SHALL carry the program as `program`, a declared directory as `extensions` and an uninspectable program's problem
as `problem`.

#### Scenario: List the clients

- **GIVEN** Codex is installed, enabled and selects `dmxapi/gpt-6.1-sol`, and
  Hermes is not installed
- **WHEN** `aigw client list` runs
- **THEN** Codex's row SHALL show its program path, that it is enabled and
  `dmxapi/gpt-6.1-sol`
- **AND** Hermes's row SHALL show that it is not installed, and Claude Code and
  Claude Desktop SHALL have rows too.

#### Scenario: A client declares an extensions directory

- **GIVEN** Claude Code declares `extensions = "<dir>"`, whose highest version of Claude Code's extension holds its
  program
- **WHEN** `aigw client list --json` runs
- **THEN** Claude Code's item SHALL carry `<dir>` as `extensions` and the resolved program's path as `program`, and no
  `executable`
- **AND** its human row SHALL name the declared directory beside that program
- **AND** when no installed version holds its program, the item SHALL carry `extensions` with `installed` false and no
  `program`.

#### Scenario: A program cannot be inspected

- **WHEN** a client's program path or extensions directory cannot be inspected, such as through a symbolic link loop
- **THEN** its row SHALL report that problem, with the path when it has one, rather than saying the program is missing
- **AND** its JSON item SHALL carry the problem as `problem` with `installed` false.
