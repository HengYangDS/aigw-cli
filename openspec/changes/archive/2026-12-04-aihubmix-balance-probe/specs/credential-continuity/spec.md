## MODIFIED Requirements

### Requirement: Recovery advice follows the selected credential backend

When AIGW recommends providing or replacing a provider's Token or balance
credential, the recommendation SHALL be one that the selected credential
backend can perform. A writable backend SHALL name the AIGW command that stores
the credential. The read-only environment backend SHALL name the exact
environment variables to set and SHALL NOT recommend a command that it refuses.
A balance credential's recommendation SHALL name only what the provider's
balance probe reads.

#### Scenario: The endpoint rejects an environment Token

- **WHEN** `aigw check` receives HTTP 401 for a provider whose Token comes from
  the environment backend
- **THEN** its human and JSON output SHALL name that provider's Token variable
- **AND** SHALL NOT recommend `aigw provider rotate`.

#### Scenario: Environment diagnostic credentials are absent

- **WHEN** `aigw provider balance` finds no balance credential for a provider in
  the environment backend
- **THEN** it SHALL name that provider's balance token variable, and its balance
  user ID variable when the provider's balance probe reads a user ID
- **AND** SHALL NOT recommend `aigw provider edit --balance-token-stdin`.

#### Scenario: A writable backend needs a credential

- **WHEN** the same failures occur with a writable backend
- **THEN** the recommendation SHALL be `aigw provider rotate <provider>`, or
  `aigw provider edit <provider> --balance-token-stdin`, with
  `--balance-user-id` when the provider's balance probe reads a user ID.
