## ADDED Requirements

### Requirement: Hermes verification proves the auxiliary slots that AIGW writes

When the selection has an auxiliary model, Hermes verification at the `client` depth SHALL make one bounded request
through Hermes's own auxiliary client for each auxiliary slot that AIGW writes, with the timeout that Hermes gives
that slot's task. It SHALL report the client depth only when each request reaches the route that AIGW wrote into its
slot, without falling back to another route, and returns the verification marker.

#### Scenario: Every written slot answers on its route

- **WHEN** AIGW writes the approval and compression slots and each route answers within its timeout
- **THEN** verification makes exactly one auxiliary request for each of those slots, after the chat probe and from
  its disposable home
- **AND** it reports the client depth with a scope that names the slots it proved.

#### Scenario: Hermes falls back to another route

- **WHEN** a written slot's route fails or exceeds Hermes's timeout for its task, and Hermes answers from another
  route
- **THEN** verification fails, naming the slot, the route that AIGW wrote, and that Hermes fell back
- **AND** it does not report the client depth.

#### Scenario: Hermes routes a slot elsewhere

- **WHEN** Hermes sends a written slot's request to a provider or model other than the one that AIGW wrote into it
- **THEN** verification fails, naming the slot, the route that AIGW wrote and the route that Hermes used.

#### Scenario: The auxiliary answer is missing or the request fails

- **WHEN** a written slot's request ends with an error on its own route, or its answer lacks the verification marker,
  or Hermes prints an explicit native warning while serving it
- **THEN** verification fails, naming the slot and the cause category, without the answer, the error text, the
  diagnostic, Token material or private paths.

#### Scenario: A slot's request outlives the verification bound

- **WHEN** a written slot's request does not end within verification's bound for one request
- **THEN** verification fails, naming the slot and the bound
- **AND** the disposable home is released as it is after the chat probe.

#### Scenario: The user set a slot

- **WHEN** the user set the title-generation slot and AIGW writes the other slots
- **THEN** verification makes no request for the title-generation slot
- **AND** its scope does not name that slot.

#### Scenario: No slot is AIGW's to prove

- **WHEN** the selection has no auxiliary model, or every slot is the user's or withheld
- **THEN** verification makes no auxiliary request
- **AND** its scope claims no auxiliary slot.
