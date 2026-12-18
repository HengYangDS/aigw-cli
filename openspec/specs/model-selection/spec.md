# model-selection Specification

## Purpose

Define how a client uses one provider's model, named `provider/model`:
explicit selection, adding a model from the provider's catalog with its
protocol, family and capabilities, recommendations, forwarding and retry
budgets, checks of a named model and disabling a client, without guessing what
the operator did not say.

## Requirements

### Requirement: A client uses one model

`aigw use <client> <provider/model>` SHALL make that model the client's
selection and SHALL change only that client's selection and the client
configuration files that AIGW owns for it, except that a model or protocol that
it adds SHALL also update the files of other clients that list that provider's
models, and the result SHALL name them. Each client SHALL keep its own
selection, without a global one; `client-chosen-model` owns a model chosen in
another client.

#### Scenario: Select a model for one client

- **WHEN** the operator runs `aigw use codex dmxapi/gpt-6.1-sol` for a model
  that already declares `responses`
- **THEN** AIGW SHALL update only Codex's selection and the client
  configuration files that AIGW owns for Codex
- **AND** SHALL preserve every other client's selection, files and credentials
- **AND** its next action SHALL be `aigw check codex`.

#### Scenario: An added model reaches the clients that list its provider

- **WHEN** `aigw use codex dmxapi/gpt-6.2` adds that model while Hermes lists
  the `responses` models of DMXAPI
- **THEN** Hermes's client configuration file SHALL list the model in the same
  transaction, and the result SHALL name Hermes
- **AND** Hermes's selection SHALL stay unchanged.

#### Scenario: One model serves several clients

- **GIVEN** one model has protocols that several clients speak
- **WHEN** the operator selects it for each of those clients
- **THEN** AIGW SHALL keep one model and one selection per client
- **AND** SHALL NOT copy the model or introduce a global selection.

### Requirement: Selection prompts only in a terminal

`aigw use` with a missing argument SHALL prompt only in a terminal and without
`--json`, through filterable lists that show recommended models first, and
SHALL otherwise refuse as `command-line` requires of every command.

#### Scenario: A terminal prompts for what is missing

- **WHEN** `aigw use` runs in a terminal with no argument, with only a client,
  or with only a `provider/model`
- **THEN** it SHALL ask for the client and then the model, for the model, or
  for a client that can use the model
- **AND** every model list SHALL be filterable and show recommended models
  first.

### Requirement: Using a model adds it after the catalog check

When `aigw use` or `aigw model add` names a model that has not been added,
AIGW SHALL first read that provider's authenticated catalog and add the model
only if the catalog lists its ID; `aigw use` SHALL add and select it in one
transaction. `--unlisted` SHALL skip the catalog check, and a preview SHALL
read no catalog.

#### Scenario: The catalog lists the model

- **WHEN** `aigw use codex dmxapi/gpt-6.2` names a model that has not been
  added, and the DMXAPI catalog lists `gpt-6.2`
- **THEN** AIGW SHALL add `dmxapi/gpt-6.2` and select it for Codex in one
  transaction
- **AND** the result SHALL report the addition.

#### Scenario: The catalog does not list the model

- **WHEN** the provider's catalog does not list the named model ID
- **THEN** AIGW SHALL refuse before any write and name the closest listed IDs.

#### Scenario: The catalog is unreadable or empty

- **WHEN** the provider's catalog cannot be read or lists no model
- **THEN** AIGW SHALL refuse before any write
- **AND** its Fix SHALL be the same command with `--unlisted`.

#### Scenario: The operator adds an unlisted model

- **WHEN** `aigw use` or `aigw model add` runs with `--unlisted`
- **THEN** AIGW SHALL add the model without reading the provider's catalog.

#### Scenario: Adding a model is previewed

- **WHEN** `aigw use <client> <provider/model>` or `aigw model add` runs with
  `--dry-run` for a model that has not been added
- **THEN** it SHALL read no catalog, report the addition and say that the
  catalog listing was not checked
- **AND** `aigw use` SHALL also report the selection, read no Token and write
  nothing.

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

### Requirement: Selection fails closed instead of guessing

AIGW SHALL NOT infer a client, model or capability, or choose among protocols
that a client and a provider share, from identifiers, families, endpoint
presence, another client's selection or declaration order.

#### Scenario: A client has no selected model

- **WHEN** an operation requires a client that has no selected model
- **THEN** AIGW SHALL report that exact missing selection
- **AND** SHALL NOT substitute another client's model.

### Requirement: An added model takes only the family with its ID

A model that `aigw use` or `aigw model add` adds without `--family` SHALL take
an existing family whose ID equals its model ID, ignoring case, and otherwise
SHALL be its own family. AIGW SHALL NOT derive a family from a prefix or any
other part of an ID, so a variant SHALL join a family only through `--family`
or a team file. A family that `--family` creates SHALL be labelled with its own
ID, not with the model's.

#### Scenario: A model takes the family with its ID

- **GIVEN** family `minimax-m3` exists
- **WHEN** `aigw use claude ucloud/MiniMax-M3` adds that model
- **THEN** its family SHALL be `minimax-m3`.

#### Scenario: A variant does not join by its prefix

- **GIVEN** family `gpt-6.1-sol` exists
- **WHEN** `aigw use codex dmxapi/gpt-6.1-sol-cdx` adds that model
- **THEN** the model SHALL be its own family
- **AND** `aigw model edit dmxapi/gpt-6.1-sol-cdx --family gpt-6.1-sol`, or a
  team file, SHALL link it to `gpt-6.1-sol`.

#### Scenario: A new family is labelled with its own ID

- **WHEN** `aigw model edit dmxapi/gpt-6.2-sol-cdx --family gpt-6.2-sol` creates
  family `gpt-6.2-sol`
- **THEN** the family's label SHALL be `gpt-6.2-sol`.

### Requirement: A model that selection adds declares no capability

A model that `aigw use` adds SHALL declare no capability, and when that turns
off Claude Desktop's tool search, the result SHALL say so and name the command
that declares the capability. `aigw model add` and `aigw model edit` SHALL
declare capabilities, and choose protocols, as `product-control-plane` defines.

#### Scenario: Claude Desktop loses tool search

- **GIVEN** every model that Claude Desktop lists declares `tool_search`
- **WHEN** `aigw use claude-desktop ucloud/claude-sonnet-5-6` adds that model
- **THEN** the result SHALL say that Claude Desktop's tool search is off
- **AND** SHALL name
  `aigw model edit ucloud/claude-sonnet-5-6 --capability tool_search`.

### Requirement: A selection commits in one guarded transaction

`aigw use` SHALL validate any Token it needs and add any model or protocol in
the same transaction as the selection, through the shared credential and
synchronization owners. A failure or cancellation before commit SHALL undo
only that attempt's writes, except a Token and its backend choice that
`secret-storage`'s "A Token stays while a client file may still read it" keeps,
and a rendering failure after commit SHALL NOT undo the committed configuration
or credentials.

#### Scenario: Selection fails after Token storage

- **WHEN** writing a client configuration file or the configuration fails
- **THEN** unchanged credential postimages and a newly saved automatic backend
  choice SHALL be compensated, except a Token, and the backend choice that
  holds it, that `secret-storage`'s "A Token stays while a client file may
  still read it" keeps
- **AND** any compensation error SHALL remain visible with the original failure.

#### Scenario: A selection that adds a model fails

- **WHEN** `aigw use` adds a model and then fails before commit
- **THEN** the configuration SHALL hold neither the model nor the selection.

#### Scenario: A selection needs a missing Token

- **WHEN** the selected model's provider has no Token
- **THEN** `aigw use` in a terminal SHALL prompt for it and store it only after
  the validation that `secret-storage` requires
- **AND** without a terminal it SHALL refuse, and with `--dry-run` report the
  Token as missing, without prompting, as `command-line` requires.

#### Scenario: Re-select the active model

- **WHEN** the selected model, client configuration files and required
  credential already match
- **THEN** selection SHALL succeed as an observable no-op
- **AND** SHALL NOT rewrite files, credentials or the verified snapshot.

### Requirement: Recommendations are advisory

A recommendation MAY order compatible models for a client without a selection.
Its order SHALL be declared, stable and visible. A model outside every
recommendation SHALL stay available to `aigw use` but SHALL NOT be selected
automatically, an explicit selection SHALL outrank every recommendation, and
`aigw config export` SHALL write the declared recommendations unchanged.

#### Scenario: A preferred provider is unavailable before activation

- **WHEN** a client without a selection has several recommended compatible
  models and only a lower-ranked provider's Token is available
- **THEN** setup or sync MAY select that usable model without requiring the
  higher-ranked provider
- **AND** SHALL report the choice and keep every unrelated client's selection.

#### Scenario: A provider is outside every recommendation

- **WHEN** a provider and its models are outside every recommendation for a
  client
- **THEN** AIGW SHALL keep them for explicit use
- **AND** SHALL NOT select them merely because another provider is unavailable.

#### Scenario: A selected provider fails during a request

- **WHEN** a client's request to its selected provider fails, and the operator
  then runs `aigw status` and `aigw sync` without editing a client file
- **THEN** the client's selection SHALL be unchanged
- **AND** neither command SHALL send that request again or select another
  model.

#### Scenario: An operator exports a team file

- **WHEN** the operator's clients use a recommended alternative or a model
  outside every recommendation, and the operator runs `aigw config export`
- **THEN** the team file SHALL carry the declared recommendations unchanged
- **AND** SHALL NOT contain a recommendation derived from those selections.

### Requirement: Forwarding belongs to one client

`aigw client edit <client> --via <root>` MAY send one client's Responses traffic through a forwarding service at that
root. AIGW SHALL compose the destination from the selected provider's Responses endpoint as
`<root>/<scheme>/<authority>/<base path>`; selection, the credential reader, client files, previews and rollback SHALL
use it and keep the provider's Token, the model, other clients and unmanaged content. AIGW SHALL NOT manage the service
or carry requests.

#### Scenario: One client forwards to an installed endpoint

- **WHEN** an enabled Codex whose model belongs to a provider with the Responses endpoint
  `https://www.dmxapi.cn/v1` gets `aigw client edit codex --via http://127.0.0.1:8792`
- **THEN** a credential-free preview SHALL show only Codex's change, its base URL becoming
  `http://127.0.0.1:8792/https/www.dmxapi.cn/v1`
- **AND** the change SHALL keep the provider and the other clients
- **AND** the next sync SHALL keep the forwarding.

#### Scenario: One upstream has one spelling

- **WHEN** the provider's Responses endpoint is `https://API.Example.com:443/v1/`
- **THEN** the destination SHALL be `<root>/https/api.example.com/v1`
- **AND** an endpoint with another port SHALL keep it, as in `<root>/https/api.example.com:8443/v1`, and a port is
  read as its number, so `:0443` is the default port.

#### Scenario: An upstream outside the grammar

- **WHEN** a forwarded client would reach a Responses endpoint with a query, a fragment, user information, a port
  above 65535, a host or path segment with a character other than an ASCII letter, a digit or `-._~` (such as a
  non-ASCII name, percent-encoding, `;` or `@`), an empty or dot path segment anywhere, including `https://host//`,
  or `http` to a host other than `127.0.0.1`, `localhost` or `[::1]`, the hosts that the service admits
- **THEN** the command SHALL refuse before any change, naming `aigw client edit <client> --direct`
- **AND** a file that an edit outside AIGW left so SHALL stop every command when it loads, with the edit that deletes
  the client's `forwarding` as its fix, since that command loads the file too.

#### Scenario: Forwarding cannot carry the selection

- **WHEN** `aigw client edit <client> --via <root>` runs while the client's selection reaches an upstream that the
  grammar cannot name
- **THEN** the command SHALL refuse before any change, naming `aigw use <client> <provider/model>`
- **AND** Claude Code and Claude Desktop, which speak no Responses, SHALL refuse `--via` among their arguments.

#### Scenario: A catalog holds another provider

- **GIVEN** a forwarded Hermes whose catalog holds models of another provider
- **WHEN** AIGW writes Hermes's file, or `aigw check hermes --model` names such a model
- **THEN** that provider's entries SHALL reach it through the root when the grammar names its Responses endpoint, and
  directly otherwise, without a refusal.

#### Scenario: The root is checked

- **WHEN** `--via` names a URL that is neither `https` nor `http` of a loopback host, or that carries user
  information, a query or a fragment
- **THEN** the command SHALL refuse before any change.

#### Scenario: A cached predecessor still requests its direct credential

- **WHEN** a running client uses its original direct credential reference
  after forwarding is set
- **THEN** the credential reader SHALL resolve that exact provider reference
- **AND** SHALL NOT copy a Token, require a new provider identity or rewrite
  conversation history.

#### Scenario: Forwarding is rolled back

- **WHEN** `aigw config rollback` restores the configuration from before
  `aigw client edit <client> --via <url>` ran
- **THEN** that client's configuration files SHALL again name its provider's
  endpoint
- **AND** its credential command SHALL return the same Token as before
  forwarding was set.

### Requirement: Forwarding follows the upstream endpoint and retry budgets follow the provider

A client's forwarding SHALL stay through a change of model, provider or provider endpoint, its destination following
the new upstream. A command's change to an upstream that the grammar cannot name SHALL be refused, naming
`aigw client edit <client> --direct`; a model chosen in the client SHALL be followed without the forwarding. Retry
budgets SHALL stay through a change within the provider and SHALL be cleared, with the result saying so, on a change
of provider.

#### Scenario: A client changes model within its provider

- **WHEN** a client with forwarding and retry budgets selects another model of
  the same provider on the same protocol
- **THEN** its forwarding and retry budgets SHALL stay.

#### Scenario: A client changes protocol within its provider

- **WHEN** a forwarded client with retry budgets selects a model of the same provider on a protocol other than
  Responses
- **THEN** the selection SHALL be refused before any change, naming `aigw client edit <client> --direct`
- **AND** a selection without forwarding SHALL keep its retry budgets through the same change.

#### Scenario: A client moves to another provider

- **WHEN** `aigw use` moves a client with forwarding and retry budgets to a Responses model of another provider whose
  endpoint the grammar names
- **THEN** the forwarding SHALL stay, its destination naming the new provider's upstream
- **AND** the retry budgets SHALL be cleared, and the result SHALL say so.

#### Scenario: The provider's endpoint changes

- **WHEN** `aigw provider edit <provider> --endpoint responses=<url>` changes the endpoint that a forwarded client
  reaches
- **THEN** that client's destination SHALL follow the new endpoint at the next synchronization, or the edit SHALL be
  refused before any change when the grammar cannot name it
- **AND** its retry budgets SHALL stay.

#### Scenario: The client chose a model whose upstream the grammar cannot name

- **WHEN** a synchronization follows a model chosen in a forwarded client whose upstream is another protocol than
  Responses or an endpoint outside the grammar
- **THEN** it SHALL follow the model and drop the client's forwarding
- **AND** its result SHALL say so with `forwarding_cleared`.

#### Scenario: The operator connects a client directly

- **WHEN** `aigw client edit <client> --direct` runs for a forwarded client
- **THEN** the client SHALL drop its forwarding, and its files SHALL again name its provider's endpoint.

#### Scenario: A check of another provider's model inherits no budget

- **WHEN** `aigw check <client> --model <provider/model>` names a model of
  another provider
- **THEN** the check SHALL NOT use the client's retry budgets.

### Requirement: Retry budgets belong to one client

`aigw client edit` MAY declare a client's native request and stream retry
budgets, and undeclared budgets SHALL keep the client's defaults. Preview,
resolution, client configuration files, the saved configuration and recovery
SHALL agree. AIGW SHALL NOT infer a budget from provider names or URLs,
execute retries or promise exactly-once inference.

#### Scenario: An operator delegates recovery to the endpoint

- **WHEN** `aigw client edit codex --request-retries 0 --stream-retries 0`
  runs
- **THEN** Codex's native provider table SHALL contain both zero values
- **AND** the preview and a later sync SHALL keep the declaration, provider,
  model, reasoning settings and unrelated clients.

#### Scenario: Native defaults remain undeclared

- **WHEN** a client has no retry budget, or the operator runs
  `aigw client edit <client> --native-retries`
- **THEN** AIGW SHALL omit the corresponding native provider fields
- **AND** SHALL NOT substitute a guessed default.

#### Scenario: The client cannot apply a declared budget

- **WHEN** the client has no native retry-budget setting
- **THEN** AIGW SHALL refuse before credential access, network access or
  writes
- **AND** SHALL NOT replace the setting with a helper or wrapper.

### Requirement: Retry budgets keep guarded recovery

A retry-budget change SHALL use the guarded transaction and native recovery of selection. An edit made outside
AIGW SHALL remain a client configuration conflict, and AIGW SHALL NOT silently lose a declared budget or require
a field to be deleted by hand.

#### Scenario: A managed budget was changed outside AIGW

- **WHEN** a native budget differs from what AIGW last wrote - **THEN** sync and selection previews SHALL report
  a Codex configuration conflict without presenting it as a TOML syntax error - **AND** SHALL preserve the
  external edit and owned state.

#### Scenario: A budget change fails after it is saved

- **WHEN** writing the client configuration fails after the budgets were saved - **THEN** compensation SHALL
  restore exact unchanged owned preimages - **AND** SHALL preserve newer external edits and report incomplete
  compensation.

#### Scenario: A rollback restores an earlier retry budget

- **WHEN** a configuration rollback restores a retry budget that the client's file still holds the newer value
  of - **THEN** the rollback and its preview SHALL report that client's configuration as changed - **AND** the
  rollback SHALL reconcile the client's native provider table to the restored budget.

### Requirement: Hermes selection says existing sessions keep their model

When `aigw use` changes, or previews a change to, the client configuration of a
client whose existing sessions keep the provider and model they started with,
such as Hermes, human output SHALL say that existing sessions keep them and new
sessions use the selection. AIGW SHALL NOT change a native session's provider
or model.

#### Scenario: An operator selects another model for Hermes

- **WHEN** `aigw use hermes <provider/model>` changes the Hermes configuration
  file, or its preview would
- **THEN** human output SHALL state that existing sessions keep their provider
  and model and new sessions use the selection
- **AND** JSON output and Hermes sessions SHALL stay unchanged.

#### Scenario: The Hermes configuration stays the same

- **WHEN** a selection leaves the Hermes configuration file unchanged
- **THEN** human output SHALL NOT add the statement.

### Requirement: The client list shows each client's state

`aigw client list` SHALL list every client that AIGW supports, each with the program that it uses, as declared,
resolved from its declared extensions directory or found by discovery, or that it is not installed; the extensions
directory that it declares; whether it is enabled; and its selected `provider/model` or that it has none. Its JSON item
SHALL carry the program as `program` and a declared directory as `extensions`.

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

### Requirement: Disabling a client withdraws only what AIGW wrote

`aigw client disable` SHALL withdraw, through its guarded transaction, only
that client's AIGW-owned configuration and the snapshot it makes stale.
`aigw self uninstall` SHALL first withdraw every client, with or without a
configuration, then remove the program; a refusal stops it before any file is
removed. Both SHALL keep the configuration, Tokens, other clients and
neighboring user state. A withdrawal leaving none enabled SHALL remove its
owned readers as `credential-continuity` requires.

#### Scenario: Disable one client

- **WHEN** an operator disables one enabled client
- **THEN** only that client's AIGW-owned configuration and ownership state are
  withdrawn
- **AND** the other clients, the configuration, credentials and user-authored
  client settings remain unchanged
- **AND** the stale verified snapshot is absent.

#### Scenario: A user extends settings created by AIGW

- **GIVEN** AIGW created a previously absent client settings file
- **AND** the user later added fields outside AIGW's ownership
- **WHEN** the client is disabled or the portable program is uninstalled
- **THEN** those user fields remain and only AIGW-owned fields are withdrawn
- **AND** the file is deleted only when withdrawal leaves it empty.

#### Scenario: Uninstall the portable program

- **WHEN** an operator runs `aigw self uninstall` with one or more enabled
  clients
- **THEN** AIGW's content in every client configuration file is withdrawn
  before the executable and its rollback copy are removed
- **AND** the configuration, credentials, neighboring user state and the
  configuration backup remain available, the backup only as an explicit
  rollback source
- **AND** no verified snapshot continues to claim the withdrawn files.

#### Scenario: Uninstall without a configuration

- **WHEN** an operator runs `aigw self uninstall` and no configuration exists
- **THEN** AIGW SHALL withdraw its content from each client file that it can
  locate without the configuration before the program is removed
- **AND** it SHALL NOT create a configuration
- **AND** a client file that holds none of AIGW's content SHALL remain
  unchanged.

#### Scenario: Uninstall reports what it withdrew

- **WHEN** `aigw self uninstall` succeeds
- **THEN** its success line SHALL say that AIGW's client settings were removed
  only when at least one client file changed
- **AND** when no client file changed it SHALL say that no AIGW client settings
  were found.

#### Scenario: A refused withdrawal stops an uninstall

- **WHEN** the withdrawal in `aigw self uninstall` refuses
- **THEN** the uninstall SHALL stop before removing any program file and SHALL
  report the refusal naming its file.

### Requirement: Checking a named model leaves every selection unchanged

`aigw check <client> --model <provider/model>` SHALL check that model instead
of the client's selection and SHALL NOT change any selection, client
configuration file, Token or configuration. `--model` SHALL require exactly one
named client, a retry that the check names SHALL keep its client and model, and
`--token-stdin` SHALL require `--model` and the `endpoint` or `model` depth.
`cli-readiness` owns the depths and `secret-storage` the one-time Token.

#### Scenario: Check a named model at the endpoint depth

- **WHEN** the operator runs
  `aigw check codex --model ucloud/gpt-6.1-sol --depth endpoint`
- **THEN** only that model's provider endpoint and credential boundary SHALL be
  checked
- **AND** no selection, client configuration file, Token or configuration SHALL
  change.

#### Scenario: A named-model check lacks its scope

- **WHEN** `aigw check` gets `--model` without exactly one named client, or
  `--token-stdin` without `--model` or at the `local` or `client` depth
- **THEN** it SHALL refuse before it reads standard input or sends a request.

#### Scenario: A check of a named model names its retry

- **WHEN** `aigw check <client> --model <provider/model>` fails at the
  `client` depth, or skips a depth that only the `client` depth can prove
- **THEN** the check it names SHALL be
  `aigw check <client> --model <provider/model> --depth client`
- **AND** the same outcome without `--model` SHALL name
  `aigw check <client> --depth client`.

### Requirement: Every client selects a compatible model

Commands and a team file's new providers SHALL declare only model protocols
that the provider has an endpoint for; a model that a team file adds to a kept
provider without one SHALL stay unusable on that protocol until
`aigw provider edit --endpoint`. Every client's selection SHALL name one model
and one protocol that the model declares, the client speaks and the provider
serves. No global default or implicit inheritance SHALL take part in resolution,
readiness or client configuration files.

#### Scenario: A command declares a protocol that the provider lacks

- **WHEN** a command, or a team file for a provider that it adds, declares a
  model protocol for which the provider has no endpoint
- **THEN** validation SHALL reject it before any write
- **AND** the error SHALL name the model, the provider and the missing
  protocol.

#### Scenario: A selection needs an endpoint

- **WHEN** configuration persistence receives a client's selection whose
  provider has no endpoint for the selected protocol
- **THEN** it rejects the change and preserves the existing configuration file.

#### Scenario: Check every enabled client's model

- **WHEN** Claude Code and Codex are enabled with different selected models
- **THEN** `aigw check` SHALL derive each AIGW-owned authenticated request from that client's selected protocol and its
  provider's Token
- **AND** SHALL NOT inspect an unselected model as a fallback
- **AND** MAY share one authenticated request between clients only when
  provider, endpoint, protocol, depth and any carried model ID are identical.

#### Scenario: Inspect an endpoint address without probing it

- **WHEN** `aigw status --json` reports a client whose provider has an endpoint
  for the selected protocol
- **THEN** it SHALL report that the endpoint is configured
- **AND** SHALL NOT represent that configuration fact as endpoint or transport
  health.

### Requirement: A withdrawal without a selection knows the model it projected

Claude Code's withdrawal without a selected model, as `aigw self uninstall`
without a configuration runs it, SHALL accept a top-level `model` the user
changed after projection only when AIGW's record of owned settings holds the
model the projection recorded with its digest and substituting it for the
current model reproduces the managed digest. Otherwise the withdrawal SHALL
refuse the setting as changed outside AIGW.

#### Scenario: Projection records the model it projected

- **WHEN** AIGW projects Claude Code with a selected model
- **THEN** the record of owned settings SHALL hold that model with the digest
  of its encoded JSON value
- **AND** a projection with no model SHALL remove that entry.

#### Scenario: Uninstall keeps the user's later model preference

- **GIVEN** AIGW projected Claude Code with a selected model and recorded it in
  the record of owned settings
- **AND** the user later changed Claude Code's top-level `model`
- **WHEN** Claude Code is withdrawn without a configuration
- **THEN** the withdrawal SHALL remove AIGW's content and keep the user's `model`
- **AND** the record of owned settings SHALL be removed when no entry remains.

#### Scenario: A missing or altered recorded model refuses a changed model

- **GIVEN** the record of owned settings holds no projected model, or its digest
  does not match the model it records
- **AND** the user changed Claude Code's top-level `model` after projection
- **WHEN** Claude Code is withdrawn without a configuration
- **THEN** the withdrawal SHALL refuse, naming the managed Claude settings
  changed outside AIGW
- **AND** the settings file SHALL stay unchanged.
