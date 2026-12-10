# Delta: auxiliary-models

## MODIFIED Requirements

### Requirement: A client's auxiliary model is the listed model of the auxiliary family

A client's auxiliary model SHALL be the model of the selected family's auxiliary family on the selected model's
provider that admits the selected protocol and whose model ID equals its family ID. Where that provider lists no such
model, it SHALL be the first model of that family, in configuration order, that admits the protocol. The client SHALL
have none when the selected family declares no auxiliary family or no model of it exists there.

#### Scenario: The provider serves the auxiliary family

- **GIVEN** Claude Code selects `dmxapi/claude-opus-5-5-cc` on `anthropic`, its family declares
  `auxiliary = 'claude-haiku-5-5'`, and DMXAPI lists `claude-haiku-5-5` and then `claude-haiku-5-5-cc` in that
  family on `anthropic`
- **WHEN** AIGW resolves Claude Code's selection
- **THEN** its auxiliary model SHALL be `dmxapi/claude-haiku-5-5`.

#### Scenario: A variant is declared before the family's own model

- **GIVEN** the auxiliary family `claude-haiku-5-5` lists `claude-haiku-5-5-cc` and then `claude-haiku-5-5` on the
  selected provider and protocol
- **WHEN** AIGW resolves a selection whose family declares that auxiliary family
- **THEN** its auxiliary model SHALL be `claude-haiku-5-5`
- **AND** declaring the two in the other order SHALL resolve the same model.

#### Scenario: The provider serves only variants of the auxiliary family

- **GIVEN** the selected provider lists `claude-haiku-5-5-cc` and `claude-haiku-5-5-ssvip`, in that order, and no
  model whose ID equals the auxiliary family's ID
- **WHEN** AIGW resolves the selection
- **THEN** its auxiliary model SHALL be `claude-haiku-5-5-cc`.

#### Scenario: The provider does not serve the auxiliary family on the protocol

- **WHEN** the selected family declares an auxiliary family and the selected provider has no model of it that
  admits the selected protocol
- **THEN** the client SHALL have no auxiliary model.

#### Scenario: The selected family declares no auxiliary family

- **WHEN** the selected family declares no `auxiliary`
- **THEN** the client SHALL have no auxiliary model and AIGW SHALL write no auxiliary setting for it.
