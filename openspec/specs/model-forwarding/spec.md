# model-forwarding Specification

## Purpose

Define how a client's model traffic is forwarded and limited: a client's forwarding root
and its destination, forwarding through upstream changes, and a client's native retry
budgets with their guarded recovery.

## Requirements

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
