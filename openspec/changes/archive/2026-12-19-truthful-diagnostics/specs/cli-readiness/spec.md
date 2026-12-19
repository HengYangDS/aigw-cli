## MODIFIED Requirements

### Requirement: The verified snapshot stays bound to the current configuration

The configuration store SHALL own the verified snapshot's admission, bounded
locking, guarded writing and compensation, and live requests SHALL run outside
the lock. `aigw check --depth client` SHALL write the snapshot only while its
configuration remains current and SHALL NOT create or certify missing
configuration. Reads SHALL consume one complete JSON document, and writing and
reading SHALL share one nonempty set of distinct supported clients that equals
the configuration's enabled clients.

#### Scenario: Invalid snapshot content or client scope

- **WHEN** a stored verified snapshot holds an additional JSON value or
  trailing malformed content, or its clients are none, repeated or unsupported
- **THEN** reading SHALL fail rather than certify the valid prefix
- **AND** a write with an invalid client scope SHALL preserve the
  configuration, its backup and the previous snapshot.

#### Scenario: A snapshot names another client scope than the configuration

- **WHEN** a snapshot is written or read with clients that differ from the
  enabled clients of its configuration
- **THEN** the store SHALL refuse it, naming `aigw check --depth client` to
  write a matching snapshot
- **AND** the configuration, its backup and the previous snapshot SHALL remain
  unchanged.

#### Scenario: Configuration changes before the check completes

- **WHEN** a client-depth check completes after the configuration changed
- **THEN** admission SHALL fail, naming `aigw check --depth client` to rerun
- **AND** the configuration and any newer snapshot SHALL remain unchanged.

#### Scenario: An external editor changes configuration during the snapshot write

- **WHEN** the store sees a changed configuration after writing the snapshot
- **THEN** it SHALL compensate only its unchanged snapshot postimage
- **AND** it SHALL preserve an intervening snapshot replacement and report any
  incomplete compensation.

#### Scenario: The caller's view changes the written configuration

- **WHEN** the store re-applies the caller's view to the written snapshot and
  it differs from the configuration the caller intended
- **THEN** the write SHALL be refused, compensated and reported as a changed
  configuration, naming `aigw check --depth client` to rerun.

#### Scenario: Snapshot admission is cancelled

- **WHEN** the command is cancelled while waiting for the mutation lock
- **THEN** admission SHALL return the cancellation without a snapshot
- **AND** the other mutation SHALL keep ownership of its lock.

#### Scenario: A verified recovery snapshot is requested

- **WHEN** a caller requests the configuration with its verified snapshot
- **THEN** the configuration store SHALL establish that their saved meanings
  match before returning verified recovery state
- **AND** formatting-only differences SHALL preserve the exact captured bytes
- **AND** a mismatch SHALL fail without changing the configuration, its backup
  or the snapshot, without relying on a downstream caller to repeat the check.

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
