## ADDED Requirements

### Requirement: Readiness judges Claude Code's settings as synchronization will

When Claude Code's settings do not match the selection, `aigw status` and `aigw check` SHALL run synchronization's
guard on the file without writing it, including the owned-settings record and the original values it names, and
SHALL report an unreadable record or an outside edit as the conflict or unreadable file that synchronization
refuses rather than as drift that `aigw sync` repairs.

#### Scenario: The owned-settings record is unreadable

- **GIVEN** Claude Code's settings differ from the selection and AIGW's record of owned settings cannot be decoded
- **WHEN** `aigw status` runs
- **THEN** it SHALL report the record as unreadable, naming its file.

#### Scenario: A restored setting differs from the record's original

- **GIVEN** AIGW restored a setting to the original value its record names, and the user later changed it again
- **WHEN** `aigw status` runs
- **THEN** it SHALL report Claude Code as not synchronized, naming `aigw sync`.
