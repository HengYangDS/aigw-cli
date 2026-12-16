## MODIFIED Requirements

### Requirement: Client verification runs outside a parent agent session

A client-depth check SHALL start each native client without the variables
through which a parent agent session configures its own client, and with the
user's own settings for that client, so that a check run from inside such a
session verifies the client's own files and credential command as the user's
own use of the client would. A Claude Code check SHALL also start the client
without `ANTHROPIC_CUSTOM_HEADERS`, whose headers would reach the selected
provider beside the files that AIGW wrote.

#### Scenario: The check runs inside a Claude Code session

- **WHEN** `aigw check --depth client` runs inside a parent Claude Code
  session, which sets its marker, its host and session variables and its
  model mapping
- **THEN** the native client SHALL start without them
- **AND** it SHALL start with the user's own connection, runtime and
  provider-choice settings
- **AND** the result SHALL match the same check run outside that session.

#### Scenario: The caller sets custom headers for a gateway

- **GIVEN** the environment that runs the check sets `ANTHROPIC_CUSTOM_HEADERS`
- **WHEN** `aigw check claude --depth client` starts Claude Code
- **THEN** Claude Code SHALL start without that variable
- **AND** `aigw check claude --depth local` SHALL report it as a conflicting
  variable by name, never by value.
