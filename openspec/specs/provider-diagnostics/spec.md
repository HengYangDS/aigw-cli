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

#### Scenario: A token query page is capped by the server

- **WHEN** a DMXAPI token query returns the server's `page_size` items
- **THEN** AIGW SHALL request the next page until a page holds fewer items than
  that size
- **AND** a token on a later page SHALL be found.

#### Scenario: The account quota answer has an unexpected shape

- **WHEN** the quota endpoint answers `success: false` with a data value that
  is not an object, or answers success with no quota
- **THEN** the refusal SHALL remain a refusal, and a successful answer with no
  quota SHALL be reported as a malformed answer.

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

#### Scenario: A provider refuses a permission with HTTP 403

- **WHEN** a provider diagnostic receives HTTP 403 whose message names
  `insufficient_permissions` and no quota, balance, credit or exhaustion
- **THEN** AIGW SHALL report the credential refusal, not exhausted quota
- **AND** SHALL NOT retry the request.

### Requirement: Diagnostic text masks credential tokens in one pass

Diagnostic text that includes provider-supplied or client-supplied content
SHALL mask every secret by its token pattern over the whole text in one pass.
Masking SHALL NOT depend on the order of replacements, SHALL mask an
unterminated quoted secret to the end of the text, and SHALL mask a literal
secret that appears inside a prefixed key token as part of that token.

#### Scenario: A quoted secret is unterminated

- **WHEN** diagnostic text holds an opening quote followed by a secret and no
  closing quote
- **THEN** the output SHALL contain no part of the secret.

#### Scenario: A literal secret appears inside a prefixed token

- **WHEN** the same text holds a literal secret and an `sk-` token containing it
- **THEN** the output SHALL mask the whole `sk-` token and the literal secret
- **AND** the result SHALL be the same regardless of which pattern is applied
  first.
