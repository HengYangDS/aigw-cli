## MODIFIED Requirements

### Requirement: Hosted Git initialization is explicit

Every hosted Git-aware job SHALL verify its checkout, revision, platform, and
complete repository-locked executable closure. CUE SHALL select one mise
bootstrap release for the declared Forge, and npm SHALL consume `package-lock.json`
with scripts disabled. Tool authentication SHALL remain independent of product
Git peers. The declared peer SHALL obtain its locked tool closure from independent
upstreams or peer-controlled immutable assets.

#### Scenario: A peer installs its locked tool closure

- **WHEN** a hosted Linux job installs the locked tool closure
- **THEN** it SHALL install it through the pinned bootstrap action and the
  shared install step
- **AND** no particular mirror SHALL be mandatory.

#### Scenario: A hosted action initializes a repository

- **WHEN** checkout or a test fixture initializes Git state
- **THEN** Git resolves `main` as the default branch
- **AND** the repository-declared runtime and standalone tools are installed
  from their locked distribution sources, without consulting another product
  peer for source, policy, or evidence
- **AND** npm repository tools are installed from the committed transitive lock with install scripts disabled
- **AND** the hosted Linux bootstrap is defined once and inherited by every consuming job
- **AND** hosted source verification uses only its declared source-tool closure
- **AND** native acceptance can execute every tool in its declared command closure
- **AND** no verification or provenance gate is weakened

#### Scenario: A required runner is unavailable

- **WHEN** no admitted runner can execute a required platform gate
- **THEN** the pipeline fails or reports the unavailable gate within a bounded interval
- **AND** does not remain pending indefinitely

### Requirement: Hosted evidence identity is Forge-portable

Hosted acceptance SHALL bind its executed input to the exact selected product
commit and tree. Historical observations SHALL retain their original identity
and SHALL NOT become current acceptance merely because their commit is an
ancestor. Each declared peer receives the same local objects; tree-only
substitution, peer-specific identity rewriting and commit maps establish no
equivalence.

#### Scenario: Evidence names the accepted product commit

- **WHEN** a hosted job claims current product acceptance
- **THEN** its measured commit and tree SHALL equal the object selected for that
  job, with raw results retained at the job's evidence owner.

#### Scenario: Evidence records a commit from the peer Forge

- **WHEN** evidence names a product commit observed on a declared peer
- **THEN** that identifier SHALL refer to the same locally constructed object
- **AND** the job SHALL NOT use another source's rebuilt object or a commit map
  as a substitute for its selected source.

#### Scenario: The recorded commit object is locally available

- **WHEN** a historical observation is retained for comparison
- **THEN** its recorded commit and tree SHALL remain resolvable as observed
- **AND** ancestry or source availability alone SHALL NOT certify a later HEAD.

### Requirement: Independent Forge parity

Each declared Forge SHALL be an independent projection of one local Git
object authority. For every newly published product branch and formal release, local
Git and each selected peer SHALL expose the exact same commit OID, annotated tag
object OID, peeled commit, and tree. Tree-only equality, provider-qualified tag
namespaces, identity replay, and commit maps SHALL NOT be accepted as parity.

#### Scenario: Equivalent provider projection

- **WHEN** one signed local commit or annotated tag is published to the declared peer
- **THEN** the complete object identity SHALL be exactly equal on local Git and that
  peer.

#### Scenario: Real source drift

- **WHEN** a peer commit or tag has an equal tree but a different object OID
- **THEN** synchronization SHALL fail as real product-object drift.

### Requirement: CI steps run one native command

Each projected CI step SHALL run one native command or toolchain-owner task.
A step MAY keep a shell program only while it runs before the locked toolchain
exists or after it may have failed, as operating-system glue or an official
installer, and only while the retained-step record names its Forge file, its
jobs and the SHA-256 of its exact text. Native acceptance SHALL derive its
arguments from the job's declared inputs in one implementation for every
platform.

#### Scenario: A native job receives manual inputs

- **WHEN** a manual pipeline supplies candidate, baseline, input-package,
  diagnostic or performance inputs to a native job
- **THEN** the CI tool SHALL map them to the same acceptance arguments on
  every platform
- **AND** diagnostic or performance inputs outside a manual pipeline SHALL fail
  before acceptance starts.

#### Scenario: A retained step changes

- **WHEN** the text of a retained shell step changes without its record
- **THEN** repository governance SHALL report the step as inline shell until
  the record names the new text.

#### Scenario: A step needs a sequence of commands

- **WHEN** a step would run more than one command
- **THEN** the sequence SHALL move into a native command or toolchain task, and
  the step SHALL invoke only that command.

#### Scenario: A native job receives only artifact inputs

- **WHEN** a native job selects existing artifacts without full quality
  or a lock refresh
- **THEN** the Forge configuration SHALL select the artifact tool closure from
  the same inputs, without a shell condition
- **AND** the native command SHALL skip the source bootstrap and source
  qualification.

### Requirement: Retained job evidence has one declared lifetime

Every artifact that a hosted job retains SHALL declare its expiry as one number
of days, which the CI model declares once and the Forge projection carries.

#### Scenario: A job retains evidence

- **WHEN** a hosted job uploads an artifact
- **THEN** the upload step SHALL carry the declared number as its retention
- **AND** the projection test SHALL fail for an upload step without it, or
  with another number.

#### Scenario: The lifetime changes

- **WHEN** the declared number of days changes
- **THEN** one field of the CI model changes, and regeneration carries it into the
  projection.

### Requirement: Artifact jobs prepare only their own Forge's CLI

A native artifact job SHALL prepare the declared Forge's CLI. Source and
full-quality jobs MAY prepare it as well.

#### Scenario: A GitHub artifact job prepares its tools

- **WHEN** a GitHub artifact job prepares its tools
- **THEN** it SHALL prepare gh and not another Forge's CLI
- **AND** no GitHub workflow input SHALL select another source for that CLI.

## REMOVED Requirements

### Requirement: One CI graph projects to independent Forges

**Reason**: The requirement projected one graph to two Forges; GitHub is now the only declared peer.
**Migration**: Added as 'One CI graph projects to the declared Forge', with the GitLab-only scenarios left out.

### Requirement: Portable exact-version CI bootstrap

**Reason**: The requirement pinned the GitLab Linux container image, its entrypoint contract and its projected package set, and GitLab is retired.
**Migration**: None: the declared peer installs its locked tool closure through the pinned setup action named by "Hosted Git initialization is explicit".

### Requirement: Release transport is independent of CI execution

**Reason**: Its credential selection, headers and redirect rules were written for GitLab authentication.
**Migration**: Added as 'Release transport accepts operator and CI execution', which keeps the operator and CI paths and the one-credential rule.

### Requirement: Native review isolation proves denial of its protected resource

**Reason**: The requirement qualified GitLab's shared persistent Shell runner; the declared peer's hosted runners expose no protected resource beside review code.
**Migration**: None: no job of the declared peer runs untrusted review code beside a protected resource.

## ADDED Requirements

### Requirement: One CI graph projects to the declared Forge

The repository SHALL define its semantic CI graph once and deterministically
project it to the declared Forge. Each selected Forge SHALL run its own required
macOS and Linux native jobs for the exact product commit. Projection
differences SHALL be limited to provider syntax, runner selectors, and
platform-specific shell commands. No other result SHALL substitute for a
required job.

#### Scenario: A projection is regenerated

- **WHEN** the canonical CI graph changes
- **THEN** the Forge configuration is regenerated in one operation
- **AND** validation rejects hand-edited semantic drift.

#### Scenario: One Forge lacks a native runner

- **WHEN** a selected Forge cannot execute a required native-platform job
- **THEN** that job remains required and that Forge is not accepted as green
- **AND** no other result satisfies the missing peer-local job.

#### Scenario: A maintainer selects one platform for diagnosis

- **WHEN** manual verification selects one native platform
- **THEN** the selected peer MAY execute only that platform's native job
- **AND** the partial result does not satisfy complete review, accepted-branch,
  tag, or release readiness.

#### Scenario: Transport inputs accompany source qualification

- **WHEN** a native source job supplies only peer and repository locators
- **THEN** it SHALL execute its source lifecycle once
- **AND** transport locators SHALL NOT select a second release acceptance
- **AND** explicit artifact, published-predecessor, client and performance scopes
  SHALL remain independently selected and verified.

#### Scenario: A maintainer selects native performance

- **WHEN** the manual pipeline selects an exact signed candidate and
  published predecessor for performance measurement
- **THEN** the existing native executor SHALL select the release-owned
  measurement scope with its complete platform tool closure
- **AND** unselected jobs SHALL NOT add performance-only prerequisites
- **AND** raw samples and diagnostics SHALL remain in the existing job artifacts
  on success and failure
- **AND** performance SHALL NOT substitute for required lifecycle evidence.

#### Scenario: A maintainer omits the manual commit base

- **WHEN** manual verification starts without an explicit commit base
- **THEN** source quality checks the selected checkout and product provenance
  verifies only the selected commit against its direct parent
- **AND** an explicit commit base overrides that default to verify its full
  introduced range
- **AND** the manual result never substitutes for the required review, branch,
  tag, or release event evidence.

#### Scenario: Release assets are verified on a peer

- **WHEN** a selected Forge verifies a published release's assets
- **THEN** its release verification depends on its own quality, version, and
  complete native matrix for the exact release object
- **AND** no cross-peer download or result is an input.

### Requirement: Release transport accepts operator and CI execution

The existing release publisher SHALL accept local operator execution and CI
execution through the same signed-artifact and source-verification path.
GitHub authentication SHALL select exactly one credential without
manufacturing a job identity or exporting a signing private key.

#### Scenario: Published artifacts are qualified independently

- **WHEN** the operator publishes one accepted, signed artifact matrix to
  the declared peer and requests post-publication verification
- **THEN** the peer SHALL download its complete artifact set and run
  the same read-only signature, inventory and tagged-provenance verifier
- **AND** hosted verification SHALL require public trust and download access,
  not a signing private key or a new artifact build
- **AND** tag creation SHALL still run source and native-platform checks
- **AND** missing trust, missing assets, checksum mismatch, invalid signatures
  or mismatched source SHALL fail rather than trigger reconstruction
- **AND** source CI, artifact verification and installed-product acceptance
  SHALL retain distinct completion claims.

#### Scenario: A local operator publishes with one credential

- **WHEN** the publisher runs locally with one declared GitHub credential
- **THEN** the existing upload and publication commands SHALL use that
  credential and no other
- **AND** ambiguous or missing credentials SHALL fail before network access
- **AND** redirects away from the selected authority SHALL strip credentials,
  including when the redirect chain later returns to that authority
- **AND** artifact trust, exact tagged source and complete asset verification
  SHALL remain unchanged.
