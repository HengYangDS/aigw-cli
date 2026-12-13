## MODIFIED Requirements

### Requirement: The repository declares the ETHOS runtime it is governed by

A repository whose `.ethos/profile.toml` binds it to ETHOS governance SHALL declare
that runtime as the exact `github:HengYangDS/ethos` pin in
`.config/mise/config.toml`, at the release the Git common-dir selects, and lock it
with the provenance its archives were verified against. `mise exec -- ethos` in
that repository SHALL run the declared release without an absolute installation
path.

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

- **WHEN** the release `ethos/runtime/CURRENT` selects differs from the pin on the
  accepted branch, and no lane's receipt holds that selection
- **THEN** when the selection is newer, the repository's next Change SHALL move
  the pin to it with the diff that `ethos lane repair-paradigm --pin`, run from
  the selected runtime, plans; when it is older, ETHOS's own transition selects
  the pinned release once it is installed and its lock entry binds it, and the
  repository adds no step
- **AND** the repository SHALL keep no check of its own that compares the two,
  because the selection lives in the Git common-dir, outside the tracked tree.

#### Scenario: No config file declares the runtime

- **WHEN** a governed repository declares no ETHOS tool
- **THEN** `mise exec -- ethos` SHALL refuse rather than run an undeclared version
- **AND** the repository SHALL name the Change that declares it, with an owner.
