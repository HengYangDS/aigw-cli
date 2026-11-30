# ci-diagnostics Specification

## Purpose

Define hosted CI on independent Forges: parity, exact-version bootstrap,
transport independent of CI execution, portable evidence identity, and quiet,
deterministic diagnostics that expose actionable failures without relying on
runner-global state.

## Requirements

### Requirement: Hosted Git initialization is explicit

Every hosted Git-aware job SHALL verify its checkout, revision, platform, and
complete repository-locked executable closure. CUE SHALL select one mise
bootstrap release for both Forges, and npm SHALL consume `package-lock.json`
with scripts disabled. Tool authentication SHALL remain independent of product
Git peers. Each selected peer SHALL obtain its locked tool closure from
independent upstreams or peer-controlled immutable assets while the sibling
Forge platform is unavailable.

#### Scenario: A peer installs its locked tool closure

- **WHEN** a GitLab Linux job installs the locked tool closure
- **THEN** it SHALL use its digest-pinned image and the shared install step
- **AND** no particular mirror or unrelated peer SHALL be mandatory.

#### Scenario: A hosted action initializes a repository

- **WHEN** checkout or a test fixture initializes Git state
- **THEN** Git resolves `main` as the default branch
- **AND** the repository-declared runtime and standalone tools are installed
  from their locked distribution sources, without consulting another product
  peer for source, policy, or evidence
- **AND** npm repository tools are installed from the committed transitive lock with install scripts disabled
- **AND** GitLab Linux bootstrap is defined once and inherited by every consuming job
- **AND** GitLab source verification uses only its declared source-tool closure
- **AND** native acceptance can execute every tool in its declared command closure
- **AND** no verification or provenance gate is weakened

#### Scenario: A required runner is unavailable

- **WHEN** no admitted runner can execute a required platform gate
- **THEN** the pipeline fails or reports the unavailable gate within a bounded interval
- **AND** does not remain pending indefinitely

### Requirement: One CI graph projects to independent Forges

The repository SHALL define its semantic CI graph once and deterministically
project it to GitHub and GitLab. Each selected Forge SHALL run its own required
macOS and Linux native jobs for the exact product commit. Projection
differences SHALL be limited to provider syntax, runner selectors, and
platform-specific shell commands. Neither Forge's result SHALL substitute for
a required job on the other Forge.

#### Scenario: A projection is regenerated

- **WHEN** the canonical CI graph changes
- **THEN** both Forge configurations are regenerated in one operation
- **AND** validation rejects hand-edited semantic drift.

#### Scenario: One Forge lacks a native runner

- **WHEN** a selected Forge cannot execute a required native-platform job
- **THEN** that job remains required and that Forge is not accepted as green
- **AND** the other Forge may continue independently, but its result does not
  satisfy the missing peer-local job.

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

- **WHEN** either Forge's manual pipeline selects an exact signed candidate and
  published predecessor for performance measurement
- **THEN** the existing native executor SHALL select the release-owned
  measurement scope with its complete platform tool closure
- **AND** unselected jobs SHALL NOT add performance-only prerequisites
- **AND** raw samples and diagnostics SHALL remain in the existing job artifacts
  on success and failure
- **AND** performance SHALL NOT substitute for required lifecycle evidence.

#### Scenario: A fork requests review execution in the parent project

- **WHEN** a GitLab merge request names a source project other than the project
  executing the parent pipeline
- **THEN** neither the workflow nor its review jobs admit that event onto the
  project's native runners
- **AND** a same-project developer review retains the required quality and
  native checks
- **AND** this fork guard does not establish isolation between same-project
  developer jobs and protected jobs on persistent Shell runners.

#### Scenario: Native review preserves manager and protected authority

- **WHEN** a selected peer admits untrusted review code to a native executor
- **THEN** OS-enforced identity, storage and execution separation SHALL prevent
  that code from reading Runner-manager credentials or protected-job state, or
  elevating into their owner's authority
- **AND** actual job-context denied access and per-job cleanup before reuse SHALL
  be qualified without reading secret values
- **AND** distinct identities, cleared environments and successful source checks
  alone SHALL NOT qualify containment
- **AND** executor destruction MAY implement the boundary but SHALL NOT be the
  required topology.

#### Scenario: A maintainer omits the manual commit base

- **WHEN** either Forge starts manual verification without an explicit commit base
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

#### Scenario: GitLab verifies release assets after native jobs

- **WHEN** GitLab downloads and verifies the complete released artifact matrix
- **THEN** its OS-independent verifier runs on the Linux container selector,
  not the persistent macOS Shell selector that also accepts review code
- **AND** macOS native evidence remains required on its own job
- **AND** this relocation does not by itself prove Shell runner isolation for
  review, tag, or other protected work.

#### Scenario: The sibling product peer is unavailable

- **WHEN** a selected AIGW Git repository, Release, and API are unavailable
- **THEN** the other selected peer SHALL run its required graph from its own
  exact product object without fetching AIGW source, policy, evidence, or
  assets from the unavailable peer
- **AND** tool distribution hosted by the unavailable Forge platform SHALL
  NOT be treated as independent or waived by disclosure.

#### Scenario: Cold-cache CI survives a sibling platform outage

- **WHEN** one selected Forge platform and its container and asset endpoints
  are unavailable, the other peer has no restored tool cache, and a new product
  SHA requires its complete CI graph
- **THEN** the other peer SHALL reconstruct its locked tool closure without
  that unavailable platform and execute its required macOS and Linux
  jobs for that exact SHA
- **AND** a warm cache, another peer's result, or a partial matrix SHALL NOT
  substitute for this cold-cache evidence
- **AND** a missing runner or tool SHALL leave that peer unverified, not green
  by exception.

### Requirement: Every integration path produces exact-commit evidence

Proposal creation and update, review commits, maintainer integration, `dev`,
`main`, and release tags SHALL trigger the evidence appropriate to the event
and exact Git object. Evidence MAY be reused only when its inputs and claimed
facts are identical and an admitted verifier establishes that equivalence.
Until that verifier exists, each accepted-branch and release-branch push SHALL
execute its own required graph, even when their object IDs are equal.

#### Scenario: A proposal receives another commit

- **WHEN** a contributor updates an open proposal
- **THEN** required review checks run for the new exact commit
- **AND** an earlier green commit cannot satisfy the updated proposal.

#### Scenario: A maintainer advances an accepted branch

- **WHEN** an authorized maintainer uses an admitted fast-forward path
- **THEN** the destination event still obtains or verifies its required
  exact-commit evidence
- **AND** bypassing a merge request does not bypass product proof.

#### Scenario: Integration is reviewed for release

- **WHEN** a review targets the declared release branch on either Forge
- **THEN** the selected review commit SHALL receive source quality and the
  Forge's admitted native checks before merging
- **AND** updating that review SHALL check its new selected commit
- **AND** accepted-ref parity SHALL remain a release-branch push observation,
  not a prerequisite that demands the unmerged target already equal the source.

#### Scenario: A reviewed proposal reaches the accepted branch

- **WHEN** a proposal review merges into the declared accepted branch
- **THEN** its resulting push SHALL run the required graph for that accepted
  object, independently of the earlier review result
- **AND** it SHALL NOT require the release branch to have advanced already.

#### Scenario: A maintainer publishes equal accepted and release refs

- **WHEN** an atomic publication advances both protected refs to one object
- **THEN** each resulting branch event SHALL execute its required verification
- **AND** only the release-branch push SHALL check that both refs name its exact
  object; matching SHAs alone SHALL NOT stand in for verified evidence reuse.

#### Scenario: A release tag is created

- **WHEN** a signed release tag points to an accepted commit
- **THEN** release construction and publication consume that exact commit
- **AND** `main`, `dev`, the tag, assets, checksums, signatures, provenance, and
  reported version agree where the release policy requires identity.

#### Scenario: Published artifacts are ready for hosted observation

- **WHEN** publication and immediate asset readback have completed for a peer
- **THEN** the delivering operator SHALL dispatch that peer's artifact
  verification with the exact release tag
- **AND** the verifier SHALL download from that peer rather than another peer
- **AND** Release record creation alone SHALL NOT imply complete asset upload
- **AND** hosted artifact verification SHALL NOT require a signing secret or
  repeat artifact construction.

### Requirement: Output failure preserves the operation boundary

Required verification and publication commands SHALL propagate output failures
without misrepresenting which effects have already completed.

#### Scenario: A gate cannot report its start

- **WHEN** the shared executor cannot write required progress for the next gate
- **THEN** it reports the output error and does not execute that gate or any later
  gate.

#### Scenario: Publication succeeds but its report cannot be written

- **WHEN** a Forge release has been verified and writing its result fails
- **THEN** the command returns the output error with completed-publication context
- **AND** it neither rolls back nor repeats the completed external operation.

### Requirement: Publication credentials remain within their authority

Metadata and upload requests SHALL use their selected endpoint without automatic
redirects. Download verification MAY follow CDN redirects while preserving HTTPS
and the native redirect bound or a caller-provided stricter policy. Publication
credentials SHALL be scoped to the selected API authority for asset downloads.
The verified Forge response MAY select a distinct upload host; its URL SHALL be
absolute HTTP(S), contain no user information and preserve HTTPS.

#### Scenario: Metadata or upload redirects elsewhere

- **WHEN** a metadata or upload endpoint returns a redirect
- **THEN** publication reports failure without contacting the redirect target
- **AND** no caller-owned HTTP client is modified.

#### Scenario: An asset follows a CDN redirect

- **WHEN** artifact retrieval crosses a scheme, host or effective-port boundary
- **THEN** the next request contains no publication credentials
- **AND** later hops do not restore those credentials, even on return to origin
- **AND** HTTPS downgrade fails before contacting the insecure endpoint.

#### Scenario: Metadata provides a direct external asset link

- **WHEN** a verified release names an asset outside the selected API authority
- **THEN** the asset is fetched without publication credentials
- **AND** its bytes must still match the locally verified artifact.

### Requirement: Published lifecycle verification selects its predecessor

When a peer's read-only release verification runs the native lifecycle against
an existing release's published bytes, it SHALL consume an explicitly selected
published predecessor of 0.7.0 or later from the same peer, verify that
predecessor by its own signed matrix and its source, and run the upgrade and
rollback journeys from it. Its own matrix SHALL be the files that its signed
manifest names. It SHALL NOT rebuild, retag, sign or publish either release.

#### Scenario: A maintainer selects a published predecessor

- **WHEN** release verification selects native lifecycle and a published
  predecessor tag for an existing release
- **THEN** native acceptance SHALL download that predecessor from the same peer
  and verify its signatures and source before product execution
- **AND** the lifecycle journeys SHALL run against the selected release's
  published archive.

#### Scenario: No predecessor is selected

- **WHEN** release verification selects native lifecycle without a published
  predecessor
- **THEN** the lifecycle journeys SHALL fail before product execution
- **AND** the run SHALL NOT pass as lifecycle evidence.

#### Scenario: A predecessor older than 0.7.0 is selected

- **WHEN** native acceptance selects a published predecessor older than 0.7.0,
  by tag, by artifacts or in an input archive
- **THEN** it SHALL refuse that predecessor before product execution and name
  0.7.0 as the oldest one, because an older release cannot read `aigw.toml`.

#### Scenario: The predecessor was published with another platform matrix

- **WHEN** the selected predecessor's signed manifest names archives for
  platforms that the current release no longer publishes
- **THEN** native acceptance SHALL verify the predecessor against the files
  that its manifest names, with their digests, its signature and its rebuilt
  provenance, not against the current release's platform matrix
- **AND** it SHALL refuse a predecessor whose manifest does not name at least
  one platform archive of its version followed by its dependency reports and
  its provenance, or whose directory holds a file that the manifest does not
  name or lacks one that it names.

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

- **WHEN** a GitLab native job selects existing artifacts without full quality
  or a lock refresh
- **THEN** the Forge configuration SHALL select the artifact tool closure from
  the same inputs, without a shell condition
- **AND** the native command SHALL skip the source bootstrap and source
  qualification.

### Requirement: Release selection ignores transport tags

Release tooling SHALL select a release only from a tag whose name starts with
`v`. A manual dispatch from any tag ref SHALL honor its selected native
platform.

#### Scenario: A transport tag is checked out

- **WHEN** the selected ref is a tag that does not start with `v`
- **THEN** release selection SHALL report no release tag.

#### Scenario: A maintainer dispatches one platform from a tag ref

- **WHEN** a manual Verify run from a tag ref selects one native platform
- **THEN** only that platform's native job SHALL run.

### Requirement: Hosted evidence identity is Forge-portable

Hosted acceptance SHALL bind its executed input to the exact selected product
commit and tree. Historical observations SHALL retain their original identity
and SHALL NOT become current acceptance merely because their commit is an
ancestor. Independent peers receive the same local objects; tree-only
substitution, peer-specific identity rewriting and commit maps establish no
equivalence.

#### Scenario: Evidence names the accepted product commit

- **WHEN** a hosted job claims current product acceptance
- **THEN** its measured commit and tree SHALL equal the object selected for that
  job, with raw results retained at the job's evidence owner.

#### Scenario: Evidence records a commit from the peer Forge

- **WHEN** evidence names a product commit observed on either peer
- **THEN** that identifier SHALL refer to the same locally constructed object
- **AND** the job SHALL NOT use another peer's rebuilt object or a commit map
  as a substitute for its selected source.

#### Scenario: The recorded commit object is locally available

- **WHEN** a historical observation is retained for comparison
- **THEN** its recorded commit and tree SHALL remain resolvable as observed
- **AND** ancestry or source availability alone SHALL NOT certify a later HEAD.

### Requirement: Independent Forge parity

GitLab and GitHub SHALL be independent projections of one local Git object
authority. For every newly published product branch and formal release, local
Git and each selected peer SHALL expose the exact same commit OID, annotated tag
object OID, peeled commit, and tree. Tree-only equality, provider-qualified tag
namespaces, identity replay, and commit maps SHALL NOT be accepted as parity.

#### Scenario: Equivalent provider projection

- **WHEN** one signed local commit or annotated tag is published to both peers
- **THEN** the complete object identity SHALL be exactly equal on local Git,
  GitLab, and GitHub.

#### Scenario: Real source drift

- **WHEN** a peer commit or tag has an equal tree but a different object OID
- **THEN** synchronization SHALL fail as real product-object drift.

### Requirement: Portable exact-version CI bootstrap

GitLab Linux bootstrap SHALL use the exact Mise image version and digest
projected by CUE and the repository-locked tool closure. Native distribution
clients SHALL own bounded transport failure handling. Linux jobs SHALL inherit
this owner rather than duplicate installation, substitute an image or installer,
or weaken integrity policy.

#### Scenario: The repository graph needs a Linux host capability

- **WHEN** a locked tool, trust check, native compiler path, or race-enabled test
  needs an operating-system capability absent from the selected Linux image
- **THEN** the CUE-owned Linux toolchain SHALL declare and install the minimal
  complete package set before invoking Mise or the repository graph
- **AND** all GitLab Linux jobs SHALL inherit the same preparation without
  job-local copies, alternate images, or unbounded retries
- **AND** jobs that exercise CGO-dependent behavior SHALL explicitly enable CGO
  through the same CUE projection.

#### Scenario: Transient HTTP transport failure

- **WHEN** an installer or asset transfer encounters a transient transport error
- **THEN** the native distribution client may retry within its bounded policy
- **AND** unresolved transport or integrity failure stops the job without
  claiming bootstrap success or substituting an unverified tool
- **AND** a retry retains the selected lock and integrity requirements.

### Requirement: Release transport is independent of CI execution

The existing release publisher SHALL accept local operator execution and CI
execution through the same signed-artifact and source-verification path.
GitLab authentication SHALL select exactly one access token or CI job token
without manufacturing a job identity or exporting a signing private key.

#### Scenario: A local operator publishes to GitLab

- **WHEN** `GITLAB_TOKEN` is supplied and `CI_JOB_TOKEN` is absent
- **THEN** the existing upload and publication commands SHALL use the native
  access-token header for upload, metadata and same-origin asset readback
- **AND** CI job-token execution SHALL retain its native job-token header
- **AND** ambiguous or missing credentials SHALL fail before network access
- **AND** redirects away from the selected authority SHALL strip credentials,
  including when the redirect chain later returns to that authority
- **AND** artifact trust, exact tagged source and complete asset verification
  SHALL remain unchanged.

#### Scenario: Published artifacts are qualified independently

- **WHEN** the operator publishes one accepted, signed artifact matrix to
  selected peers and requests post-publication verification
- **THEN** each peer SHALL download only its own complete artifact set and run
  the same read-only signature, inventory and tagged-provenance verifier
- **AND** hosted verification SHALL require public trust and download access,
  not a signing private key or a new artifact build
- **AND** tag creation SHALL still run source and native-platform checks
- **AND** missing trust, missing assets, checksum mismatch, invalid signatures
  or mismatched source SHALL fail rather than trigger reconstruction
- **AND** source CI, artifact verification and installed-product acceptance
  SHALL retain distinct completion claims.

### Requirement: Diagnostic assertions read text, not terminal presentation

Tests and gates that assert a native tool's diagnostics SHALL judge the
diagnostic text after removing terminal escape sequences. A hosted runner that
colors the output SHALL reach the same judgement as an uncolored local
terminal. Tests that assert AIGW's rendered output SHALL reach the same
judgement wherever the renderer breaks a line.

#### Scenario: A hosted runner colors a native tool's warning

- **WHEN** a native tool prints an expected warning with ANSI escape sequences
  between its words
- **THEN** the assertion SHALL count that warning exactly once
- **AND** the same output without escape sequences SHALL yield the same count.

#### Scenario: A rendered path wraps at the terminal width

- **WHEN** a test renders a path wider than the terminal width, so that the
  position of its line break depends on the length of the host's temporary
  directory
- **THEN** the assertion SHALL find the complete path at every break position.

### Requirement: Retained job evidence has one declared lifetime

Every artifact that a hosted job retains SHALL declare its expiry as one number
of days, which the CI model declares once and both Forge projections carry.

#### Scenario: A job retains evidence

- **WHEN** a GitHub job uploads an artifact or a GitLab job declares artifacts
- **THEN** the upload step SHALL carry the declared number as its retention,
  and the artifact declaration SHALL carry it as its expiry
- **AND** the projection test SHALL fail for an upload step or an artifact
  declaration without it, or with another number.

#### Scenario: The lifetime changes

- **WHEN** the declared number of days changes
- **THEN** one field of the CI model changes, and regeneration carries it into
  both projections.

### Requirement: Native review isolation proves denial of its protected resource

A native review job given an exact protected resource SHALL report isolation
only when its own identity cannot read that resource and holds no elevation
grant. A resource behind a directory that denies the review identity traversal
SHALL count as unreadable, and the report SHALL mark its identity as asserted
by the operator, because the review identity cannot observe it.

#### Scenario: The resource is visible but unreadable

- **WHEN** the review identity can observe the resource as a regular file but
  opening it is denied, and the noninteractive sudo listing shows no grant
- **THEN** the job SHALL report a denied direct read and no elevation grant.

#### Scenario: The resource sits behind a closed directory

- **WHEN** observing the resource is denied by permission
- **THEN** the job SHALL still require the absence of an elevation grant
- **AND** it SHALL report a denied direct read at traversal with an
  operator-asserted identity.

#### Scenario: Isolation cannot be shown

- **WHEN** the resource is readable, missing from a visible directory or not a
  regular file, or sudo reports a grant or cannot prove its absence
- **THEN** the job SHALL fail before product execution.

### Requirement: Artifact jobs prepare only their own Forge's CLI

A native artifact job SHALL prepare the Forge CLI of its own peer and not the
other peer's. Source and full-quality jobs MAY prepare both.

#### Scenario: A GitHub artifact job prepares its tools

- **WHEN** a GitHub artifact job prepares its tools
- **THEN** it SHALL prepare gh and not glab
- **AND** no GitHub workflow input SHALL select another source for glab.
