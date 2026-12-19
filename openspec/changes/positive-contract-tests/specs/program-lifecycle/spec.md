## REMOVED Requirements

### Requirement: The self commands own the program lifecycle

**Reason**: Its scenarios named former program commands and a former flag instead of the commands the lifecycle has.
**Migration**: Added as 'The self commands are the only program lifecycle commands', which names the five self commands and refuses an undeclared command or flag.

### Requirement: Official archives embed only the declared public release source

**Reason**: Its scenarios named the retired GitLab variables instead of the declared release source variables.
**Migration**: Added as 'Official archives embed only the declared release source variables', which names the two allowed variables and refuses any other `AIGW_<provider>_RELEASE_ORIGIN` or `AIGW_<provider>_RELEASE_REPOSITORY` variable.

## ADDED Requirements

### Requirement: The self commands are the only program lifecycle commands

AIGW's own program SHALL be installed, updated, rolled back, removed and
described only through `aigw self install`, `aigw self update`,
`aigw self rollback`, `aigw self uninstall` and `aigw self status`.
`aigw self rollback` SHALL restore only the retained program, and
`aigw config rollback` only configuration and client configuration files.

#### Scenario: An undeclared command is run

- **WHEN** an operator runs a command outside the command tree, such as
  `aigw undeclared`
- **THEN** AIGW SHALL refuse it as an unknown command before any effect.

#### Scenario: An undeclared flag on self update is used

- **WHEN** an operator runs `aigw self update --undeclared`
- **THEN** it SHALL fail as an unknown flag, because `--archive` selects a
  local archive.

#### Scenario: Program and configuration rollbacks stay apart

- **WHEN** `aigw self rollback` completes
- **THEN** `aigw.toml`, its backup and every client configuration file SHALL be
  unchanged
- **AND** after `aigw config rollback` completes, the active and retained
  programs SHALL be unchanged.

### Requirement: Official archives embed only the declared release source variables

An official build SHALL embed the public GitHub release origin and
repository as its only release source. The release source variables SHALL be
exactly `AIGW_GITHUB_RELEASE_ORIGIN` and `AIGW_GITHUB_RELEASE_REPOSITORY`; a
build or a run that sets any other `AIGW_<provider>_RELEASE_ORIGIN` or
`AIGW_<provider>_RELEASE_REPOSITORY` variable SHALL be refused wherever a
release source is resolved, and the error SHALL name the variable to unset.

#### Scenario: A build environment names an undeclared release source variable

- **WHEN** release construction runs with a release source variable other
  than the two declared ones, such as `AIGW_GITLAB_RELEASE_ORIGIN`, set
- **THEN** it SHALL refuse before building and name the variable to unset.

#### Scenario: An operator updates with an undeclared release source variable set

- **WHEN** `aigw self update` runs with such a variable set
- **THEN** it SHALL refuse before network access and name the variable to
  unset
- **AND** the embedded GitHub source SHALL remain the only release source.

#### Scenario: The declared release source is used

- **WHEN** `aigw self update` runs with `AIGW_GITHUB_RELEASE_ORIGIN` and
  `AIGW_GITHUB_RELEASE_REPOSITORY` set
- **THEN** it SHALL read that GitHub source and no other.
