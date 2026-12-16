## MODIFIED Requirements

### Requirement: Online update owns its temporary resources and preserves failure causes

An online update SHALL own all peer download directories within one operation
workspace and attempt to remove it on every return, preserving unrelated files
and the installation outcome. Failures SHALL keep their original causes, while
public diagnostics expose only safe state and recovery guidance. Forge
subprocesses SHALL disable native prompts explicitly. Each peer's checksum
manifest SHALL be authenticated against the embedded release public key before
checksums, extraction, or execution.

#### Scenario: Release construction binds one public key

- **WHEN** release construction embeds the release public key
- **THEN** it SHALL freeze that key once and use the same value to verify the
  actual checksum signature
- **AND** downloaded metadata SHALL NOT supply trust
- **AND** reported failures SHALL keep exact owned paths for internal callers.

#### Scenario: A checksum-consistent candidate lacks valid authentication

- **WHEN** an online peer supplies an archive and matching checksum manifest
- **AND** its signature is absent, malformed, signed by another key, or bound
  to different manifest bytes
- **THEN** the updater SHALL reject it before any candidate execution
- **AND** the current program and retained rollback bytes SHALL stay unchanged
- **AND** its exact owned download workspace SHALL be removed.

#### Scenario: Signing inputs change after release admission

- **WHEN** release construction froze the public key embedded in its programs
- **AND** another key signs the actual checksum manifest
- **THEN** construction SHALL reject the output before replacing accepted assets
- **AND** the prior accepted output SHALL remain unchanged.

#### Scenario: A release peer is temporarily unavailable

- **WHEN** the declared peer fails during metadata or asset transport
- **THEN** the updater SHALL classify the failure as unavailability
- **AND** the error SHALL retain that peer's cause
- **AND** authentication or integrity failures SHALL remain terminal.

#### Scenario: Workspace cleanup fails

- **WHEN** the operation's workspace cannot be fully removed
- **THEN** the error SHALL preserve its exact workspace and cleanup cause for
  internal inspection together with any preceding failure
- **AND** public output SHALL omit private paths and raw subprocess diagnostics
- **AND** if replacement completed, the diagnostic SHALL state that the program
  was updated rather than imply an unchanged or rolled-back installation.

#### Scenario: Replacement staging cleanup fails after activation

- **WHEN** a candidate or rollback program was activated but its staging
  directory cannot be removed
- **THEN** the program transition SHALL retain both its completed activation
  result and the cleanup failure
- **AND** public output SHALL report the active replacement and incomplete
  cleanup without claiming that program replacement failed.

## REMOVED Requirements

### Requirement: Official archives embed only the public release source

**Reason**: Its prose and one scenario named the GitLab release peer and the run-time variables that selected it.
**Migration**: Added as 'Official archives embed only the declared public release source', which refuses those retired variables instead of reading them.

## ADDED Requirements

### Requirement: Official archives embed only the declared public release source

An official build SHALL embed the public GitHub release origin and
repository as its only release source. A release variable that names the
retired GitLab peer SHALL be refused wherever a release source is
resolved, and the error SHALL name the variable to unset.

#### Scenario: A build environment names a retired GitLab release source

- **WHEN** release construction runs with `AIGW_GITLAB_RELEASE_ORIGIN` or
  `AIGW_GITLAB_RELEASE_REPOSITORY` set
- **THEN** it SHALL refuse before building and name the variable to unset.

#### Scenario: An operator updates with a retired GitLab variable set

- **WHEN** `aigw self update` runs with either retired variable set
- **THEN** it SHALL refuse before network access and name the variable to
  unset
- **AND** the embedded GitHub source SHALL remain the only release source.
