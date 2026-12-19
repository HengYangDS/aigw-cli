## MODIFIED Requirements

### Requirement: Every result-reporting command offers JSON

Every command that reports a result SHALL accept `--json` and write exactly one
JSON document to standard output. A command whose output is a foreign format,
such as a shell completion script, an exported team file or a credential
protocol, SHALL NOT accept `--json`.

#### Scenario: A script verifies a client

- **WHEN** `aigw check codex --depth client --json` completes
- **THEN** standard output SHALL contain one JSON document with `ok` and
  Codex's result, including the depth it reached.

#### Scenario: A foreign format is requested as JSON

- **WHEN** `aigw completion zsh --json` runs
- **THEN** the command SHALL refuse the flag.

#### Scenario: A script turns JSON off

- **WHEN** a command receives `--json=false`, alone or after `--json`
- **THEN** its output SHALL be human, and a later `--json` SHALL select JSON
  again
- **AND** a flag after `--` SHALL not count as `--json`, and a value that does
  not parse as a boolean SHALL leave the setting before it.
