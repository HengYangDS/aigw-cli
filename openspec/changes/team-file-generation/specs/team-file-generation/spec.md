# Spec Delta

## Purpose

Makes the shipped team file a reproducible projection of a reviewed curation declaration and a committed catalog
observation, with a recorded qualification behind every emitted model.

## ADDED Requirements

### Requirement: The shipped team file is derived from committed inputs

The build SHALL derive the shipped team file from the curation declaration and the observation record alone, reading
no network. With equal inputs it SHALL produce byte-identical output, and it SHALL name an input it cannot read
instead of deriving from fewer.

#### Scenario: Two builds of one input produce one file

- **WHEN** the build runs twice against the same declaration and observation
- **THEN** it SHALL write identical bytes each time.

#### Scenario: A declared input is missing

- **WHEN** the declaration names a provider that the observation holds no record for
- **THEN** the build SHALL refuse, name that provider, and write no file.

### Requirement: The curation declaration holds judgment, not model IDs

The declaration SHALL name, per provider, the family each curated line holds; the single family of each other vendor;
the channel-variant rule; and each window override with its source. It SHALL hold no model ID, because the observation
is the only record of what a provider lists.

#### Scenario: A declaration carries a model ID

- **WHEN** the declaration gives a curated line a model ID
- **THEN** the build SHALL refuse it, name the line, and write no file.

### Requirement: A listed variant joins its line's family

The build SHALL emit every model ID that the observation lists for a declared family, keeping the provider's exact ID,
and SHALL derive each label as the product derives it. A listed ID of no declared family SHALL NOT be emitted.

#### Scenario: A channel variant follows its base model

- **WHEN** an observation lists `gpt-6.2-sol-cdx` and the declaration names `gpt-6.2-sol` for that provider
- **THEN** the file SHALL carry `gpt-6.2-sol-cdx` in the family of `gpt-6.2-sol`
- **AND** its label SHALL be the one the product derives for that ID and family.

#### Scenario: A provider lists a family the declaration lacks

- **WHEN** an observation lists a model of a family that the declaration names for no provider
- **THEN** the file SHALL omit that model.

### Requirement: An unadmitted family is reported, never adopted

The build SHALL report every family that the observation lists and the declaration does not name, with its provider
and listed IDs, and SHALL exit non-zero under `--strict`. It SHALL NOT add such a family to the file, and SHALL NOT
choose which model succeeds a line.

#### Scenario: A provider lists a new family

- **WHEN** an observation lists models of a family that the declaration does not name
- **THEN** the build SHALL report it as unadmitted and leave the file without it
- **AND** under `--strict` it SHALL exit non-zero and name the provider and the family.

#### Scenario: The refresh runs strict

- **WHEN** the refresh step runs the build with `--strict` after observing
- **THEN** it SHALL fail while any unadmitted family stands.

### Requirement: An incomplete catalog read stops the observation

Observation SHALL write the record only when every declared provider's catalog was read completely. It SHALL
otherwise refuse, name each provider whose read failed, and leave the committed record unchanged.

#### Scenario: One provider refuses its catalog

- **WHEN** observation reads a declared provider's catalog and the read fails
- **THEN** it SHALL exit non-zero, name that provider and the failure, and write no record.

### Requirement: Every emitted model carries a recorded qualification

Verification SHALL require, for every model in the shipped file, a recorded qualification of the definition that was
projected — its provider, ID, family, protocols and window — with a passing client-depth probe. It SHALL report a
missing or stale entry, and under `--strict` SHALL exit non-zero.

#### Scenario: A model has no qualification

- **WHEN** a model in the file has no qualification entry
- **THEN** verification SHALL report it as unqualified and name the command that qualifies it
- **AND** under `--strict` it SHALL exit non-zero.

#### Scenario: A model's definition changes

- **WHEN** a model's projected protocols or window differ from those its qualification recorded
- **THEN** verification SHALL report that model's qualification as stale.

#### Scenario: Every model is qualified

- **WHEN** every model's qualification matches its projected definition and its probe passed
- **THEN** verification SHALL pass.
