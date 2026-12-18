## MODIFIED Requirements

### Requirement: A client's diagnostic fails only for configuration AIGW writes

The client-depth check SHALL fail on a native warning or error that names a configuration key AIGW writes for that
client, and SHALL NOT fail on any other. Each adapter SHALL declare the dotted configuration keys it writes,
computed from the structures that write them. Classification SHALL judge each diagnostic record on its own: an
owned key on any record fails, taking precedence over notices; the model-metadata warning fails only on a record
that names the selected model.

#### Scenario: A client deprecates a key AIGW does not write

- **WHEN** Codex reports `[features].multi_agent` as deprecated before a turn
- **THEN** the client-depth check SHALL NOT fail for it
- **AND** SHALL show the line as a notice with `--verbose`
- **AND** SHALL pass when the answer carries AIGW's marker.

#### Scenario: A client complains about a key AIGW writes

- **WHEN** a client's diagnostic names a key of the adapter's declaration
- **THEN** the client-depth check SHALL fail, naming that key and what to change
- **AND** AIGW's message SHALL carry none of the client's sentences.

#### Scenario: A diagnostic names something that is not a configuration key

- **WHEN** a diagnostic quotes a value, a sentence, or a provider's request field in backticks
- **THEN** it SHALL be a notice, not an owned-key failure.

#### Scenario: A diagnostic names another provider's table

- **WHEN** a diagnostic names a provider entry that AIGW does not write, such as `[model_providers.native].base_url`
- **THEN** it SHALL be a notice, not an owned-key failure
- **AND** the same SHALL hold for a field name alone, such as `base_url` or `wire_api`
- **AND** the declaration SHALL name each owned provider entry concretely, never with a wildcard.

#### Scenario: An adapter writes a key its declaration omits

- **WHEN** an adapter's projection writes a configuration key that its declaration does not name
- **THEN** that adapter's test SHALL fail.

#### Scenario: Another record names the selected model beside an unrelated warning

- **WHEN** one diagnostic record warns that metadata for another model fell back to fallback metadata, and a
  separate record names the selected model without the warning
- **THEN** the check SHALL classify the warning as a notice and SHALL NOT fail.

#### Scenario: An owned warning follows another model's warning

- **WHEN** a client warns about another model's metadata and then warns about a key AIGW writes
- **THEN** the check SHALL fail, naming that key.

#### Scenario: A diagnostic names a descendant of an owned key

- **WHEN** a diagnostic names `env.ANTHROPIC_BASE_URL.path` and the declaration holds `env.ANTHROPIC_BASE_URL`
- **THEN** the check SHALL fail and name `env.ANTHROPIC_BASE_URL`.

## ADDED Requirements

### Requirement: Claude Code's primary check refuses a session that reports another model

A client-depth check of Claude Code on its primary route SHALL fail when the session reports a model other than the
selected upstream model, and SHALL pass that comparison when the session reports no model.

#### Scenario: The session reports the selected model

- **WHEN** Claude Code's session reports the selected upstream model
- **THEN** the check SHALL pass the model comparison.

#### Scenario: The session reports another model

- **WHEN** Claude Code's session reports a model other than the selected upstream model
- **THEN** the check SHALL fail, naming the reported model and the selected model.
