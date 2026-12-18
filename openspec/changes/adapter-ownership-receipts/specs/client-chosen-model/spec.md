## MODIFIED Requirements

### Requirement: Claude Code's own model is reported as it stands

When Claude Code's settings name a model of their own while the connection that AIGW wrote is intact, `aigw status`
and `aigw check` SHALL name that value beside AIGW's selection, in human output and as `client_model` in JSON. A
command that writes none of Claude Code's settings SHALL leave that model as the file holds it. A `model` value that
is not a string SHALL make the settings unreadable rather than count as no model preference.

#### Scenario: A command that writes none of Claude Code's settings leaves its model

- **GIVEN** Claude Code's settings name `opus[1m]`, which AIGW's selection does not name
- **WHEN** a command that writes none of Claude Code's settings runs
- **THEN** the settings SHALL hold `opus[1m]` afterwards, as they did before.

#### Scenario: A command rewrites Claude Code's settings

- **GIVEN** Claude Code's settings name `opus[1m]` and a command rewrites another value that they hold, such as the
  provider's endpoint or the forwarding
- **WHEN** the command runs
- **THEN** whether it replaces `opus[1m]` with AIGW's selection SHALL be decided by the Change about Claude Code's
  own model, and this requirement SHALL neither permit nor forbid it.

#### Scenario: Status names Claude Code's own model

- **GIVEN** Claude Code's settings name `opus[1m]` and AIGW selected another model for it
- **WHEN** `aigw status` runs
- **THEN** Claude Code's row SHALL name `opus[1m]` as its own model preference, and AIGW's selection
- **AND** the JSON document SHALL carry both values.

#### Scenario: The model value is not a string

- **GIVEN** Claude Code's settings hold `"model": 7` while the rest of AIGW's connection is intact
- **WHEN** `aigw status` or `aigw check` inspects the settings
- **THEN** it SHALL report the settings as unreadable and SHALL NOT report the model as absent.
