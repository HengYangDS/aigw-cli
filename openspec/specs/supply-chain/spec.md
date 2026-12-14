# supply-chain Specification

## Purpose

Define how the repository supplies its locked tools, dependencies, scanners and
official clients, and the evidence that binds each to its lock.

## Requirements

### Requirement: Latest stable repository-owned supply chain

AIGW SHALL lock current stable Go, tool, Action, and release dependencies
through one repository-owned authority for each ecosystem. Mise's `minimum_release_age` SHALL declare the one release age, in whole hours;
every other source SHALL hold it; Renovate skips it for a security fix. The declared Go toolchain and resolver SHALL own
transitive closure; local verification and both Forge projections SHALL consume
those declarations rather than duplicate version literals or compatibility
fallbacks.

#### Scenario: A stable transitive update is available

- **WHEN** the Go resolver reports a newer stable transitive dependency
- **THEN** the owning direct dependency and native resolver SHALL determine its
  admissible closure; an unused transitive update SHALL NOT create a new pin
- **AND** an admitted graph change SHALL refresh declarations and locks together
  and pass complete native verification before integration

#### Scenario: A preceding archive projection changes text layout

- **WHEN** an OpenSpec archive projection leaves a surplus terminal blank line
- **THEN** the same native gate SHALL reject it
- **AND** the active closeout SHALL restore canonical text without weakening policy

#### Scenario: A declared stable dependency advances

- **WHEN** the locked supply chain is refreshed
- **THEN** local development, GitLab, and GitHub resolve the same declared versions
- **AND** obsolete pins and compatibility fallbacks are removed.

#### Scenario: A runner-owned tool advances with its declaration

- **WHEN** a refreshed declaration moves a tool that a CI runner supplies, such
  as the Mise executable on a shared runner host
- **THEN** the CUE authority SHALL pin that release's version and the digest of
  the executable that each runner will run
- **AND** every job SHALL verify that executable before it consumes the new
  declaration.

#### Scenario: A refresh has no window for a runner-owned tool

- **WHEN** the candidate calculation reports a newer release of a tool that a CI
  runner supplies, and that runner cannot carry the release before the refresh's
  proposal is published
- **THEN** the refresh SHALL keep the pinned release
- **AND** it SHALL name the Change that moves the declaration together with the
  runner's supply, with an owner and a date.

#### Scenario: An admitted tool release fails its own consistency check

- **WHEN** a native job reports that the admitted release of a tool is internally
  inconsistent, such as a tool finding its own release incomplete
- **THEN** the declaration SHALL advance to the stable release that fixes it, or
  return to the previous release, on every Forge projection and runner
- **AND** the tool's warning SHALL be absent from the next native jobs.

#### Scenario: A security advisory names a locked tool

- **WHEN** a published advisory places the locked release of a tool in its
  vulnerable range, such as uv before 0.13.4 trusting a compromised CA
- **THEN** the declaration and its lock SHALL advance to the first fixed stable
  release without the ordinary release-age delay
- **AND** the advance SHALL pass complete native verification before
  integration.

#### Scenario: A security advisory names the toolchain in released programs

- **WHEN** an advisory places the locked Go standard library in its vulnerable
  range, such as Go before 1.27.3 trusting compromised intermediate certificates
- **THEN** the Mise declaration, the `go.mod` directive and the
  standard-library scan override SHALL advance together to the first fixed
  stable toolchain
- **AND** the next AIGW release SHALL be built with it, because released
  programs embed the standard library.

#### Scenario: A qualified native client release advances

- **WHEN** the admitted native client releases advance past their pinned
  versions and the repository's minimum release age
- **THEN** the CUE authority SHALL pin the exact new versions once, and both
  Forge projections and every native host's client supply SHALL follow from it
- **AND** the native client journey of each supplying host SHALL pass with the
  new versions before the forges integrate them.

#### Scenario: A candidate lookup cannot reach its datasource

- **WHEN** the candidate calculation cannot reach the datasource of a declared
  dependency, such as the Go module proxy or a container registry
- **THEN** that dependency SHALL remain unaudited rather than current, and the
  failed lookups SHALL be retained as the calculation's evidence
- **AND** a later calculation that reaches the datasource SHALL audit it before
  the supply chain is described as current.

#### Scenario: A new release is still inside the minimum release age

- **WHEN** the newest stable release of a declared dependency was published
  less than the repository's minimum release age ago, and no advisory names the
  locked release
- **THEN** the refresh SHALL keep the locked release and name the held release
  and the time when its age ends
- **AND** a later refresh SHALL take it once that age has passed.

#### Scenario: A release publishes its packages at different times

- **WHEN** a release ships as several packages that the registry records with
  different publish times, such as a native client's platform packages
- **THEN** its minimum release age SHALL run from the latest publish time among
  the packages that the supplying hosts install
- **AND** a refresh SHALL NOT pin the release before that age has passed for
  each of those packages.

#### Scenario: A release comes from a source that cannot replace it

- **WHEN** the newest stable release of a dependency comes from a source that
  cannot replace a published artifact under the same identity, such as a Go
  module in the checksum database, a Mise tool locked by checksum, a container
  image pinned by digest or an Action pinned by commit
- **THEN** the refresh SHALL hold it for the declared minimum release age, as
  it holds a release from a registry that can still unpublish one, such as npm
- **AND** the lock SHALL bind the checksum, digest or commit that its publisher
  serves.

#### Scenario: The minimum release age changes

- **WHEN** the minimum release age is raised or lowered
- **THEN** one value, Mise's `minimum_release_age`, SHALL change, written as a
  whole number of hours, and `mise run fix` SHALL write it into every other
  source
- **AND** the repository's dependency checks SHALL fail while another rule
  declares an age of its own, or while a security fix does not skip the age.

#### Scenario: A source holds another age than the declared one

- **WHEN** Renovate's root age or npm's `min-release-age` differs from the
  declared age, which npm holds in whole days rounded up and, at zero, leaves
  out
- **THEN** the repository's dependency checks SHALL fail and name that file
- **AND** `mise run fix` SHALL write the declared age into it.

#### Scenario: A security fix is younger than the declared age

- **WHEN** a security fix is published inside the declared age
- **THEN** Renovate's security rule SHALL propose it without waiting
- **AND** npm SHALL hold it for the age, because the repository admits no npm
  exemption, and a change that takes it sooner SHALL say so.

#### Scenario: A registry publishes no release time

- **WHEN** the minimum release age is above zero and the registry of a pinned
  image publishes no time for a newer release, such as a container registry
  outside Docker Hub
- **THEN** the candidate calculation SHALL hold that release rather than report
  it as an update
- **AND** the refresh SHALL take it only after its publisher's own release
  record shows that it is past the age.

#### Scenario: A stable release breaks a declared resolution mode

- **WHEN** the newest stable release of a tool makes a resolution mode that
  the repository's verification declares fail, such as Mise 2026.11.0 refusing
  a locked npm tool in safe mode
- **THEN** the refresh SHALL keep the locked release and name the failing mode,
  the owner of the hold and its exit condition
- **AND** it SHALL NOT disable that mode or patch the tool to make the release
  pass.

#### Scenario: An advisory names a dependency that a locked tool bundles

- **WHEN** a published advisory names a dependency that the locked release of
  a tool bundles, such as npm bundling undici, and a newer release of that tool
  bundles a fixed version
- **THEN** the declaration and its lock SHALL advance to that tool release as for
  an advisory that names the tool itself.

### Requirement: A vulnerable exact transitive pin is overridden

When a direct dependency pins a transitive release that a published advisory
places in its vulnerable range, the package manifest SHALL override that pin,
scoped to that dependency, with the highest fixed stable release. The override
SHALL leave when a release of the dependency requires a fixed release itself.

#### Scenario: A direct dependency pins a vulnerable release exactly

- **WHEN** an advisory places a release that a direct dependency pins exactly
  in its vulnerable range, such as re2js 2.8.6 in markdownlint 0.42.0
- **THEN** the manifest SHALL override that dependency's pin with the highest
  fixed stable release, without the ordinary release-age delay
- **AND** the lock SHALL change only for that override, and the repository's
  checks SHALL pass with it before integration.

#### Scenario: The dependency adopts a fixed release

- **WHEN** the refresh adopts a release of the dependency that requires a fixed
  release itself
- **THEN** the same refresh SHALL remove the override
- **AND** the lock SHALL resolve the dependency's own requirement.

### Requirement: Dependency evidence binds the selected lockfiles

The release scanner invocation and report admission SHALL share one exact
lockfile-path selection. Normalization SHALL admit every selected lockfile
exactly once with nonempty package observations and established license
identities before writing either report; an exact version-bound OSV license
override MAY correct a verified upstream metadata gap without suppressing
vulnerability observations. Scanning and admission SHALL precede artifact
construction.

#### Scenario: Dependency admission fails before construction

- **WHEN** the scanner fails, its output is malformed, or its scope is incomplete
- **THEN** GoReleaser, SBOM generation and signing SHALL NOT start
- **AND** accepted output and cleanup obligations SHALL remain unchanged.

#### Scenario: Scanner output does not establish the selected scope

- **WHEN** an OSV report is empty, partial, duplicated, attributed to another
  checkout or source kind, or lacks package observations
- **THEN** release construction SHALL fail before evidence signing
- **AND** neither normalized report SHALL be written
- **AND** accepted output SHALL remain unchanged and temporary construction
  state SHALL be reclaimed.

#### Scenario: Scanner reports an unestablished license

- **WHEN** an observed package has no license or reports a blank, `UNKNOWN`,
  `NOASSERTION`, or `NONE` license identity
- **THEN** release construction SHALL reject the dependency report before
  writing normalized evidence
- **AND** neither normalized license nor vulnerability evidence SHALL be signed.

#### Scenario: Locked package has incomplete upstream license metadata

- **WHEN** a maintainer verifies the license in an integrity-locked package but
  OSV reports an unestablished license
- **THEN** the selected OSV policy MAY override only that exact ecosystem,
  package name, and version
- **AND** the override SHALL leave vulnerability scanning active
- **AND** a later package version SHALL require a new license observation.

#### Scenario: The Go standard library is part of the scan

- **WHEN** release construction scans `go.mod`
- **THEN** the selected OSV policy SHALL keep the Go standard library at the
  module's Go version in the scanned inventory
- **AND** construction SHALL fail before signing unless each release program in
  the SBOM carries exactly one package of the main module that `go.mod`
  declares and exactly one standard library, at that version, as a dependency
  of that same program's main-module package.

### Requirement: A dependency scan exit needs a normalized advisory

A dependency scan that exits with findings SHALL fail unless its retained
evidence holds at least one normalized advisory.

#### Scenario: The scanner reports findings that normalization cannot name

- **WHEN** OSV-Scanner exits 1 and normalization finds no advisory
- **THEN** the dependency gate SHALL fail
- **AND** its exit record SHALL mark the scan as failed.

### Requirement: Dependency scanning runs only the locked scanner image

Dependency scanning SHALL run only the scanner executable whose SHA-256 equals
the asset that the source's Mise lock selects for the host platform and which
reports the locked version, and the scan SHALL observe that same executable.

#### Scenario: The scanner on PATH is not the locked image

- **WHEN** the resolved scanner's SHA-256 differs from the lock's asset for the
  host platform, it reports another version, or its image changes between the
  version report and the scan
- **THEN** the scan SHALL fail before writing either normalized report
- **AND** release construction SHALL NOT start GoReleaser, SBOM generation or
  signing.

### Requirement: Dependency reports name their scanner

Both dependency reports SHALL name the scanner's tool, version, platform,
SHA-256 and host-independent arguments, and each scan SHALL retain a local
receipt of its exact invocation and its raw report's digest.

#### Scenario: A scan names its scanner

- **WHEN** a scan runs with the locked image
- **THEN** both reports SHALL name the same scanner, with the source root and
  the evidence directory written as `{source}` and `{evidence}`
- **AND** the receipt SHALL record the executable's path and SHA-256, its
  version report, the exact arguments and the raw report's SHA-256.

### Requirement: Release provenance binds the locked scanner

Release provenance SHALL list the locked scanner asset that schema 2 dependency
reports name, verification SHALL refuse reports that name another image, and
schema 1 reports SHALL name no scanner and contribute no scanner dependency.

#### Scenario: A release names its scanner

- **WHEN** release construction writes schema 2 reports
- **THEN** the provenance SHALL list the lock's asset URL and SHA-256 for the
  scanner they name.

#### Scenario: An earlier release is verified

- **WHEN** verification reads schema 1 reports that name no scanner
- **THEN** the provenance SHALL include no scanner dependency and SHALL verify
  as before
- **AND** a schema 2 report without a scanner, or reports that name different
  scanners, SHALL be refused.

### Requirement: Candidate calculation reads every pin

The candidate calculation SHALL read every version and commit pin of the
repository's dependency authorities from the datasource of its publisher. The
supply chain SHALL NOT be described as current while a pin is unread. A
release's age SHALL run from a time its publisher records for that release.

#### Scenario: A pin moves to a different carrier

- **WHEN** a pin of the CUE authority, such as a native client version or the
  Hermes release commit, moves to a different carrier
- **THEN** the candidate calculation SHALL still read it with its pinned value
- **AND** the repository's dependency checks SHALL fail while a native client
  pin is read by no candidate rule or by more than one.

#### Scenario: A pinned client publishes a newer stable release

- **WHEN** a native client or Hermes publishes a newer stable release
- **THEN** the candidate calculation SHALL report it as an update, or as held
  by the minimum release age with the time when that age ends.

#### Scenario: A transitive locked release advances

- **WHEN** a release locked only as a transitive dependency publishes a newer
  stable release past the minimum release age
- **THEN** the candidate calculation SHALL report the lock refresh that takes it.

#### Scenario: A pinned client tags a build that is not a release

- **WHEN** the publisher of a pinned client tags a build that is not a stable
  release, such as the Hermes canary tag `v0.23.1+canary.20261110T064422Z`
- **THEN** the candidate calculation SHALL NOT report that tag as an update
- **AND** the repository's dependency checks SHALL fail while the rule that
  reads the client's release tag admits such a tag.

#### Scenario: A datasource dates a release by its day

- **WHEN** the datasource that a manager selects records a release by a day
  without a time, such as nodejs.org's index for Node or the Go release listing
  for the `go.mod` directive
- **THEN** the candidate calculation SHALL read that release's time from the
  publisher's own record: for Node the GitHub release of `nodejs/node`, for Go
  the release tag of `golang/go`
- **AND** the repository's dependency checks SHALL fail while the policy looks
  either release up in a datasource that dates it by its day.

### Requirement: Every native job runs the declared Mise release

Local verification and every Forge job SHALL run the Mise release that the
repository declares. A Mise release whose diagnostics the repository's tests
assert SHALL become the CUE pin and the repository floor together, and every
Mise executable that a job runs SHALL be verified by digest and version before
that job consumes the declaration.

#### Scenario: A Mise release changes an asserted diagnostic

- **WHEN** a repository test asserts a diagnostic that only a newer Mise release
  prints
- **THEN** the CUE pin, the generated Forge projections and the repository Mise
  floor SHALL name that release
- **AND** the hosted native jobs SHALL pass with it before integration.

#### Scenario: A runner owns its Mise

- **WHEN** the declared Mise advances while a runner holds a Mise executable
  of its own
- **THEN** that executable SHALL be verified by digest and version before any
  job of the new declaration runs
- **AND** an executable that no job consumes SHALL be removed rather than kept
  beside the current release.

#### Scenario: Projects share a macOS runner host

- **WHEN** the runners of several projects share a macOS ARM64 host whose shared
  Mise no single project's declaration governs
- **THEN** each of AIGW's GitLab jobs there SHALL verify the digest and version
  of that shared executable before any locked tool runs, and SHALL print the
  release it verified
- **AND** the word `mise` SHALL run that verified executable for the rest of the
  job, whatever the runner account's shell profile defines
- **AND** a missing executable, another digest or another version SHALL fail the
  job before the locked toolchain installs.

### Requirement: Each native host supplies its official clients

Real-client acceptance on a native host SHALL first supply exactly the clients
that the release owner declares for that platform, from their official
distributions at the pinned releases, and export each client's explicit
executable. Supply state SHALL stay in one job-owned directory that every
outcome removes. A missing or unverifiable distribution SHALL fail the supply
rather than narrow the journey.

#### Scenario: A Linux or macOS job requests real clients

- **WHEN** a GitHub native Linux or macOS job runs the retained-predecessor
  journey with real clients
- **THEN** it SHALL supply Codex and Claude Code from their official npm
  platform packages, and Hermes from its official release installer after that
  installer's pinned checksum matches
- **AND** the installed Hermes checkout SHALL be the unmodified pinned commit
  with its published launcher
- **AND** a Linux job SHALL first install the sandbox prerequisites that Codex
  documents for its host, the distribution's bubblewrap and its AppArmor
  profile, without lifting the host's user-namespace restriction.

#### Scenario: A supply fails or is interrupted

- **WHEN** an installation step fails, a pinned identity does not match, or the
  job is interrupted during supply
- **THEN** the supply SHALL stop the running installer and every process it
  started, without their cooperation
- **AND** it SHALL export no client and SHALL remove its directory.

#### Scenario: The job environment names other client state

- **WHEN** the job environment sets a client's home or tool directory, such as
  `HERMES_RUNTIME_DIR`
- **THEN** the official installer SHALL still keep its homes, tools, caches and
  launcher inside the supply.

#### Scenario: The job retires its supply

- **WHEN** the native job ends after acceptance, whatever its outcome
- **THEN** retirement SHALL remove only the recorded supply directory and prove
  it absent
- **AND** a process that still names the supply SHALL keep
  the directory and fail the job.

### Requirement: Platform-specific code builds only for its platform

Code that only one supported platform runs, such as macOS Keychain or Linux
Secret Service access, SHALL sit in files whose build constraints select that
platform, with a counterpart on the other platform where a shared caller needs
one. Each native job's statement coverage SHALL count only code that its host
can run.

#### Scenario: Each platform's credential store is measured on its own host

- **WHEN** the macOS and the Linux native job measure statement coverage
- **THEN** the macOS job SHALL count the Keychain code and not the Secret
  Service code
- **AND** the Linux job SHALL count the Secret Service code and not the
  Keychain code.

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
