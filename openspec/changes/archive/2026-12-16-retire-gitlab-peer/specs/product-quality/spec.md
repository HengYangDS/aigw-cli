## MODIFIED Requirements

### Requirement: actor-independent contribution policy

The repository SHALL require structured commit messages and trusted signatures
without binding a personal name, email, key, fingerprint, host path, signing
program, or Forge credential in source. Product identity and trust SHALL be
explicit publication inputs; the declared peer SHALL supply only its transport
credential and hosted account verification.

#### Scenario: an admitted team contributor commits

- **WHEN** a commit enters protected product history
- **THEN** its unchanged message, identities, and signature SHALL satisfy the
  explicit product trust policy.

#### Scenario: one Forge is unavailable

- **WHEN** the declared Forge cannot verify or publish
- **THEN** local verification SHALL remain independently executable and the run
  SHALL NOT claim success for the unavailable peer.

### Requirement: Tests keep Mise state private

A test that runs Mise SHALL direct Mise's state directory into the test's own
workspace, so that trust and tracking records for temporary checkouts never
reach the operator's Mise state. It SHALL keep the data and cache directories
that its caller selected and SHALL NOT install a tool, so the caller's
installed tools stay in use and the caller's tool store stays unchanged.

#### Scenario: A test runs Mise in a temporary checkout

- **WHEN** the test runs Mise in its temporary checkout
- **THEN** Mise's tracking record SHALL be written inside the test workspace.

#### Scenario: A hosted job selects Mise's tool directories

- **WHEN** a hosted job directs Mise's data and cache directories into
  job-owned directories, as the hosted Linux jobs do
- **THEN** a test that isolates Mise's configuration SHALL run the tools
  installed there and install none.

### Requirement: Native tests pass on every hosted macOS and Linux runner

The repository's tests SHALL pass on every host whose native job runs them,
including the declared Forge's Linux and macOS ARM64 hosts. A test of
host-specific behavior SHALL verify the outcome that the specification
declares for the host where it runs. A bound on a helper process SHALL stop a
hang, not a slow host.

#### Scenario: A host has no declared client layout

- **WHEN** a native client supply test runs on a host for which the repository
  declares no official client layout, such as a linux/arm64 host
- **THEN** it SHALL verify that the supply refuses the host before it creates
  a supply directory or exports a client
- **AND** a test that needs the supply's installers to start SHALL skip on that
  host and name the refusal.

#### Scenario: A loaded host slows a helper process

- **WHEN** a helper process that a test starts completes its work later on a
  loaded host than on an idle one
- **THEN** the test SHALL accept the helper's result within a bound that stops
  only a hang.

## REMOVED Requirements

### Requirement: one complete quality graph

**Reason**: The requirement served two Forges and one of its scenarios qualified the GitLab toolchain container, which leaves with the peer.
**Migration**: Added as 'one complete quality graph serves local development and the declared Forge', with that scenario left out.

## ADDED Requirements

### Requirement: one complete quality graph serves local development and the declared Forge

One quality graph SHALL serve local development, exact-HEAD proof, and the
declared Forge. A declarative topology generates Forge files; repository commands own
behavior and projection drift SHALL fail first. Product targets, artifacts,
native acceptance, and host compatibility SHALL remain distinct claims. Each
admitted event SHALL receive its required graph; cross-event reuse requires an
explicit verifier, and cross-compilation SHALL prove artifacts only.

#### Scenario: a new repository owner is added

- **WHEN** tracked material is added or changed
- **THEN** its semantic class SHALL select every applicable quality check without an exclusion.

#### Scenario: a new package or test owner is added

- **WHEN** tracked Go source changes
- **THEN** architecture, static analysis, formatting, coverage, governance, and cross-platform contracts SHALL evaluate the new owner without an exclusion list.

#### Scenario: a projection diverges

- **WHEN** a tracked Forge file differs from the deterministic projection
- **THEN** source verification SHALL fail with the exact file before expensive tests.

#### Scenario: A required native runner is unavailable

- **WHEN** a selected Forge lacks an admitted executor for a supported platform
- **THEN** its required job SHALL remain in the projection and that peer SHALL
  not be accepted as green
- **AND** any other result, operating system, or cross-compile SHALL NOT
  substitute for that peer-local native job.

#### Scenario: a release asset is cross-compiled

- **WHEN** CI produces an archive for an OS and architecture not represented by that runner
- **THEN** the archive MAY satisfy the release-asset matrix
- **AND** it SHALL NOT be reported as native acceptance or developer-host proof.

#### Scenario: a projection is regenerated

- **WHEN** the CI authority is rendered
- **THEN** every Forge-native file SHALL be produced deterministically
- **AND** no separate parser or duplicated policy SHALL be required.

#### Scenario: Tests run inside a Forge job

- **WHEN** a test verifies the generic source gate sequence
- **THEN** it is independent of inherited Forge provenance variables
- **AND** dedicated provenance tests supply their own complete inputs

#### Scenario: A required native runner is misconfigured

- **WHEN** its operating-system shell or locked toolchain cannot start
- **THEN** the native gate fails explicitly
- **AND** no cross-build or different operating system is reported as a substitute

#### Scenario: a developer submits a proposal for review

- **WHEN** a proposal targets `dev` through a pull request
- **THEN** the review head SHA SHALL receive the complete verification graph
- **AND** the proposal branch push SHALL NOT start a parallel copy of that graph.

#### Scenario: a maintainer publishes an accepted product object

- **WHEN** local accepted `main` is projected unchanged to peer `main` and `dev`
- **THEN** the peer SHALL verify each resulting accepted-branch and release-branch
  event for its exact object
- **AND** only the release-branch push SHALL require accepted-ref parity; equal
  object IDs alone SHALL NOT suppress the accepted-branch graph.

#### Scenario: explicit diagnosis is required

- **WHEN** a maintainer explicitly dispatches verification without a platform selector
- **THEN** the selected Forge SHALL run the complete graph for the selected ref
- **AND** a targeted platform dispatch SHALL remain diagnostic rather than
  complete review or release evidence.
