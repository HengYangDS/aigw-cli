## ADDED Requirements

### Requirement: A withdrawal refuses a client file that still holds AIGW's content without its record

A withdrawal SHALL refuse, before it changes any file, when a client file
still holds AIGW's own content and AIGW's ownership record of that file is
missing. The refusal SHALL name the client, the file, the content that remains
and the missing record, and how to resolve it. A client file that holds none
of AIGW's content SHALL remain unchanged without refusal.

#### Scenario: Claude Code settings keep AIGW's helper without its record

- **WHEN** AIGW's record of Claude Code's settings is missing and
  `apiKeyHelper` in the settings still invokes AIGW's credential command
- **THEN** the withdrawal SHALL refuse, naming the settings file, the missing
  record, and `apiKeyHelper`, `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`,
  `ANTHROPIC_API_KEY`, `ANTHROPIC_MODEL`, `model` and `modelOverrides` as what
  to restore the record for or remove by hand
- **AND** the settings file SHALL stay unchanged.

#### Scenario: Claude Desktop profile keeps AIGW's entry without its record

- **WHEN** AIGW's record of Claude Desktop's profile is missing and the AIGW
  profile file exists or Claude Desktop's configuration still holds AIGW's
  profile entry
- **THEN** the withdrawal SHALL refuse, naming the profile file, the missing
  record and the entry and `appliedId` to remove from the configuration
- **AND** the profile and configuration files SHALL stay unchanged.

#### Scenario: Codex configuration keeps AIGW's provider without its record

- **WHEN** AIGW's record of Codex's configuration is missing and the
  configuration still holds a `[model_providers.aigw]` table or a line marked
  as managed by AIGW
- **THEN** the withdrawal SHALL refuse, naming the configuration file, the
  missing record and the content found
- **AND** the configuration file SHALL stay unchanged.

#### Scenario: Hermes configuration keeps AIGW's providers without its record

- **WHEN** AIGW's record of Hermes's configuration is missing and the
  configuration still holds a provider named `aigw` or beginning `aigw-`, or a
  provider whose `key_cmd` invokes AIGW's credential command
- **THEN** the withdrawal SHALL refuse, naming the configuration file, the
  missing record and the provider entries
- **AND** the configuration file SHALL stay unchanged.

#### Scenario: A file without AIGW's content stays unchanged

- **WHEN** a client file holds none of AIGW's content and AIGW's record of it
  is missing
- **THEN** the withdrawal SHALL leave the file unchanged and report nothing to
  withdraw.

### Requirement: A withdrawal without the first record restores no value

A withdrawal without AIGW's first ownership record SHALL NOT restore or delete
any value as a presumed original. It SHALL remove only entries that AIGW's
record of owned settings names, restoring the original value that record holds
for each, and SHALL keep every other entry as the user set it.

#### Scenario: Claude Code keeps the user's own settings without the first record

- **GIVEN** AIGW's record of the original Claude Code settings is missing
- **AND** the settings hold the user's own `ANTHROPIC_AUTH_TOKEN`,
  `ANTHROPIC_API_KEY`, `ANTHROPIC_MODEL`, `model` and `apiKeyHelper`
- **WHEN** Claude Code is withdrawn
- **THEN** each of those values SHALL remain as the user set it
- **AND** only entries named by AIGW's record of owned settings SHALL be
  removed, and the file SHALL be deleted only when withdrawal leaves it empty.

#### Scenario: No record restores nothing

- **WHEN** Claude Code's settings hold no AIGW content and neither AIGW record
  exists
- **THEN** the withdrawal SHALL report the settings already restored and leave
  the file unchanged.
