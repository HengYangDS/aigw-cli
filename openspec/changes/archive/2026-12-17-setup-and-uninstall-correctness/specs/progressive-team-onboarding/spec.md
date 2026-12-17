## MODIFIED Requirements

### Requirement: Guided setup reaches a working state and can run again

`aigw setup` without `--from` SHALL guide a person through adding or choosing a
provider, choosing an installed client and choosing a model from that provider's
live catalog, or typing a model ID when it lists none, and SHALL then check that
client at the `endpoint` depth. It SHALL run again on an existing configuration
and change only what the person chooses. Without a terminal, or with `--json`
or `--dry-run`, it SHALL refuse and name `aigw setup --from <file>`.

#### Scenario: Guided setup runs on a new machine

- **WHEN** `aigw setup` runs in a terminal without configuration
- **THEN** it SHALL ask for a provider's ID, endpoints and Token and validate
  the Token as `secret-storage` defines
- **AND** it SHALL then ask for an installed client and a model from that
  provider's catalog, save them in one transaction and check that client at the
  endpoint depth.

#### Scenario: Guided setup spends no inference quota

- **WHEN** guided setup saves a provider, client and model and checks the client
  without skipping the endpoint depth
- **THEN** the check it runs SHALL send one authenticated request without a
  model and no inference request
- **AND** the check SHALL name `aigw check <client>` as its next step, the
  model-depth check that may use provider quota.

#### Scenario: The catalog lists no model

- **WHEN** the provider's catalog cannot be read or lists no model
- **THEN** guided setup SHALL accept a typed model ID instead of a choice from
  the catalog.

#### Scenario: Guided setup runs again

- **WHEN** `aigw setup` runs in a terminal on a configuration that already has
  providers and client selections
- **THEN** it SHALL start instead of refusing and offer the existing providers
  beside adding a new one
- **AND** the providers, Tokens and client selections that the person does not
  change SHALL stay unchanged.

#### Scenario: Guided setup cannot run

- **WHEN** `aigw setup` runs without `--from`, and without a terminal or with
  `--json` or `--dry-run`
- **THEN** it SHALL refuse without prompting, reading a Token or writing a file
- **AND** SHALL name `aigw setup --from <file>`.

#### Scenario: Guided setup offers installed clients

- **WHEN** guided setup asks for a client
- **THEN** it SHALL offer only the supported clients that are installed
- **AND** it SHALL require a protocol choice when the client and the model share
  more than one.

#### Scenario: No client is installed

- **WHEN** guided setup finds no installed supported client
- **THEN** it SHALL add the provider and stop before asking for a model
- **AND** it SHALL name `aigw client list`.

#### Scenario: A Token already exists for the new provider

- **GIVEN** the credential store already holds a Token for a provider ID that
  the configuration does not name
- **WHEN** guided setup adds that provider
- **THEN** the stored Token SHALL NOT by itself count as a configured provider
- **AND** setup, with or without `--from`, SHALL use it without a prompt and
  say so, unless the operator replaces it explicitly with guarded
  compensation.

#### Scenario: Guided setup enables the client it configures

- **GIVEN** a client that is disabled on a model of its own
- **WHEN** guided setup selects that client and another model for it
- **THEN** the client SHALL be enabled
- **AND** the saved rows SHALL say that it was disabled and is now enabled.
