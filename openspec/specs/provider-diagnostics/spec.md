# provider-diagnostics Specification

## Purpose

Define the provider-native diagnostics of a provider: the optional balance, quota and
throttling observation, how diagnostic answers are classified, and how credential tokens
are masked in diagnostic text.

## Requirements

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

### Requirement: Diagnostic quota and throttling remain distinct

An authenticated diagnostic SHALL use explicit provider error evidence, not
HTTP status alone, to distinguish exhausted provider credit or quota from
transient rate or concurrency limits. Classification SHALL NOT switch a
client's model or retry a request automatically.

#### Scenario: A provider reports hard quota exhaustion with HTTP 429

- **WHEN** a provider diagnostic receives HTTP 429 with an unambiguous
  exhausted quota code or insufficient balance evidence
- **THEN** AIGW SHALL report non-retryable quota exhaustion for that provider
  and give provider-scoped recovery guidance

#### Scenario: A provider reports transient throttling with HTTP 429

- **WHEN** a provider diagnostic receives HTTP 429 with rate-limit or ambiguous
  concurrency-quota evidence
- **THEN** AIGW SHALL report retryable throttling rather than exhausted credit
- **AND** the diagnostic SHALL have made only its single permitted request.
