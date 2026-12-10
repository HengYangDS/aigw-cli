## ADDED Requirements

### Requirement: The repository declares the ETHOS runtime it is governed by

A repository whose `.ethos/profile.toml` binds it to ETHOS governance SHALL declare
that runtime as a locked tool in `.config/mise/config.toml`, at the release the Git
common-dir selects, with a platform row for each lockfile platform and the checksums
the release publishes. `mise exec -- ethos` in that repository SHALL run the declared
release without an absolute installation path.

#### Scenario: A governed repository declares its runtime

- **WHEN** `.ethos/profile.toml` makes the repository ETHOS-governed
- **THEN** `.config/mise/config.toml` SHALL declare `[tools."http:ethos"]` at the
  release `ethos/runtime/CURRENT` selects, with the three platform rows and their
  published checksums
- **AND** `mise lock` SHALL hold that one entry, and `mise exec -- ethos --version`
  SHALL read the declared release.

#### Scenario: The declaration and the selected runtime disagree

- **WHEN** the declared release differs from the runtime that
  `ethos/runtime/CURRENT` selects
- **THEN** the repository's checks SHALL fail and name both releases
- **AND** the Change that moves one SHALL move the other in the same commit.

#### Scenario: No config file declares the runtime

- **WHEN** a governed repository declares no ETHOS tool
- **THEN** `mise exec -- ethos` SHALL refuse rather than run an undeclared version
- **AND** the repository SHALL name the Change that declares it, with an owner.
