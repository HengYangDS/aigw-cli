## MODIFIED Requirements

### Requirement: Readiness commands share one state vocabulary

`setup`, `use`, `sync`, `status` and `check` SHALL share the configured,
deferred, degraded, invalid and unavailable states. `aigw check` SHALL report
the depth each client reached instead of a checked state, with `client` marking
a completed session, and a bounded authenticated request SHALL report only the
depth it observed. Human and JSON output SHALL name the affected provider,
model, client, backend or endpoint and exactly one Fix.

#### Scenario: Local client prerequisites are configured

- **WHEN** a client's model resolves, its provider's Token is available and its
  client files match, without an authenticated request
- **THEN** `status` and `aigw check --depth local` SHALL report it configured
- **AND** no unused provider and no absent client SHALL change the result.

#### Scenario: An authenticated probe refines readiness

- **WHEN** check reaches a configured client's `endpoint` depth
- **THEN** its bounded authenticated request SHALL carry no model, and success
  SHALL report the `endpoint` depth, not client or inference readiness
- **AND** a typed failure SHALL report degraded, invalid or unavailable without
  changing the local configuration
- **AND** an HTTP 200 whose content type is HTML or whose body is not a model
  catalog JSON object SHALL report unavailable, never healthy.

#### Scenario: An inference-scoped probe refines readiness

- **WHEN** check sends, at the `model` depth, a bounded authenticated request
  carrying the selected model's exact ID
- **THEN** success SHALL report the `model` depth, not real-client readiness or
  future availability
- **AND** a provider's refusal of the model SHALL report degraded and name it,
  and an unresolvable model SHALL fail closed, never an endpoint-only success
- **AND** AIGW SHALL retain no probe conversation and request no storage where
  the protocol allows it, and SHALL make no claim about provider retention.

#### Scenario: A credential rejection is terminal for one diagnostic

- **WHEN** an `endpoint` or `model` request receives HTTP 401 or 403
- **THEN** check SHALL report the typed credential failure after one request
- **AND** SHALL NOT repeat it, prompt for credentials or change configuration
- **AND** a 403 whose message names `insufficient_permissions` and no quota,
  balance, credit or exhaustion SHALL be that credential failure, not quota
  exhaustion.

#### Scenario: A capability is intentionally deferred

- **WHEN** a model is present but its client is absent or its provider has not
  been connected
- **THEN** read-only commands SHALL report the exact deferred capability
- **AND** SHALL NOT describe the whole installation as corrupt.

#### Scenario: Status names what is still missing

- **WHEN** `aigw status` reports the deferred state
- **THEN** its detail SHALL say that models are added but no client's endpoint
  or model has been checked
- **AND** when the configuration holds no model it SHALL say that no models
  have been added.

#### Scenario: A team file activated no client

- **WHEN** a team file was applied but no compatible provider Token or client
  selection has been activated
- **THEN** `status` and `check` SHALL show zero enabled clients and the
  deferred activation state in human and JSON output
- **AND** `check` without named clients SHALL exit 1 at every depth, with
  `ok: false` in one JSON document and no endpoint or inference request
- **AND** an environment-backed continuation SHALL name one compatible provider
  variable from availability metadata, never its value or every provider
- **AND** the `next_action` of `aigw sync` SHALL follow the activation state,
  and SHALL NOT be `aigw check` while nothing is selected.

#### Scenario: A disabled client binding has no credential

- **WHEN** a client binding is disabled and its provider's Token is missing,
  while another client is enabled
- **THEN** `status` and `check` SHALL NOT demand that Token
- **AND** no next action SHALL name the disabled binding.

#### Scenario: Optional balance credentials are unavailable

- **WHEN** a checked client passes its configuration, client file, Token and
  endpoint checks but optional balance credentials are unavailable
- **THEN** human and JSON check output SHALL report the depth it reached
- **AND** check SHALL NOT access balance credentials; `aigw provider edit`
  stores them and `aigw provider balance` uses them.

#### Scenario: Recovery is unavailable

- **WHEN** no valid verified snapshot, predecessor or AIGW-owned client
  configuration exists for a recovery command
- **THEN** it SHALL name the failed recovery boundary and exactly one Fix, and
  state that the current configuration or program is the only confirmed state
- **AND** a storage or transaction error SHALL remain only a diagnostic cause.

#### Scenario: A lower-priority recovery source remains valid

- **WHEN** the verified snapshot is absent or invalid but the immediate
  predecessor is valid
- **THEN** `aigw config rollback` SHALL restore that predecessor
- **AND** SHALL NOT fail merely because the preferred source was unusable.

### Requirement: A check lists stored Tokens that no provider uses

`aigw check` without a named client SHALL list, by provider ID, each stored
Token that no provider uses, with the action that removes it. It SHALL read
item names only, prompt for nothing and widen no access, and the listing SHALL
change no client's state, the exit status or the next action. A store that
cannot list without a person SHALL be reported as unable to list.

#### Scenario: A Token outlives its provider

- **WHEN** the store holds a Token for an ID that no provider has
- **THEN** `aigw check` SHALL name that ID and `aigw provider remove <id>`
- **AND** the document SHALL carry no value.

#### Scenario: The credential backend is read-only

- **WHEN** the environment backend holds a Token for an ID that no provider has
- **THEN** `aigw check` SHALL name that ID and `Unset AIGW_TOKEN_<ID> in aigw's environment`
- **AND** SHALL NOT name `aigw provider remove`
- **AND** with several such Tokens the evidence SHALL say to unset each
  provider's `AIGW_TOKEN_<ID>` variable in aigw's environment.

#### Scenario: A check of named clients

- **WHEN** `aigw check claude` runs
- **THEN** it SHALL list nothing and SHALL observe no other provider's
  credential metadata.
