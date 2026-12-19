# auxiliary-models Specification

## Purpose

Define a client's auxiliary model, the model of the family that the selected family names for the client's
auxiliary work: how AIGW finds it for each selection, which settings of Claude Code and Hermes carry it, how AIGW's
reports name it, and what the previous release does with those settings.

## Requirements

### Requirement: A family names its auxiliary family

A family in the configuration and in a team file MAY declare `auxiliary`, the ID of another declared family whose
model does a client's auxiliary work. AIGW SHALL refuse a configuration or team file whose `auxiliary` names the
family itself or a family that it does not declare, and SHALL name the family and the field in the refusal.
`aigw config export` SHALL write the field where it is declared.

#### Scenario: A family declares its auxiliary family

- **GIVEN** the families `claude-opus-5-5` and `claude-haiku-5-5`, and `claude-opus-5-5` declares
  `auxiliary = 'claude-haiku-5-5'`
- **WHEN** AIGW loads the configuration and exports it
- **THEN** the configuration SHALL load
- **AND** the export SHALL carry `auxiliary = 'claude-haiku-5-5'` for `claude-opus-5-5`.

#### Scenario: The auxiliary family is not declared

- **WHEN** a family declares `auxiliary = 'claude-haiku-9'` and no family `claude-haiku-9` is declared
- **THEN** AIGW SHALL refuse the configuration and name the family and `auxiliary`
- **AND** no file SHALL change.

#### Scenario: A family names itself

- **WHEN** the family `claude-haiku-5-5` declares `auxiliary = 'claude-haiku-5-5'`
- **THEN** AIGW SHALL refuse the configuration and name the family and `auxiliary`.

### Requirement: A client's auxiliary model is the listed model of the auxiliary family

A client's auxiliary model SHALL be the model of the selected family's auxiliary family on the selected model's
provider that admits the selected protocol and whose model ID equals its family ID. Where that provider lists no such
model, it SHALL be the first model of that family, in configuration order, that admits the protocol. The client SHALL
have none when the selected family declares no auxiliary family or no model of it exists there.

#### Scenario: The provider serves the auxiliary family

- **GIVEN** Claude Code selects `dmxapi/claude-opus-5-5-cc` on `anthropic`, its family declares
  `auxiliary = 'claude-haiku-5-5'`, and DMXAPI lists `claude-haiku-5-5` and then `claude-haiku-5-5-cc` in that
  family on `anthropic`
- **WHEN** AIGW resolves Claude Code's selection
- **THEN** its auxiliary model SHALL be `dmxapi/claude-haiku-5-5`.

#### Scenario: A variant is declared before the family's own model

- **GIVEN** the auxiliary family `claude-haiku-5-5` lists `claude-haiku-5-5-cc` and then `claude-haiku-5-5` on the
  selected provider and protocol
- **WHEN** AIGW resolves a selection whose family declares that auxiliary family
- **THEN** its auxiliary model SHALL be `claude-haiku-5-5`
- **AND** declaring the two in the other order SHALL resolve the same model.

#### Scenario: The provider serves only variants of the auxiliary family

- **GIVEN** the selected provider lists `claude-haiku-5-5-cc` and `claude-haiku-5-5-ssvip`, in that order, and no
  model whose ID equals the auxiliary family's ID
- **WHEN** AIGW resolves the selection
- **THEN** its auxiliary model SHALL be `claude-haiku-5-5-cc`.

#### Scenario: The provider does not serve the auxiliary family on the protocol

- **WHEN** the selected family declares an auxiliary family and the selected provider has no model of it that
  admits the selected protocol
- **THEN** the client SHALL have no auxiliary model.

#### Scenario: The selected family declares no auxiliary family

- **WHEN** the selected family declares no `auxiliary`
- **THEN** the client SHALL have no auxiliary model and AIGW SHALL write no auxiliary setting for it.

### Requirement: Status, check and previews name each client's auxiliary model

`aigw status`, `aigw check` and every selection preview SHALL name each client's auxiliary model as
`auxiliary_model` (`provider/model`). For a client that has none, or whose slot AIGW does not write, they SHALL omit
`auxiliary_model` and say why in `auxiliary_detail`. The text output SHALL say the same in one line per client.

#### Scenario: A client has an auxiliary model

- **GIVEN** Claude Code's auxiliary model is `dmxapi/claude-haiku-5-5`
- **WHEN** a person runs `aigw status --json`
- **THEN** Claude Code's `auxiliary_model` SHALL be `dmxapi/claude-haiku-5-5`.

#### Scenario: The provider lacks the auxiliary family

- **WHEN** a client's selected family declares an auxiliary family that its provider does not serve on the protocol
- **THEN** `auxiliary_detail` SHALL name the auxiliary family, the provider and the protocol.

#### Scenario: The client's files hold no slot of AIGW's

- **GIVEN** Claude Code's auxiliary model is `dmxapi/claude-haiku-5-5`, and Claude Code is disabled in AIGW
- **WHEN** a person runs `aigw status --json`
- **THEN** Claude Code SHALL have no `auxiliary_model`
- **AND** its `auxiliary_detail` SHALL name `dmxapi/claude-haiku-5-5` and why AIGW writes no slot of it.

### Requirement: Claude Code runs its background work on the auxiliary model

When Claude Code has an auxiliary model, AIGW SHALL write that model's ID into its settings as
`env.ANTHROPIC_DEFAULT_HAIKU_MODEL`, a value that AIGW owns, records and withdraws. Without an auxiliary model, AIGW
SHALL leave that variable as the settings hold it. AIGW SHALL NOT write `CLAUDE_CODE_SUBAGENT_MODEL` or
`ANTHROPIC_SMALL_FAST_MODEL`.

#### Scenario: The selection has an auxiliary model

- **GIVEN** Claude Code's auxiliary model is `dmxapi/claude-haiku-5-5`
- **WHEN** AIGW projects Claude Code's settings
- **THEN** `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` SHALL be `claude-haiku-5-5`
- **AND** every other key of `env` SHALL keep its value.

#### Scenario: The selection loses its auxiliary model

- **GIVEN** AIGW wrote `env.ANTHROPIC_DEFAULT_HAIKU_MODEL`
- **WHEN** a person selects a model whose family declares no auxiliary family
- **THEN** the variable SHALL return to what the settings held before AIGW wrote it, absence included.

#### Scenario: The user set the variable

- **GIVEN** the settings' `env` holds `ANTHROPIC_DEFAULT_HAIKU_MODEL` that AIGW did not write
- **WHEN** AIGW projects Claude Code's settings
- **THEN** the variable SHALL keep the user's value
- **AND** `auxiliary_detail` SHALL say that the user chose it.

#### Scenario: The user removed the variable

- **GIVEN** AIGW wrote `env.ANTHROPIC_DEFAULT_HAIKU_MODEL`, and the user then removed it
- **WHEN** a person runs `aigw status`, and then `aigw sync`
- **THEN** `auxiliary_detail` SHALL name the variable as one that `aigw sync` writes
- **AND** that one synchronization SHALL write the variable again, and a second SHALL change nothing.

### Requirement: Claude Code's client check runs its auxiliary model

A client-depth check of Claude Code whose settings name its auxiliary model SHALL run Claude Code once on its
`haiku` alias and confirm that the request names the auxiliary model. Its result SHALL name the Claude Code version
that it ran.

#### Scenario: The alias reaches the auxiliary model

- **GIVEN** Claude Code's auxiliary model is `dmxapi/claude-haiku-5-5`
- **WHEN** a person runs `aigw check claude --depth client`
- **THEN** the check SHALL pass only when Claude Code's request on `haiku` names `claude-haiku-5-5`
- **AND** its result SHALL name the Claude Code version.

#### Scenario: The settings name another model for the alias

- **GIVEN** the settings' `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` holds the user's model, or an earlier auxiliary model
  that `aigw sync` replaces
- **WHEN** a person runs `aigw check claude --depth client`
- **THEN** the check SHALL NOT fail for the alias, and its scope SHALL say that the alias was not run
- **AND** `auxiliary_detail` SHALL name the variable.

#### Scenario: A metadata warning names the auxiliary model

- **WHEN** the alias's output warns that metadata for the auxiliary model fell back to fallback metadata
- **THEN** the alias check SHALL fail, naming the auxiliary model.

### Requirement: Hermes runs approval, titles and compression on the auxiliary model

When Hermes has an auxiliary model, AIGW SHALL write `provider` and `model` together into
`auxiliary.approval`, `auxiliary.title_generation` and `auxiliary.compression`, subject to the two requirements
that follow. `provider` SHALL name AIGW's own Hermes entry for the auxiliary model's provider and protocol, and
`model` SHALL be the auxiliary model's ID. AIGW SHALL leave every other key of these blocks, and every other task,
as the file holds them.

#### Scenario: The slots are on `auto`

- **GIVEN** Hermes's auxiliary model is `dmxapi/claude-haiku-5-5` on `anthropic`, and the three slots hold
  `provider: auto` and an empty model
- **WHEN** AIGW projects Hermes's configuration
- **THEN** each slot SHALL hold AIGW's entry for DMXAPI on `anthropic` as `provider`, and `claude-haiku-5-5` as
  `model`
- **AND** each slot's `timeout`, `extra_body` and `reasoning_effort` SHALL keep their values
- **AND** `auxiliary.vision`, `auxiliary.background_review`, `auxiliary.curator` and `auxiliary.mcp` SHALL keep
  their values.

#### Scenario: AIGW withdraws Hermes

- **GIVEN** AIGW wrote the three slots
- **WHEN** a person disables Hermes in AIGW
- **THEN** each slot SHALL return to what it held before AIGW wrote it.

#### Scenario: A model chosen in Hermes moves the auxiliary model

- **GIVEN** AIGW wrote the three slots, and the operator selected in Hermes a model of a family whose auxiliary
  model is another one
- **WHEN** `aigw status` or `aigw check hermes --depth local` runs
- **THEN** the output SHALL name the followed selection
- **AND** the check SHALL pass and change no file, and `auxiliary_detail` SHALL name each slot that still holds the
  earlier auxiliary model until `aigw sync`
- **AND** `aigw sync` SHALL then write the slots for the chosen family's auxiliary model and leave the rest of the
  file as it is.

### Requirement: Hermes compresses on the auxiliary model only when its window holds the threshold

AIGW SHALL write `auxiliary.compression` only when the auxiliary model's declared context window is at least the
selected model's compression threshold, at the ratio in the file's `compression.threshold` or Hermes's default when
the file sets none.

#### Scenario: The auxiliary model's window is below the compression threshold

- **WHEN** the auxiliary model's declared context window is smaller than the selected model's compression
  threshold at Hermes's default ratio
- **THEN** AIGW SHALL write `approval` and `title_generation` and leave `compression` as the file holds it
- **AND** `auxiliary_detail` SHALL give both numbers
- **AND** the withheld message SHALL name the selected auxiliary model, its window in tokens and the slot's
  threshold in tokens.

#### Scenario: The threshold is a YAML alias

- **WHEN** the file writes `compression.threshold` as an alias to a scalar anchor
- **THEN** AIGW SHALL read the anchor's value as the threshold and apply the same comparison.

### Requirement: A Hermes auxiliary slot that the user set stays the user's

A slot is the user's, and AIGW SHALL neither write nor record it, when it holds a `provider` other than `auto` or a
`model` that AIGW did not write. A slot that AIGW wrote and the user then changed SHALL be the user's from then on,
and SHALL NOT count as an outside edit. Withdrawal SHALL return each slot that AIGW wrote, and the user did not
change, to what it held before.

#### Scenario: The user pinned a slot to another model

- **GIVEN** `auxiliary.title_generation` names a local provider and model that AIGW did not write
- **WHEN** AIGW projects Hermes's configuration
- **THEN** the slot SHALL keep the user's values
- **AND** `auxiliary_detail` SHALL name the slot as the user's.

#### Scenario: The user changes a slot that AIGW wrote

- **GIVEN** AIGW wrote `auxiliary.approval`, and the user then pointed it at another model
- **WHEN** AIGW synchronizes or checks Hermes
- **THEN** the slot SHALL keep the user's values and AIGW SHALL report no outside edit
- **AND** a later withdrawal SHALL leave the slot as the user set it.

#### Scenario: A pin already equals the auxiliary route

- **GIVEN** `auxiliary.title_generation` already names the auxiliary route's provider and model, and AIGW's record does not name the slot as written
- **WHEN** AIGW projects or withdraws Hermes's configuration
- **THEN** the slot SHALL keep its values and SHALL NOT enter AIGW's record
- **AND** a slot supplied through a merge key or a shared anchor SHALL likewise stay the user's.

### Requirement: The previous release returns the auxiliary settings after a rollback

AIGW SHALL record each auxiliary setting that it owns in the record of newly owned settings beside the client file,
which the previous published release reads as its own. Release acceptance SHALL roll the program back to that release
with every auxiliary setting written and a configuration without `auxiliary` restored.

#### Scenario: The previous release synchronizes after a rollback

- **GIVEN** the newer program wrote `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` for Claude Code and the three slots for
  Hermes, and a configuration without `auxiliary` was then restored
- **WHEN** the program is rolled back to the previous release and that release synchronizes
- **THEN** the synchronization SHALL succeed with Claude Code and Hermes enabled
- **AND** the previous release SHALL find the variable and the slots its own and return them to what they held
  before AIGW wrote them.

#### Scenario: The newer program returns

- **WHEN** the newer program is activated again and synchronizes with the same configuration
- **THEN** the variable and the slots SHALL stay as the previous release returned them.
