## MODIFIED Requirements

### Requirement: Native warning symbols are diagnostics

A native diagnostic line whose first visible character is an explicit warning or error symbol, `⚠`, `✗`, `✖`, `✘` or
`❌`, SHALL count as a warning in every check that rejects explicit native warnings. Check marks, progress glyphs and
symbols inside a line SHALL NOT.

#### Scenario: Hermes reports an out-of-sync installation

- **WHEN** Hermes exits zero after printing a line that starts with `⚠`
- **THEN** the client-depth check SHALL report that line as a notice and SHALL NOT fail for it
- **AND** the verdict SHALL rest on the session's answer.

#### Scenario: A client prints ordinary progress

- **WHEN** a client prints `session_id:`, a `✓` result or a `↻` resume line
- **THEN** that line SHALL NOT be a warning.

## ADDED Requirements

### Requirement: A client's diagnostic fails only for configuration AIGW writes

The client-depth check SHALL fail on a native warning or error that names a configuration key AIGW writes for that
client, and SHALL NOT fail on any other. Each adapter SHALL declare the dotted configuration keys it writes,
computed from the structures that write them.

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

### Requirement: A diagnostic that names no owned key is a notice

A native warning or error that names no configuration key AIGW writes SHALL become a notice, and the verdict SHALL
rest on the session's answer. The notice SHALL be shown with `--verbose` and carried in the JSON document, bounded
and redacted as the report of a failed session is, with AIGW's own message naming none of the client's sentences.

#### Scenario: A reader asks for the notice

- **WHEN** a check passes with a notice and the reader runs it with `--verbose`
- **THEN** the output SHALL show the client's bounded, redacted lines
- **AND** the JSON document SHALL carry them in `clients[].notices`
- **AND** without `--verbose`, the text output SHALL omit them.

#### Scenario: A notice repeats every time

- **WHEN** a client prints the same warning on every session
- **THEN** the notice SHALL be reported on every check that runs one
- **AND** SHALL NOT change the verdict.
- **AND** the same warning printed more than once in one check SHALL be reported once.

#### Scenario: A session fails after it warned

- **WHEN** a client prints a notice and then its session fails
- **THEN** the check SHALL keep the notice beside the failure
- **AND** `--verbose` SHALL show the client's lines among the failing client's report.

#### Scenario: A client prints more warnings than a check keeps

- **WHEN** a client prints more distinct notices than the check keeps, one per turn
- **THEN** the check SHALL keep at most the number of lines a report may show, four
- **AND** SHALL NOT merge two different warnings into one.
