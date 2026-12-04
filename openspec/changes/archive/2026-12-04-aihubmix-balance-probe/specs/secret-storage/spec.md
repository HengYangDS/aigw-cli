## MODIFIED Requirements

### Requirement: Provider commands manage balance credentials

`aigw provider edit` SHALL store a provider's balance credential from
`--balance-token-stdin`, with `--balance-user-id` when the provider's balance
probe reads a user ID and without it when the probe reads none, and delete it
with `--no-balance-token`, without changing the provider's Token. Output SHALL
NOT contain it. `aigw provider remove` deletes it as "Providers are
removed with their models and Tokens" in `product-control-plane` specifies.

#### Scenario: Balance credentials are stored and removed

- **WHEN** `aigw provider edit <provider>` reads a balance token through
  `--balance-token-stdin` with `--balance-user-id <id>`
- **THEN** the balance credential SHALL be stored in its own slot and the
  provider's Token SHALL stay unchanged
- **AND** at a terminal, `--balance-token-stdin` SHALL prompt for the balance
  token as "Interactive Token input is never echoed" requires
- **AND** `--no-balance-token` SHALL delete the balance credential and leave
  the Token unchanged.

#### Scenario: A balance probe reads no user ID

- **WHEN** `aigw provider edit aihubmix --balance-token-stdin` runs and the
  provider's balance probe reads no user ID
- **THEN** the balance token SHALL be stored alone
- **AND** `--balance-user-id` SHALL be refused before any input is read, as
  `--balance-token-stdin` without it is for a probe that reads one, such as
  DMXAPI's.

#### Scenario: This build lacks the provider's balance probe

- **WHEN** `aigw provider edit <provider> --balance-token-stdin` runs for a
  provider whose balance probe kind this build does not include
- **THEN** the balance token SHALL be stored with or without
  `--balance-user-id`, since the build cannot tell whether the probe reads one.

#### Scenario: The environment backend cannot store a balance credential

- **WHEN** the environment backend is selected and a balance flag of
  `aigw provider edit` would store or delete the balance credential
- **THEN** the command SHALL refuse before reading input, naming the
  environment variables that supply it
- **AND** no configuration or credential SHALL change.

### Requirement: One backend owns Tokens and balance credentials

AIGW SHALL select exactly one credential backend for an invocation. The same
backend SHALL own Tokens and balance credentials in distinct typed slots, and
AIGW SHALL NOT read or write another backend as a compatibility fallback.

#### Scenario: Automatic selection remains stable

- **WHEN** an unrecorded automatic backend receives its first credential mutation
- **THEN** AIGW SHALL persist that selection before changing the credential
- **AND** subsequent invocations SHALL reuse it for every credential purpose
- **AND** read-only observation or retrieval SHALL not create selection state

#### Scenario: Credential purposes remain isolated

- **WHEN** one provider has a Token and a balance credential
- **THEN** each value is read, replaced, and deleted through its own typed slot
- **AND** an operation on one purpose SHALL NOT change the other
- **AND** `aigw provider rotate` and the balance flags of `aigw provider edit`
  SHALL each change only their own slot

#### Scenario: Environment storage is explicit and read-only

- **WHEN** the operator selects the environment backend
- **THEN** AIGW reads only documented provider credential environment variables
- **AND** refuses credential writes and deletes

#### Scenario: Environment provider names cannot collide

- **WHEN** two valid provider IDs differ by dot, dash, or underscore
- **THEN** AIGW derives distinct deterministic environment variable names
- **AND** the mapping identifies the original lowercase provider ID without an
  ambiguous normalization rule

#### Scenario: The environment names the balance credential

- **WHEN** the environment backend reads a provider's balance credential
- **THEN** AIGW SHALL read it from `AIGW_BALANCE_TOKEN_<PROVIDER>` and, when
  the provider's balance probe reads a user ID, `AIGW_BALANCE_USER_ID_<PROVIDER>`,
  and every fix SHALL name the variables that probe reads
- **AND** AIGW SHALL read no variable name that a release before 0.7.0 read
  for it.

#### Scenario: A balance credential in the environment is incomplete

- **WHEN** only the balance user ID is present for a provider, or only the
  balance token for a provider whose balance probe reads a user ID
- **THEN** AIGW treats the balance credential as unavailable
- **AND** never substitutes the provider's Token or another backend

### Requirement: Token availability is scoped to active demand

Readiness SHALL require a provider's Token only for models that clients use, and a client that selects its own
`credential_command` SHALL need none. `aigw check` SHALL pass a client's `local` depth before reading its Token or
probing an endpoint, and an unobserved Token SHALL NOT be reported as absent. `aigw model search` and catalog checks
SHALL read a selected provider's Token when present, and so SHALL `aigw provider balance` for a provider whose balance
probe looks the Token up.

#### Scenario: A client's configuration files are not ready

- **WHEN** `aigw check` finds a missing program, missing target or invalid
  client configuration file for an enabled client
- **THEN** it reports that client's `local` failure and its fix
- **AND** the fix of a missing declared program SHALL name `aigw client edit <client> --program <path>`, never
  `aigw sync`
- **AND** it reads no Token value and makes no authenticated request for that
  client, even if its Token is missing or unreadable.

#### Scenario: A client's configuration files are ready

- **WHEN** the enabled client passes its `local` depth
- **THEN** a client that uses a provider Token reads it once before its
  `endpoint` depth, retaining credential failure details when the read fails
- **AND** a client that selects its own `credential_command` reads no AIGW credential and probes no endpoint.

#### Scenario: A team file contains unused providers

- **WHEN** a reviewed team file contains providers whose models no enabled
  client uses
- **THEN** their missing Tokens do not block setup, synchronization, status, or
  `aigw check` for the clients in use.

#### Scenario: A command reads a selected provider's Token

- **WHEN** `aigw model search`, a catalog check, or `aigw provider balance`
  for a provider whose balance probe looks its Token up, selects a provider,
  whether or not a client uses its models
- **THEN** it SHALL read that provider's Token when present
- **AND** a provider without a Token SHALL get its fix while the other selected
  providers still print, and the command SHALL exit 1, as for an unreadable
  catalog.

#### Scenario: A balance probe does not look the Token up

- **WHEN** `aigw provider balance` selects a provider whose balance probe does
  not look its Token up, such as AIHubMix's
- **THEN** it SHALL read no Token for that provider
- **AND** a provider without a Token SHALL still report its balance.
