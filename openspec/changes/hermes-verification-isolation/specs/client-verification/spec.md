## MODIFIED Requirements

### Requirement: Hermes verification reuses installed dependency state

AIGW's disposable Hermes verification SHALL run the installed Hermes on a private copy of the dependency
environment that the configured installation selects, with a private named install-state folder, from a home
holding no link into the operator's native data roots. The probe SHALL NOT repair, install, synchronize,
rebuild, select, collect, or republish the operator's dependencies, tools, launchers, or boot records, nor
activate operator plugins or memory providers.

#### Scenario: Verification keeps the native dependency selection

- **WHEN** the configured installation records a selected dependency environment
- **THEN** the probe runs on a copy of exactly that environment, started with the command that the installed
  launcher reports for itself and that copy's interpreter
- **AND** the operator's environments, their selection record, leases and locks are unchanged afterwards, even
  when no operator process leases the selected environment.

#### Scenario: Hermes keeps installation state under its data root

- **WHEN** the installed Hermes resolves its committed dependency environment and managed tools from the data
  root of the configured Hermes home
- **THEN** AIGW observes the native client version and completes one bounded request from a disposable home
  outside the operator's native data roots
- **AND** Hermes keeps every lock, marker, and boot record of the probe in the named folder of the disposable
  home
- **AND** removing the disposable home leaves the operator's Hermes configuration, installation state, and
  launchers unchanged.

#### Scenario: Installation state cannot be shared

- **WHEN** the host refuses to copy the selected environment into the disposable home
- **THEN** verification fails before starting Hermes
- **AND** it does not provision another dependency environment, retry, or disclose private paths.

#### Scenario: Installed dependencies include native plugin members

- **WHEN** default or live named profiles contribute plugin or memory-provider members to the committed
  dependency environment
- **THEN** the copy carries those members as Hermes installed them, editable members still naming their
  sources, without copying credentials or profile configuration
- **AND** the inference probe disables plugin and memory-provider activation.

#### Scenario: Native launch effects cannot be isolated

- **WHEN** the installed launcher cannot report its runtime command, or reports one that is not a Hermes
  start-up command
- **THEN** AIGW refuses verification before starting the client
- **AND** it does not provision dependencies, modify client configuration, or claim readiness
- **AND** the refusal discloses no credential diagnostics.

#### Scenario: Required installation state is unavailable

- **WHEN** the configured installation records no selected environment, or records one that is missing or lies
  outside the installation, or two installations of one data root record the installed checkout
- **THEN** verification fails before starting Hermes and names Hermes's own repair as the remedy
- **AND** it does not repair, provision another dependency environment, retry, or disclose private paths.

#### Scenario: Start-up maintenance is owed to the operator

- **WHEN** the operator's checkout carries the marker of an unfinished dependency update or refresh, or the
  selected environment is older than a day and no operator process leases it
- **THEN** the probe neither repairs nor collects, and the marker, the environment, and its selection record are
  unchanged afterwards
- **AND** a checkout that a killed update left half-moved is restored only as every start of the installed
  Hermes restores it.

#### Scenario: The installed Hermes predates the named folder

- **WHEN** the checkout's install stamp records a release before the first that honours a named install-state
  folder, or records none
- **THEN** verification refuses before copying the environment and names Hermes's update as the remedy
- **AND** it starts no Hermes command but the launcher's report.
