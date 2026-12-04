## MODIFIED Requirements

### Requirement: Optional provider-native diagnostics

Provider balance probes SHALL be optional leaf capabilities behind one
provider-neutral contract. Setup, `use`, `sync` and every `check` depth MUST
remain functional without them. `aigw provider balance` SHALL report every
provider unless providers are named, and a provider without a probe or with a
failed probe SHALL NOT hide the others.

#### Scenario: No diagnostic is present

- **WHEN** a build contains no balance probe for a provider
- **THEN** `use`, `sync` and `check` SHALL continue normally for that provider
- **AND** only `aigw provider balance` SHALL report that the provider has no
  balance probe, and that report SHALL NOT be a failure

#### Scenario: One of three balance probes fails

- **WHEN** `aigw provider balance` runs without arguments for three providers
  and one probe fails
- **THEN** it SHALL report the other two balances and name the failed
  provider's fix
- **AND** the command SHALL exit 1.

#### Scenario: A provider reports only its account balance

- **WHEN** `aigw provider balance` runs for a provider whose probe reports an
  account balance and no Token quota
- **THEN** it SHALL report the balance and say that the provider reports no
  Token quota, and that report SHALL NOT be a failure.
