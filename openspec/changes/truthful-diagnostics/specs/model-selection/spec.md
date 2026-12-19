## MODIFIED Requirements

### Requirement: Using a model adds it after the catalog check

When `aigw use` or `aigw model add` names a model that has not been added,
AIGW SHALL first read that provider's authenticated catalog and add the model
only if the catalog lists its ID; `aigw use` SHALL add and select it in one
transaction. `--unlisted` SHALL skip the catalog check, and a preview SHALL
read no catalog.

#### Scenario: The catalog lists the model

- **WHEN** `aigw use codex dmxapi/gpt-6.2` names a model that has not been
  added, and the DMXAPI catalog lists `gpt-6.2`
- **THEN** AIGW SHALL add `dmxapi/gpt-6.2` and select it for Codex in one
  transaction
- **AND** the result SHALL report the addition.

#### Scenario: The model is listed on a later page

- **WHEN** the provider's first catalog page reports `has_more` with a
  `last_id` and the named model ID is on a later page
- **THEN** AIGW SHALL follow the cursor and add the model as if the first page
  listed it
- **AND** a catalog whose page repeats its cursor SHALL be refused before any
  write, naming `--unlisted`.

#### Scenario: The catalog does not list the model

- **WHEN** the provider's catalog does not list the named model ID
- **THEN** AIGW SHALL refuse before any write and name the closest listed IDs.

#### Scenario: The catalog is unreadable or empty

- **WHEN** the provider's catalog cannot be read or lists no model
- **THEN** AIGW SHALL refuse before any write
- **AND** its Fix SHALL be the same command with `--unlisted`.

#### Scenario: The operator adds an unlisted model

- **WHEN** `aigw use` or `aigw model add` runs with `--unlisted`
- **THEN** AIGW SHALL add the model without reading the provider's catalog.

#### Scenario: Adding a model is previewed

- **WHEN** `aigw use <client> <provider/model>` or `aigw model add` runs with
  `--dry-run` for a model that has not been added
- **THEN** it SHALL read no catalog, report the addition and say that the
  catalog listing was not checked
- **AND** `aigw use` SHALL also report the selection, read no Token and write
  nothing.

### Requirement: Recommendations are advisory

A recommendation MAY order compatible models for a client without a selection.
Its order SHALL be declared, stable and visible. A model outside every
recommendation SHALL stay available to `aigw use` but SHALL NOT be selected
automatically, an explicit selection SHALL outrank every recommendation, and
`aigw config export` SHALL write the declared recommendations unchanged. An
alternative recommendation SHALL be resolved by the protocol that it declares.

#### Scenario: A preferred provider is unavailable before activation

- **WHEN** a client without a selection has several recommended compatible
  models and only a lower-ranked provider's Token is available
- **THEN** setup or sync MAY select that usable model without requiring the
  higher-ranked provider
- **AND** SHALL report the choice and keep every unrelated client's selection.

#### Scenario: An alternative recommendation declares its protocol

- **WHEN** a client's primary recommendation is ambiguous across protocols and
  an alternative recommendation declares one protocol
- **THEN** the next action SHALL resolve the alternative by its own protocol
- **AND** SHALL NOT refuse it because the primary is ambiguous.

#### Scenario: A provider is outside every recommendation

- **WHEN** a provider and its models are outside every recommendation for a
  client
- **THEN** AIGW SHALL keep them for explicit use
- **AND** SHALL NOT select them merely because another provider is unavailable.

#### Scenario: A selected provider fails during a request

- **WHEN** a client's request to its selected provider fails, and the operator
  then runs `aigw status` and `aigw sync` without editing a client file
- **THEN** the client's selection SHALL be unchanged
- **AND** neither command SHALL send that request again or select another
  model.

#### Scenario: An operator exports a team file

- **WHEN** the operator's clients use a recommended alternative or a model
  outside every recommendation, and the operator runs `aigw config export`
- **THEN** the team file SHALL carry the declared recommendations unchanged
- **AND** SHALL NOT contain a recommendation derived from those selections.

## ADDED Requirements

### Requirement: Model labels remain distinct after shortening

The short label of a listed model SHALL be used only when it is unique among
the listed models; two models whose short labels collide SHALL keep their full
labels. Two model labels that differ only by Unicode case folding SHALL be
treated as the same label.

#### Scenario: Two families share a short model name

- **WHEN** two listed models of different families shorten to the same name
- **THEN** both SHALL keep their full labels.
