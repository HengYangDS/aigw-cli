## MODIFIED Requirements

### Requirement: Client convergence is scoped and monotonic

AIGW SHALL derive each client's state from that client's entry and its
selected model, provider, family, Adapter, and credential backend. Only the
client's entry owns its selection and enabled intent. Setup, selection, sync,
and readiness SHALL require no global selection, other client's entry, or
external compatibility product. Discovery SHALL not create native state or
enable a client. Projection SHALL preserve unrelated fields and reject changed
preimages.

#### Scenario: A client is discovered but not configured

- **WHEN** discovery finds a supported executable whose native state has not
  been initialized or given a selection
- **THEN** AIGW SHALL report it as available without creating its configuration
- **AND** synchronization and readiness of other clients remain unaffected.

#### Scenario: Both clients are selected independently

- **WHEN** an operator selects one model for Codex and one for Claude Code in
  separate operations
- **THEN** both clients' selections remain
- **AND** readiness requires no additional aggregate selection operation.

#### Scenario: An ordinary configuration edit affects one client

- **WHEN** a provider, model, or family edit changes one client's configuration
  files
- **THEN** the configuration transaction SHALL plan and apply only the affected
  client set in admission order
- **AND** another client's external edits and ownership state SHALL remain
  byte-identical, without being inspected as a prerequisite for that edit.

#### Scenario: A shared edit affects multiple clients

- **WHEN** an edit changes the configuration files of several clients
- **THEN** all affected clients SHALL participate in the same guarded
  transaction and existing reverse compensation contract
- **AND** explicit synchronization SHALL still reconcile its entire requested
  client scope, including unchanged configuration.

#### Scenario: One client is absent

- **WHEN** a valid selection belongs to a client that is not installed
- **THEN** AIGW records that capability as deferred
- **AND** the installed client's independent selection remains usable.

#### Scenario: An external compatibility endpoint is absent

- **WHEN** no local compatibility service is installed
- **THEN** AIGW remains usable with any configured native HTTPS endpoint
- **AND** no external-gateway file, process, service, port, or lifecycle state
  is required.

#### Scenario: Cancellation precedes mutation admission

- **WHEN** setup, selection, projection, or synchronization observes a
  cancelled request at its mutation boundary
- **THEN** it returns cancellation without starting that boundary's writes
- **AND** setup restores any Token already prepared before cancellation was
  observed, subject to the existing credential ownership guard.

#### Scenario: Preparation observes cancellation before persistence

- **WHEN** snapshot capture or projection preflight completes with the request
  cancelled
- **THEN** configuration persistence does not start
- **AND** existing configuration, backup, verified snapshot and client files
  remain unchanged.

#### Scenario: Cancellation prevents a later client projection

- **WHEN** cancellation is observed before the next client adapter starts
- **THEN** that adapter performs no writes
- **AND** the registry compensates prior adapters in reverse order and the
  enclosing transaction compensates its configuration
- **AND** cancellation and any recovery conflicts remain inspectable errors.

#### Scenario: Cancellation follows the last admitted projection

- **WHEN** the last admitted adapter completes successfully after cancellation
  arrives during its synchronous operation
- **THEN** the completed transaction remains successful
- **AND** no post-completion cancellation check undoes its committed result.

#### Scenario: A sync leaves files that its own resolution already matches

- **WHEN** synchronization resolves a client's selection to the values it
  resolved before, including a family that lists no variants compared with the
  same family holding an empty variant map
- **THEN** the client's files SHALL remain byte-identical
- **AND** the comparison SHALL rest on the fields the route owns, so a change to
  the models a client lists beside its selection rewrites nothing.

#### Scenario: A rollback of a Codex retry budget

- **WHEN** a configuration change or its rollback alters only a value that Codex's projection writes, such as one of its retry budgets
- **THEN** Codex SHALL be detected as changed from the whole resolved runtime it had before and after, and its files SHALL be reconciled
- **AND** a client whose resolved runtime and listed models are unchanged SHALL write nothing.
