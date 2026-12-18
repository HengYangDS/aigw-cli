## ADDED Requirements

### Requirement: An incomplete ownership record is refused before a withdrawal changes a file

AIGW SHALL treat Claude Code's settings record and Claude Desktop's ownership record as unreadable unless their
version, writer, digest and every field of the original snapshot are present and shaped as AIGW writes them, and
SHALL refuse a withdrawal before it changes any file when either record is incomplete. An optional field that a
later release adds SHALL remain absent from an older record without making it incomplete.

#### Scenario: Claude Code's record lacks an original value

- **WHEN** AIGW's record of Claude Code's settings state lacks `original.environment.ANTHROPIC_BASE_URL`, or its
  `original` is absent or null
- **THEN** the withdrawal SHALL refuse with the record named as unreadable
- **AND** the settings file SHALL stay unchanged.

#### Scenario: Claude Desktop's record lacks an original value

- **WHEN** AIGW's ownership record of Claude Desktop lacks `original.standard_mode` or `original`
- **THEN** the withdrawal SHALL refuse with the record named as unreadable
- **AND** the profile and configuration files SHALL stay unchanged.

#### Scenario: A complete record withdraws

- **WHEN** the records hold every original field and their digests match
- **THEN** the withdrawal SHALL proceed as before.

### Requirement: Claude Desktop keeps the profile entries the user had

A Claude Desktop withdrawal SHALL restore an `entries` array that existed originally with no other entries as an
empty array rather than deleting the key. A projection whose AIGW entry already equals the desired entry SHALL leave
that entry in its place when another profile entry follows it.

#### Scenario: The original configuration held an empty entries array

- **GIVEN** Claude Desktop's `_meta.json` held `"entries": []` before AIGW wrote its profile
- **WHEN** Claude Desktop is withdrawn and no other profile entry remains
- **THEN** `_meta.json` SHALL hold `"entries": []`.

#### Scenario: The entry is unchanged and another profile follows it

- **GIVEN** the user appended another profile entry after AIGW's entry
- **WHEN** AIGW plans a projection whose AIGW entry is unchanged
- **THEN** AIGW's entry SHALL keep its position before the user's entry.

### Requirement: Claude Desktop compares each profile entry by every property it carries

Claude Desktop's selection check SHALL compare the single entry whose ID is AIGW's with the ID and name AIGW
writes; a missing or duplicated entry SHALL count as changed. An inference model entry SHALL be accepted only with
the properties `name`, `labelOverride` and `behavesAs` as strings; any other property or type SHALL count as
changed.

#### Scenario: A renamed entry sits beside a duplicate

- **WHEN** `_meta.json` holds AIGW's renamed entry and another entry with AIGW's ID
- **THEN** the selection check SHALL report the entry as changed.

#### Scenario: A model entry carries an unknown property

- **WHEN** a profile model entry holds a property other than `name`, `labelOverride` or `behavesAs`
- **THEN** the selection check SHALL report the model as changed.
