## MODIFIED Requirements

### Requirement: A team file merges without redirecting providers or clients

`aigw setup --from <file>` SHALL apply a team file in one transaction: the
models, families and recommendations it names replace the local ones, and
local-only entries stay unless the import requirement removes the unused ones.
It SHALL add new providers, take the file's provider labels and fill in a
missing balance probe, and SHALL NOT change an existing provider's endpoints or
Token or a client's selection; a differing value SHALL stay local and be
reported.

#### Scenario: The file and the configuration define the same model

- **WHEN** the team file and `aigw.toml` both define `dmxapi/gpt-6.1-sol` with
  different labels, families, protocols or capabilities
- **THEN** the model SHALL take the team file's definition
- **AND** models, families and recommendations that only `aigw.toml` names
  SHALL stay.

#### Scenario: The file names an existing provider with another label

- **WHEN** the team file gives `dmxapi` a label that differs from the local one
- **THEN** the provider SHALL take the file's label.

#### Scenario: The file names another endpoint or balance probe

- **WHEN** the team file gives `dmxapi` a `responses` endpoint or a balance
  probe that differs from the local one
- **THEN** the local value and the provider's Token SHALL stay
- **AND** setup SHALL report both values.

#### Scenario: The file gives a balance probe to a provider without one

- **WHEN** the team file gives `ucloud` a balance probe and the local `ucloud`
  has none
- **THEN** the provider SHALL take the file's balance probe.

#### Scenario: A client already has a selection

- **WHEN** the team file recommends another model for a client that already
  selects one
- **THEN** the client's selection SHALL stay
- **AND** the file's recommendation SHALL be stored for that client.

#### Scenario: The file would take a protocol from a client's selection

- **WHEN** the team file's definition of a model omits the protocol of a
  client's selection of that model
- **THEN** the model SHALL keep its local definition
- **AND** setup SHALL report that it kept it.

#### Scenario: A kept provider has no endpoint for a model's protocol

- **WHEN** the team file defines a model of an existing provider on a protocol
  for which the kept provider has no endpoint
- **THEN** setup SHALL add the model and report it as unusable on that protocol
  until `aigw provider edit --endpoint` supplies the endpoint
- **AND** no client SHALL be given the model on that protocol until then.

#### Scenario: The file's capabilities were qualified on another endpoint

- **WHEN** the team file declares capabilities on a protocol whose endpoint in
  the file differs from what the kept provider has
- **THEN** setup SHALL drop those capabilities and report them
- **AND** the model SHALL keep the capabilities that it has locally on that
  protocol.

#### Scenario: A recommendation names a model

- **WHEN** a recommendation names `dmxapi/gpt-6.1-sol-cdx`
- **THEN** setup SHALL store it under that `provider/model`
- **AND** a name that neither the team file nor `aigw.toml` defines SHALL be
  refused before any write, naming that recommendation.

#### Scenario: Prune unused local entries

- **WHEN** `aigw setup --from <file>` runs
- **THEN** the local-only models that no client selects and no recommendation
  names SHALL be removed in the same transaction as the merge
- **AND** so SHALL families that neither a remaining model nor the file names
- **AND** providers, their endpoints and Tokens, and every client's selection
  SHALL stay unchanged
- **AND** with `--keep-local` the local-only models and families SHALL stay.

#### Scenario: The file lists providers or models in another order

- **WHEN** a team file lists providers, or one provider's models, in another
  order than the configuration
- **THEN** what the file names SHALL come first, in the file's order, and the
  entries that only the configuration holds SHALL follow in their local order,
  for providers and for each provider's models alike
- **AND** the merge SHALL change only that display order, never an endpoint, a
  Token or a client's selection.

#### Scenario: Preview a team file

- **WHEN** `aigw setup --from <file> --dry-run --json` runs
- **THEN** it SHALL apply the same merge validation as the write and report
  each difference that stays local, each local model whose definition the file
  replaces, every label that the file replaces on a provider, a model or a
  family, with its local and its new value, each model that it would keep or
  report as unusable, each capability that it would drop, and the client
  selections that it would fill
- **AND** the write SHALL report the same labels, and a preview after it SHALL
  report none
- **AND** it SHALL NOT describe a client configuration file as written or as
  proof that the client or its Token works.

## REMOVED Requirements

### Requirement: Importing a team file keeps only what something uses

**Reason**: Its scenario "The removed flag is not accepted" named a flag that no longer exists; the requirement itself states the import flags and what it keeps.
**Migration**: Added as 'Importing a team file keeps only the models and families something uses' without that scenario; the `command-line` requirement 'Each command declares only its own flags' owns undeclared-flag refusal.

## ADDED Requirements

### Requirement: Importing a team file keeps only the models and families something uses

`aigw setup --from <file>` SHALL remove, in the same transaction as the merge, every local-only model that no
client selects and no recommendation names, and then every family that neither a remaining model nor the file
names. Providers, their endpoints and Tokens, and every client's selection SHALL stay unchanged. With
`--keep-local`, the local-only models and families SHALL stay as they were.

#### Scenario: An older family beside its successor leaves on import

- **GIVEN** a configuration that holds `dmxapi/gpt-6.1-sol` and `mxapi/gpt-6.2-sol`, the team file holds only the
  latter, and no client selects the former
- **WHEN** `aigw setup --from <file>` runs
- **THEN** `dmxapi/gpt-6.1-sol` SHALL be gone when the command ends
- **AND** the report SHALL name it among the models that the import removed.

#### Scenario: A model that something uses stays

- **GIVEN** a local-only model that a client selects, or that a recommendation in the file or the configuration
  names
- **WHEN** `aigw setup --from <file>` runs
- **THEN** the model and its family SHALL stay.

#### Scenario: A local-only family whose every model is unused leaves

- **GIVEN** a family that only local-only models use, all of them unselected and unnamed by any recommendation,
  and that the file does not name
- **WHEN** `aigw setup --from <file>` runs
- **THEN** the family SHALL be gone when the command ends.

#### Scenario: Keep the local entries on request

- **WHEN** `aigw setup --from <file> --keep-local` runs
- **THEN** every local-only model and family SHALL stay as it was
- **AND** the report SHALL name what it kept.

#### Scenario: A preview names what the import would remove

- **WHEN** `aigw setup --from <file> --dry-run --json` runs
- **THEN** it SHALL report each model and family that the import would remove, and with `--keep-local` each one
  that it would keep
- **AND** it SHALL write nothing.

#### Scenario: A client's selection survives the removal

- **GIVEN** a configuration in which every client's selection is a model that the file names
- **WHEN** `aigw setup --from <file>` runs
- **THEN** every client's selection, every provider's endpoints and every Token SHALL be what it was.
