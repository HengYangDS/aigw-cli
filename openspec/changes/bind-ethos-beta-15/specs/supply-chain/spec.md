## MODIFIED Requirements

### Requirement: The repository declares the ETHOS runtime it is governed by

A repository whose `.ethos/profile.toml` binds it to ETHOS governance SHALL declare
that runtime as the exact `github:HengYangDS/ethos` pin in
`.config/mise/config.toml`, at the release the Git common-dir selects, and lock it
with the release's attestation. `mise exec -- ethos` in that repository SHALL run
the declared release without an absolute installation path.

#### Scenario: A governed repository declares its runtime

- **WHEN** `.ethos/profile.toml` makes the repository ETHOS-governed
- **THEN** `.config/mise/config.toml` SHALL declare
  `"github:HengYangDS/ethos"` at the release `ethos/runtime/CURRENT` selects, as
  `ethos lane repair-paradigm --pin` writes it with `locked_verify_provenance`
  set, and no `http:ethos` table
- **AND** `mise lock` SHALL hold that one entry, with each lockfile platform's
  published checksum and `provenance = "github-attestations"`, and
  `mise exec -- ethos --version` SHALL read the declared release.

#### Scenario: The declaration and the selected runtime disagree

- **WHEN** the declared release differs from the runtime that
  `ethos/runtime/CURRENT` selects
- **THEN** ETHOS's hook transition SHALL select the pinned release where it is
  installed and newer than the selection, and otherwise keep the selection and
  name the state, without a second check in this repository
- **AND** the Change that moves one SHALL move the other.

#### Scenario: No config file declares the runtime

- **WHEN** a governed repository declares no ETHOS tool
- **THEN** `mise exec -- ethos` SHALL refuse rather than run an undeclared version
- **AND** the repository SHALL name the Change that declares it, with an owner.
