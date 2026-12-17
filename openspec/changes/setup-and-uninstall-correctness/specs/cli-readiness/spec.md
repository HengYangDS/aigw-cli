## MODIFIED Requirements

### Requirement: Check climbs one ladder of evidence

`aigw check [client...] --depth <depth>` SHALL run, for each checked client,
every depth up to the requested one in the order `local`, `endpoint`, `model`
and `client`, with `model` as the default. Every checked client SHALL get a row
naming the deepest depth it reached and claiming nothing beyond it, and a
client SHALL stop at its first failed depth while the other clients continue. A
pass at `endpoint` SHALL name the `model`-depth check as the next step.

#### Scenario: Each depth proves only its own evidence

- **WHEN** a client passes a depth
- **THEN** passing `local` SHALL mean that the configuration is valid, the
  Token is present, the client files match and no `ANTHROPIC_*` or
  `OPENAI_API_KEY` variable conflicts; `endpoint`, that the provider answered
  one authenticated request without a model; `model`, that the selected model
  answered one bounded inference request; and `client`, that a real client
  session completed, as observed for that request and client
- **AND** a present Token, matching client files or an endpoint answer SHALL
  NOT alone show that a real client can authenticate or infer, so `status`
  MAY report such a client ready without claiming either.

#### Scenario: The endpoint depth passes

- **WHEN** `aigw check <client> --depth endpoint` runs and the provider answers
  the request without a model
- **THEN** the client SHALL report the `endpoint` depth and name
  `aigw check <client>` as its next step
- **AND** the `model` depth SHALL NOT have run, in text or in JSON.

#### Scenario: The default depth

- **WHEN** `aigw check` runs without `--depth`
- **THEN** each enabled client SHALL run the `local`, `endpoint` and `model`
  depths, which may use provider quota
- **AND** no client executable SHALL start.

#### Scenario: A client fails at a depth

- **GIVEN** UCloud rejects Hermes's Token with HTTP 401, and Codex has no
  selected model
- **WHEN** `aigw check` runs
- **THEN** Hermes's row SHALL name `endpoint` and the rejection, with
  `aigw provider rotate ucloud` as its Fix, and Codex's row its `local` failure
- **AND** neither SHALL run a deeper depth, while the other clients continue.

#### Scenario: Local checks in detail

- **WHEN** `aigw check --depth local --verbose` runs
- **THEN** it SHALL print every local check and send no request
- **AND** `aigw check --json` SHALL carry every local check with or without
  `--verbose`.
