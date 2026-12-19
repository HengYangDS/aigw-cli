# Self-Managed Program Lifecycle Integrity

## Why

The program lifecycle verifies and extracts a release archive through two separate opens of the same path, so a
file replaced between verification and extraction is installed unverified; the archive read silently truncates at
its size limit, and an update download truncates past 1 GiB. Replacement moves the active program away before the
candidate is verified and overwrites the only rollback copy, so a failed backup rotation loses the predecessor.
Ownership and path admission resolve links and case differently from how the file is finally touched, a named pipe
at `--path` is accepted, and `self install` and `self uninstall --path` admit targets without the configuration
lock or the active configuration-path guard. Release signature parsing accepts more than one key or signature
block, and a 403 that is not a rate limit or a transient failure can be misreported or trigger a prerelease
fallback.

## What Changes

- One open descriptor verifies the archive checksum and extracts the program; a release archive entry over 128 MiB
  and a downloaded asset over 1 GiB are errors, and a local destination failure is not reported as a release source
  being unavailable.
- Replacement stages the current program beside the rollback copy, activates the candidate, and only then rotates
  the backup; a failed rotation keeps the replaced program and names it.
- Portable path admission refuses non-regular files and the reserved rollback name, resolves symbolic links before
  cleaning a path that climbs through `..`, and ownership compares case-folded layout names and checks the entry
  path with its parent resolved as well as the fully resolved destination.
- `self install` takes the configuration lock; `self uninstall` refuses an empty `--path` and the active
  configuration path; the rollback preview refuses a non-regular retained program; `self status` reports byte
  sizes.
- Release signatures require exactly one SSH public key (comments and blank lines allowed) and exactly one bare
  signature block. A 403 is source unavailability only when rate-limit headers confirm it, the prerelease fallback
  runs only on a confirmed 404, asset downloads prefer the API asset URL with `application/octet-stream`, a source
  with no published release reports a no-release error, and an unreadable matrix artifact is an error.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `program-lifecycle`: portable admission, replacement staging and backup rotation, single-descriptor archive
  verification and extraction, size limits, signature form, release-source failure classification, preview and
  uninstall guards, and status byte sizes.
- `command-line`: `self install` takes the configuration lock, and `self uninstall` refuses an empty `--path` or
  the active configuration path.

## Impact

Users see stricter, earlier refusals for non-regular program paths, reserved rollback names, oversized archives and
downloads, multiple release keys or signature blocks, and uninstall targets that name the configuration. A failed
backup rotation no longer deletes the replaced program. `self status` adds a `Bytes` field per program file. No
configuration format, command, flag or client file changes.

## Authority and Non-Goals

The owner's standing instruction of 2026-12-18 to continue the repository review plan (`plan.md`, item T5)
authorizes the change. Non-goals: changing the release artifact format, the Homebrew ownership rule, the
configuration format, or the set of lifecycle commands and flags.
