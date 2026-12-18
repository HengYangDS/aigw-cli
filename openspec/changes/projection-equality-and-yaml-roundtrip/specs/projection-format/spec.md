## MODIFIED Requirements

### Requirement: Client projection failure reports verified recovery state

A failed client projection or credential entrypoint finalization after a commit SHALL report whether the
configuration was restored and what became of each client file it touched. Human and JSON output SHALL share that
outcome and fix, naming only a failed client file as `~/…` or as configured outside the home directory and no other
path, credential or internal error. The configuration counts as restored when its file holds the recorded preimage,
even if its backup or checkpoint failed.

#### Scenario: Configuration was restored after projection failure

- **WHEN** a client file rejects the projection and the configuration snapshot is restored - **THEN** the error SHALL
  say that the configuration was restored and what became of each client file it touched - **AND** its fix SHALL act
  on the failed file's cause and then run the same command again.

#### Scenario: Configuration restoration is incomplete

- **WHEN** a client projection fails and restoring the configuration fails - **THEN** the error SHALL report
  incomplete restoration rather than claim a successful rollback - **AND** its fix SHALL be `aigw check --depth
  local`, which inspects the configuration and client files without a request, not the same command again.

#### Scenario: Only the backup or verified checkpoint fails to restore

- **WHEN** a client projection fails, the configuration file itself is restored and the backup or verified checkpoint
  beside it is not - **THEN** the error SHALL report the configuration as restored and name the recovery file that was
  not restored - **AND** it SHALL NOT report a configuration holding its recorded preimage as un-restored.

#### Scenario: Credential entrypoint finalization fails after projection

- **WHEN** client projection succeeds but its credential entrypoint fails finalization and compensation is attempted -
  **THEN** the error SHALL report the observed configuration restoration result - **AND** failed client or entrypoint
  compensation SHALL not conceal that result - **AND** public output SHALL name the failed file only as the
  requirement allows.

### Requirement: A Hermes configuration keeps what AIGW does not own

When AIGW writes Hermes's configuration file, it SHALL change only the model selection, the providers that it owns and
the auxiliary slots that capability `auxiliary-models` gives it. Every other key, and anchors, aliases and merge keys
outside those values, SHALL round-trip unchanged with order and quoting, and no value SHALL wrap. A merge key or
anchor on a value AIGW must rewrite SHALL be refused with a reason naming it. The ownership record SHALL keep one form
across YAML library changes.

#### Scenario: The operator's file holds quoted strings, block scalars and long values

- **WHEN** AIGW projects its providers into a Hermes configuration whose other keys carry quoted strings, block
  scalars and values longer than 80 characters - **THEN** those keys keep their values, their order and their quoting
  - **AND** no value is wrapped onto a second line.

#### Scenario: A block scalar keeps its value

- **WHEN** AIGW projects its providers into a Hermes configuration that holds a folded block scalar which keeps its
  final line breaks, a folded block scalar with a more-indented line, or a literal block scalar with trailing spaces -
  **THEN** the scalar's value is unchanged after the projection and after its withdrawal.

#### Scenario: The ownership record is written by a later build

- **WHEN** a build of AIGW with another release of its YAML library writes the record of the model selection that it
  replaced - **THEN** the record has the bytes that the earlier build wrote for the same file - **AND** the earlier
  build reads it.

#### Scenario: An auxiliary block keeps the keys that AIGW does not write

- **WHEN** AIGW writes `provider` and `model` into an auxiliary block that also holds `timeout`, `extra_body` and
  `reasoning_effort` - **THEN** those keys keep their values, their order and their quoting.

#### Scenario: Anchors, aliases and merge keys in the Hermes file

- **WHEN** AIGW writes a Hermes configuration that defines an anchor, refers to it through an alias outside the values
  AIGW owns, and inherits keys through a merge key - **THEN** every value outside the values AIGW owns SHALL keep its
  value and every alias SHALL read what it read before - **AND** a merge key or anchor on a value AIGW must write
  SHALL be refused with a reason naming it.
