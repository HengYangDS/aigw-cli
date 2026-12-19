# program-lifecycle Specification

## Purpose

Define AIGW's own installation, update and rollback: the files an installation
describes, the resources an update owns, and the boundary between replacing
the program and reconciling clients.

## Requirements

### Requirement: Portable installation describes its own current files

`aigw self status` SHALL describe the invoked portable program from current
files without mutation, credential reads, valid configuration, or executing a
retained program. Versioned JSON SHALL bind absolute command and payload paths,
version, size, and SHA-256; human output SHALL report each file's byte size. A
rollback copy SHALL use the same identity model; absence SHALL be explicit.
Unreadable or nonregular files SHALL fail at their boundary. No persisted
registry SHALL supply the result.

#### Scenario: Observe an installed program without source or configuration

- **GIVEN** a portable installation outside its source checkout
- **AND** the configuration is absent or malformed
- **WHEN** the operator runs `aigw self status --json`
- **THEN** it reports the current program's file identity without modifying any
  file, reading credentials or starting a client
- **AND** a missing rollback copy is represented as `null`.

#### Scenario: Observe program replacement and rollback

- **WHEN** the operator observes an installation after update or rollback
- **THEN** the result reflects the files actually present at those paths
- **AND** human output reports the byte size of the current program and of the
  rollback copy when one is present
- **AND** install, update, rollback, uninstall and observation use one rollback
  path rule rather than parallel naming implementations.

#### Scenario: A rollback path needs a folder

- **WHEN** install, update, rollback or uninstall receives a program path
  without a `/` or `\` separator
- **THEN** it SHALL refuse that path rather than place a rollback copy in the
  working directory
- **AND** observation SHALL make the path absolute before it derives the
  rollback copy.

### Requirement: A local archive's identity is verified before a no-op result

An archive that `aigw self update --archive` selects SHALL pass checksum and
target-layout admission even when its version equals the running version.
Equal version labels SHALL NOT substitute for equal program bytes. Admission
and comparison SHALL preserve the current executable and retained predecessor.

#### Scenario: Reapply the exact current program

- **WHEN** a verified same-version archive contains the current executable's
  exact bytes
- **THEN** `aigw self update` reports an already-matching program without
  executing or replacing it, changing its predecessor, or consulting a remote
  source.

#### Scenario: Reapply an unverified or different same-version program

- **WHEN** the archive, checksum, target program, or current executable is
  unavailable or invalid, or the verified archive's program bytes differ
- **THEN** `aigw self update` fails without reporting a verified no-op
- **AND** current and retained programs remain unchanged.

### Requirement: Repeated portable installation preserves rollback identity

Portable installation SHALL compare executable bytes before rotating the
predecessor. Identical reinstall SHALL preserve both identities and MAY restore
executable permission; a fresh install SHALL create no predecessor. Admission
SHALL refuse non-regular paths and the reserved rollback name and resolve links
before cleaning `..`. Replacement SHALL keep the current program until
activation, then rotate the backup. Installation SHALL preserve shell
configuration and `PATH`.

#### Scenario: Install outside the command search path

- **GIVEN** the destination directory is absent from `PATH`
- **WHEN** portable installation succeeds
- **THEN** the result identifies the installed path and explains that `PATH`
  remains unchanged
- **AND** the operator can invoke that executable directly without changing
  shell configuration or relying on another installation.

#### Scenario: Reinstall an unchanged downloaded program

- **GIVEN** a portable executable is installed from another path
- **WHEN** the same executable bytes are installed again
- **THEN** the current program remains in place
- **AND** the predecessor retains its prior bytes or remains absent.

#### Scenario: A program path is not a regular file

- **WHEN** install or uninstall names a path that holds a named pipe or another
  non-regular file, or names the reserved rollback file
- **THEN** it SHALL refuse without reading, replacing or removing that file.

#### Scenario: A path climbs through a symbolic link

- **WHEN** an installation target climbs through `..` after a symbolic link
- **THEN** the program SHALL be placed where the operating system resolves the
  link, not where cleaning the path first would place it.

#### Scenario: The backup rotation fails after activation

- **WHEN** the candidate is activated and the replaced program cannot be moved
  to the rollback path
- **THEN** the candidate SHALL stay active
- **AND** the replaced program SHALL remain beside the rollback path and the
  error SHALL name it.

### Requirement: Program replacement has an explicit client reconciliation boundary

Update and rollback SHALL activate program bytes without silently changing
client settings or schema, then direct reconciliation through `aigw sync`.
Rollback SHALL first qualify the exact retained program against an isolated
configuration copy without credentials or client discovery. Failure SHALL
preserve both programs and operator configuration. Compatibility restoration
SHALL be explicit; release qualification SHALL use the real predecessor and
retained client state.

#### Scenario: The predecessor cannot read the current configuration

- **WHEN** the configuration staged for the retained program contains a field
  or capability unknown to that program
- **THEN** program rollback fails before replacing either program file
- **AND** the error identifies configuration compatibility rather than claiming
  that the previous program became active
- **AND** after an explicit compatible configuration restoration, rollback can
  activate the predecessor and that predecessor can export the configuration.

#### Scenario: A replacement changes the credential helper contract

- **WHEN** an operator activates another program version
- **THEN** the active program's explicit `aigw sync` SHALL reconcile its
  AIGW-owned client configuration files before the operator resumes client work
- **AND** lifecycle acceptance SHALL execute the helper those files name rather
  than infer its arguments from the new implementation.

#### Scenario: A supported release pair retains enabled clients

- **WHEN** a configured client remains enabled through upgrade, rollback and
  re-upgrade between a qualified predecessor and successor
- **THEN** each program replacement SHALL preserve the AIGW configuration bytes,
  including explicit client locations and selected models
- **AND** real-client acceptance SHALL check the exact active executable and
  complete a request through that retained integration after each transition.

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

#### Scenario: A download destination cannot be written

- **WHEN** a peer's asset downloads but the local destination cannot be created
- **THEN** the updater SHALL report the local failure as itself and SHALL NOT
  treat the peer as unavailable.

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

### Requirement: Failure recovery retains owned-resource cleanup outcomes

Credential writes, explicit client verification and coverage execution SHALL
retain their original failure when resource cleanup also fails. Cleanup SHALL
name the exact owned resource and SHALL NOT silently report success.

#### Scenario: A credential replacement fails before publication

- **WHEN** replacement cannot rename its staging file and staging removal also fails
- **THEN** the original credential SHALL remain unchanged and both failure causes
  SHALL be observable with the exact retained staging name
- **AND** once replacement commits, cleanup SHALL NOT remove a subsequently
  recreated file at the old staging name.

#### Scenario: Client verification creates additional output

- **WHEN** a client verification command writes into its working directory
- **THEN** that directory SHALL be private to the verification operation and
  reclaimed on success or failure
- **AND** cleanup failure SHALL retain the invocation error and exact workspace.

#### Scenario: Coverage measurement succeeds but route cleanup fails

- **WHEN** a coverage command cannot remove its owned temporary route
- **THEN** its exit status SHALL indicate failure and its diagnostic SHALL name
  that file without suppressing any preceding test failure.

#### Scenario: A guarded file write fails during staging

- **WHEN** writing, setting permissions or syncing an owned temporary file fails
- **THEN** the commit helper SHALL close its handle exactly once and retain any
  close failure alongside the original error
- **AND** the writer SHALL remove only its failed staging file and report any
  cleanup failure without modifying unrelated files
- **AND** after a successful rename, it SHALL relinquish the old staging name.

### Requirement: Program commands preview their effect

`aigw self install`, `aigw self update` and `aigw self uninstall` with
`--dry-run` SHALL report the program file, the version and the rollback copy
that they would write or remove. `aigw self update --dry-run` SHALL read only
public release metadata, and SHALL NOT download, verify or run an archive or
change a Keychain item. `aigw self rollback --dry-run` SHALL report the retained
program, its version and the configuration file that it would stage.

#### Scenario: An update is previewed

- **WHEN** `aigw self update --dry-run` runs while a newer release is available
- **THEN** it SHALL report the installed and the newer version
- **AND** no file, rollback copy or Keychain item SHALL change.

#### Scenario: An uninstall is previewed

- **WHEN** `aigw self uninstall --dry-run` runs
- **THEN** it SHALL report the program file and the rollback copy that it would
  remove
- **AND** both SHALL remain
- **AND** when the withdrawal would leave no client enabled, it SHALL name the
  reader folder and the owned reader pairs it would remove.

#### Scenario: A program rollback is previewed

- **WHEN** `aigw self rollback --dry-run` runs
- **THEN** it SHALL report the retained program, its version and the
  configuration file that it would stage, without running that program
- **AND** no file or Keychain item SHALL change
- **AND** when the retained path is not a regular file, the preview SHALL
  refuse and report that nothing changed.

#### Scenario: An uninstall meets a directory

- **WHEN** `aigw self uninstall` runs, with or without `--dry-run`, and its
  program path or its rollback copy's path holds a directory
- **THEN** it SHALL refuse before it withdraws any client or removes any file.

#### Scenario: The program path is a dangling symbolic link

- **WHEN** `aigw self uninstall` runs, with or without `--dry-run`, and the
  running executable, its program path, is a symbolic link that leads nowhere
- **THEN** the preview SHALL name that path among the files it removes, and the
  uninstall's JSON SHALL report `program_found` as true
- **AND** uninstalling SHALL remove the link.

#### Scenario: An uninstall without a configuration is previewed

- **WHEN** `aigw self uninstall --dry-run` runs and no configuration exists
- **THEN** it SHALL preview the withdrawal from each client file that AIGW can
  locate without the configuration, the files the program removal would change,
  and the readers it would remove
- **AND** it SHALL change no file and create no configuration.

### Requirement: The self commands are the only program lifecycle commands

AIGW's own program SHALL be installed, updated, rolled back, removed and
described only through `aigw self install`, `aigw self update`,
`aigw self rollback`, `aigw self uninstall` and `aigw self status`.
`aigw self rollback` SHALL restore only the retained program, and
`aigw config rollback` only configuration and client configuration files.

#### Scenario: An undeclared command is run

- **WHEN** an operator runs a command outside the command tree, such as
  `aigw undeclared`
- **THEN** AIGW SHALL refuse it as an unknown command before any effect.

#### Scenario: An undeclared flag on self update is used

- **WHEN** an operator runs `aigw self update --undeclared`
- **THEN** it SHALL fail as an unknown flag, because `--archive` selects a
  local archive.

#### Scenario: Program and configuration rollbacks stay apart

- **WHEN** `aigw self rollback` completes
- **THEN** `aigw.toml`, its backup and every client configuration file SHALL be
  unchanged
- **AND** after `aigw config rollback` completes, the active and retained
  programs SHALL be unchanged.

### Requirement: Official archives embed only the declared release source variables

An official build SHALL embed the public GitHub release origin and
repository as its only release source. The release source variables SHALL be
exactly `AIGW_GITHUB_RELEASE_ORIGIN` and `AIGW_GITHUB_RELEASE_REPOSITORY`; a
build or a run that sets any other `AIGW_<provider>_RELEASE_ORIGIN` or
`AIGW_<provider>_RELEASE_REPOSITORY` variable SHALL be refused wherever a
release source is resolved, and the error SHALL name the variable to unset.

#### Scenario: A build environment names an undeclared release source variable

- **WHEN** release construction runs with a release source variable other
  than the two declared ones, such as `AIGW_GITLAB_RELEASE_ORIGIN`, set
- **THEN** it SHALL refuse before building and name the variable to unset.

#### Scenario: An operator updates with an undeclared release source variable set

- **WHEN** `aigw self update` runs with such a variable set
- **THEN** it SHALL refuse before network access and name the variable to
  unset
- **AND** the embedded GitHub source SHALL remain the only release source.

#### Scenario: The declared release source is used

- **WHEN** `aigw self update` runs with `AIGW_GITHUB_RELEASE_ORIGIN` and
  `AIGW_GITHUB_RELEASE_REPOSITORY` set
- **THEN** it SHALL read that GitHub source and no other.

### Requirement: Release archive verification and extraction share one descriptor

A release archive SHALL be checksummed and its program extracted from the same
open descriptor, so a path replaced after opening is never extracted unverified.
An archive entry larger than 128 MiB or a downloaded asset larger than 1 GiB
SHALL fail the update rather than be truncated.

#### Scenario: The archive is replaced between verification and extraction

- **WHEN** another writer replaces the archive path after the updater opened it
- **THEN** the updater SHALL extract the program from the descriptor it verified
  and SHALL NOT open the path again.

#### Scenario: An archive entry exceeds its limit

- **WHEN** the expected program entry declares more than 128 MiB
- **THEN** extraction SHALL fail without producing a truncated program.

#### Scenario: A downloaded asset continues past its limit

- **WHEN** a downloaded asset continues past 1 GiB
- **THEN** the update SHALL fail instead of keeping the truncated bytes.

### Requirement: Release signature and signer have one form

A release signer file SHALL hold exactly one SSH public key among blank and
comment lines, and a detached signature SHALL be exactly one bare signature
block with no bytes after it.

#### Scenario: The signer or signature names more than one item

- **WHEN** the signer file holds two keys, or the signature file holds two
  signature blocks or trailing bytes
- **THEN** the updater SHALL reject the release before checksums, extraction or
  execution.

### Requirement: Release source failures follow confirmed evidence

A 403 response to a release request SHALL be source unavailability only when
`X-RateLimit-Remaining` is `0` or `Retry-After` is present; another 403 SHALL be
reported as itself. A preview SHALL treat a source whose public metadata
answers 401 or 403 as not publicly readable and try the next source. The
prerelease fallback SHALL run only for a confirmed 404. A source with no
published release SHALL report that no release is available.

#### Scenario: A 403 lacks rate-limit evidence

- **WHEN** a release request receives 403 without rate-limit headers
- **THEN** the updater SHALL report the 403 status and SHALL NOT treat the
  source as unavailable.

#### Scenario: A transient lookup failure meets a prerelease

- **WHEN** the latest release lookup fails with a status other than 404
- **THEN** the updater SHALL report that failure and SHALL NOT select a
  prerelease
- **AND** when no published release exists, it SHALL report that no release is
  available.

### Requirement: Release assets and artifacts report their failures

A release asset SHALL be downloaded from its API asset URL accepting
`application/octet-stream`, and an unreadable release artifact matrix file
SHALL fail with its cause.

#### Scenario: A GitHub asset is downloaded

- **WHEN** release metadata lists an asset with its API URL
- **THEN** the updater SHALL request that URL with an `application/octet-stream`
  accept header.

#### Scenario: A matrix artifact cannot be read

- **WHEN** a release artifact matrix file exists but cannot be read
- **THEN** validation SHALL fail with an error that names the artifact and its
  cause.
