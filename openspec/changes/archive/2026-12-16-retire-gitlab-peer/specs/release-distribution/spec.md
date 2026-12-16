## MODIFIED Requirements

### Requirement: Final distribution bytes have one authority

Signing and notarization SHALL precede final inventory and checksums. Detached
SSH manifest signatures, provenance, and native acceptance remain required. Each
selected Forge and package-manager projection SHALL identify the same accepted
bytes. Native acceptance builds host targets; full construction emits the
complete matrix. Reproducibility remains separate from trusted timestamps and
notarization. Published bytes SHALL NOT be replaced under an existing release
identity.

#### Scenario: A published release already exists

- **WHEN** a newly signed artifact differs from a published artifact
- **THEN** it SHALL require a new release identity rather than replacing the published bytes.

#### Scenario: Internal archives are rebuilt without publisher credentials

- **WHEN** construction uses identical source, toolchain, and release epoch on
  either side of a wall-clock boundary without publisher credentials
- **THEN** the complete archive matrix SHALL be byte-identical
- **AND** extracted macOS binaries SHALL pass native signature verification
  with ad-hoc signatures and Hardened Runtime
- **AND** that result SHALL NOT establish publisher trust, notarization, or
  access to retained credentials.

#### Scenario: Native acceptance builds its asset

- **WHEN** native acceptance runs on macOS or Linux without Apple
  signing credentials
- **THEN** it SHALL build only its current operating system's declared targets
- **AND** full release construction SHALL still require the complete matrix
- **AND** construction SHALL leave existing credentials and host trust intact.

#### Scenario: Selected peers expose identical release assets

- **WHEN** the declared peer publishes one accepted product release
- **THEN** its immutable asset bytes and manifests SHALL agree with the accepted
  local artifacts
- **AND** the platforms it serves SHALL equal the local supported set.

#### Scenario: The complete matrix is constructed

- **WHEN** full release construction emits the archive matrix
- **THEN** it SHALL contain exactly the `darwin-arm64`, `linux-arm64` and
  `linux-amd64` archives with their checksums and provenance
- **AND** no Windows archive, zip archive, `.exe` or `darwin-amd64` archive
  SHALL be built, signed or published
- **AND** the Homebrew cask SHALL name `darwin-arm64` as its only macOS archive.

#### Scenario: A Mac without ARM64 installs the cask

- **WHEN** a user installs the Homebrew cask on a Mac whose processor is not
  ARM64
- **THEN** the cask SHALL declare that it depends on ARM64, so that Homebrew
  refuses the installation
- **AND** no AIGW program SHALL be installed on that Mac.

### Requirement: Local-first independent publication topology

AIGW SHALL have one local product-object authority and zero or one independent
optional publication peer; this repository declares GitHub. The peer SHALL own
only its remote transport, hosted CI, Release record, and assets. Publication
MUST push the exact locally signed commit and annotated tag and MUST NOT query,
rewrite, or depend on another peer.

#### Scenario: No Forge is configured

- **WHEN** the repository is used with zero remote peers
- **THEN** verification, signing, build, installation, upgrade, uninstall, and
  runtime acceptance SHALL remain complete locally.

#### Scenario: One Forge is unavailable

- **WHEN** the declared peer cannot verify or publish
- **THEN** local verification, signing, build and installation SHALL remain
  independently operable
- **AND** publication SHALL be reported as incomplete rather than weakening the
  local product lifecycle.

#### Scenario: Main is published

- **WHEN** an operator selects local `main`
- **THEN** one atomic peer push SHALL set remote `main` and `dev` to that exact
  commit or change neither
- **AND** only an explicit `proposal/*` selection MAY publish one matching ref
- **AND** `candidate/*`, `work/*`, and arbitrary branches SHALL not be
  publication inputs.

#### Scenario: The canonical specification is verified

- **WHEN** the repository architecture gate reads the product-control-plane
  specification
- **THEN** it SHALL find exactly one terminal newline
- **AND** the local-first exact-object publication requirement SHALL remain
  unchanged.

### Requirement: Native artifact acceptance keeps its own execution closure

Selected prebuilt or tagged products SHALL use only the artifact journey's
required native tools unless full source quality or lock refresh is selected.
Source, review, and full qualification SHALL retain the complete locked
bootstrap, quality, and security graph. A same-version verifier MAY accept an
exact signed untagged product commit with matrix signatures, clean source,
and matching provenance. Artifact results SHALL NOT replace failed source
qualification.

#### Scenario: A newer verifier consumes a prebuilt candidate

- **WHEN** native acceptance selects existing candidate bytes and their exact
  signed commit without full quality or lock refresh
- **THEN** the original Runner identity SHALL execute the artifact journey
  without npm bootstrap or repeated source-wide tests
- **AND** mutable refs, unsigned objects and mismatched provenance SHALL fail
  before product execution.

#### Scenario: Source qualification remains required

- **WHEN** full quality, lock refresh or a source-only native journey is selected
- **THEN** the complete declared source tool and gate graph SHALL remain required
- **AND** a successful prebuilt journey SHALL NOT close an outstanding quality
  or release-security failure.

#### Scenario: Manual diagnostics cannot impersonate required checks

- **WHEN** GitHub dispatches a manual workflow, including tag or single-platform
  diagnostics
- **THEN** its checks SHALL have identities distinct from canonical required
  review and push checks, even when skipped jobs report success
- **AND** release admission SHALL retain the exact tag push and canonical job set.

## REMOVED Requirements

### Requirement: Complete Forge commit provenance

**Reason**: One scenario compared two peer branch tips, and GitHub is now the only declared peer.
**Migration**: Added as 'Published refs carry exact product provenance', whose peer scenario compares the declared peer with the local object.

### Requirement: Atomic published-history replacement

**Reason**: Its prose and one scenario required cutting over GitLab and GitHub as independent peers.
**Migration**: Added as 'Atomic published-history replacement on the declared peer'.

### Requirement: Release helpers preserve selected source identity

**Reason**: One scenario qualified the GitLab API endpoint and stored routing, which leave with the peer.
**Migration**: Added as 'Release helpers preserve the selected Forge source identity', with that scenario left out.

## ADDED Requirements

### Requirement: Published refs carry exact product provenance

Every published branch tip MUST identify the exact locally constructed product
commit. The complete reachable product history MUST preserve its original
author and committer identities and MUST verify with the explicit product trust
input. A Forge protected context SHALL provide only its independent transport
credential, remote coordinate, and hosted verification; it SHALL NOT construct,
rewrite, or re-sign a product commit.

#### Scenario: Reachable history contains invalid provenance

- **WHEN** any reachable commit has a different author or committer from its
  local product object, lacks a trusted signature, or is hidden behind a floor
  or mailmap
- **THEN** commit-provenance verification SHALL fail and publication SHALL stop.

#### Scenario: Stable inputs advance

- **WHEN** a newer stable supported compiler, module, or CI action is selected
- **THEN** its repository-owned authority SHALL record the exact version
- **AND** all native and repository gates SHALL pass before publication.

#### Scenario: The product commit reaches the declared peer

- **WHEN** the declared peer publishes one accepted local revision
- **THEN** its branch tip SHALL equal the local commit OID exactly
- **AND** the peer MAY use its own transport credential without changing the
  product object.

### Requirement: Atomic published-history replacement on the declared peer

An authorized cutover MUST project one exact local product object to every
selected ref in a single atomic peer transaction. The declared peer SHALL be cut over and
verified independently; it SHALL NOT be read as authority for the local
object.

#### Scenario: A protected peer is cut over

- **WHEN** exact old tips, the signed local object, and temporary destructive
  authorization are all present
- **THEN** remote `main` and `dev` SHALL move atomically to that exact object
- **AND** force-push authorization SHALL be restored to disabled immediately
  after re-observation.

#### Scenario: The declared Forge graph has been replaced

- **WHEN** the declared peer completes an explicitly authorized historical cutover
- **THEN** each selected branch and formal release tag SHALL equal the same
  local product objects exactly
- **AND** completion SHALL additionally require exact-tip hosted CI, matching
  asset digests, refreshed active evidence bindings, and the cutover receipts.

### Requirement: Release helpers preserve the selected Forge source identity

Release metadata and artifact helpers SHALL use the selected source's origin
and repository. Ambient client defaults SHALL NOT select a different host,
protocol or API subfolder. Existing client credentials and unrelated settings
SHALL remain unchanged.

#### Scenario: GitHub CLI has an unrelated default host

- **WHEN** an admitted GitHub release uses the authenticated CLI fallback
- **THEN** metadata and downloads SHALL bind the selected source rather than
  the ambient `GH_HOST` value.

#### Scenario: Release coordinates have ambiguous URL meaning

- **WHEN** an origin lacks a hostname or carries a path, query or fragment,
  including an empty query or fragment marker
- **THEN** update and build admission SHALL reject it before network or
  helper execution
- **AND** repository coordinates SHALL retain their unescaped namespace and
  project meaning under native relative-path and URL encoding rules
- **AND** missing namespaces, dot segments or encoded separators SHALL NOT
  reach a Forge.

#### Scenario: A release uses an explicit IPv6 authority

- **WHEN** an HTTPS origin includes a bracketed IPv6 address, port and optional
  root slash with valid repository coordinates
- **THEN** admission SHALL preserve that source identity
- **AND** build metadata and runtime selection SHALL consume the same
  release-source address policy.

#### Scenario: A release embeds an explicit private-network peer

- **WHEN** a release configures an HTTP origin using a private, link-local or
  loopback IP address, `localhost`, or a reserved `.test` host
- **THEN** build metadata and runtime selection SHALL admit the same origin
  and repository without substituting an ambient peer
- **AND** public HTTP origins SHALL remain outside the admitted address set
- **AND** signature verification and explicit-HTTPS Token fallback SHALL retain
  their independent requirements; HTTP SHALL NOT imply transport confidentiality.
