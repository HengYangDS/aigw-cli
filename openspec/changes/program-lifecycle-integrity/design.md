# Design

## Context

Item T5 of the 2026-12-17 repository review plan covers the self-managed program lifecycle: `internal/program`,
`internal/program/artifact`, `internal/cli/self` and the configuration-lock wiring in `internal/cli/app.go`.

### Survey

`tool-survey "program lifecycle integrity"` ran in this lane; no installed Skill, CLI or library owns archive
verification, atomic replacement or portable path admission in this repository. Every change lands at an existing
owner named below.

## Goals / Non-Goals

**Goals:**

- A release archive is verified and extracted from one descriptor, and every size limit is an error when exceeded.
- Replacement never removes the active program before activation and never loses the predecessor on a failed backup
  rotation.
- Portable path admission and ownership agree with how the file is finally touched.
- Self commands enforce the configuration lock and the configuration-path guard.

**Non-Goals:**

- Changing the archive layout, the rollback file name or the Homebrew ownership rule.
- Adding commands or flags.

## Decisions

### One descriptor verifies and extracts

Semantic owners: `internal/program/artifact/checksum.go` (`expectedChecksum`, `verifyArchiveDigest`),
`archive.go` (`extractBinaryFromReader`, `maxProgramSize`), `identity.go` (`ReadProgram`, `openArchiveFile`).

`ReadProgram` opens the archive once through `openArchiveFile`, hashes that descriptor, seeks to the start and
extracts the program from the same descriptor. A tar entry larger than 128 MiB, or a read that returns more bytes
than the limit, is an error instead of a truncated program.

### Replacement stages beside the target and rotates the backup after activation

Semantic owner: `internal/program/install.go` (`commitProgramReplacement`, `replacePortableBinary`).

The current program is linked to `<previous>.replaced` beside the rollback copy; the candidate is renamed into
place; only then is the staged copy renamed to the rollback path. A failed activation removes the staged link and
keeps the current program. A failed backup rotation keeps the replaced program at `<previous>.replaced` and the
error names that path, so the predecessor is not lost.

### Admission resolves links before cleaning and refuses non-regular files

Semantic owner: `internal/program/portable.go` (`admittedPath`, `resolveParentKeepingTraversal`, `admitUninstall`,
`planInstall`) and `ownership.go` (`RequirePortableOwnership`, `checkHomebrewAncestors`).

A path without `..` is cleaned as given. A path with `..` is made absolute without cleaning and resolved through
`filepath.EvalSymlinks`, with a parent resolver that keeps traversal order, so `link/..` follows the link. Install
and uninstall refuse a non-regular target or source (FIFO, device, socket), and the reserved rollback name is never
a target. Ownership checks both the entry path with only its parent resolved and the fully resolved destination,
and compares `Cellar` and `Caskroom` without case.

### Self commands take the lock and guard the configuration path

Semantic owners: `internal/cli/app.go` (`requiresConfigurationLock`), `internal/cli/self/install.go`,
`internal/cli/self/uninstall.go`, `rollback.go`, `status.go`.

`self install` (without `--dry-run`) joins the configuration-lock list. `self uninstall` refuses an empty `--path`
and a target or rollback copy that resolves to the active configuration file. The rollback preview stats the
retained path and refuses a non-regular file. `self status` adds a `Bytes` row for the program and the rollback
copy.

### Release signature form and failure classification

Semantic owners: `internal/program/artifact/signature.go` (`parseReleasePublicKey`, `unarmorExact`,
`readSignedManifest`), `internal/program/github.go`, `update.go` (`httpFailure`, `isRateLimited`, `downloadAsset`,
`downloadPeerAssets`), `preview.go` (`errNoRelease`), `matrix.go`.

The signer file holds exactly one key among blank and comment lines. A signature is exactly one bare block with no
second `-----BEGIN` and no trailing bytes. A 403 is unavailable only with `X-RateLimit-Remaining: 0` or
`Retry-After`; other 403 responses are reported as themselves. The prerelease fallback runs only for a confirmed
404 (HTTP status or the CLI's `HTTP 404`). Asset downloads prefer the API `url` with `Accept: application/octet-stream`.
A missing published release returns `errNoRelease`. A matrix artifact read error other than absence is wrapped.

## Risks / Trade-offs

- Resolving a path with `..` returns the resolved spelling (for example `/private/var` for `/var` on macOS). Plan
  paths for such inputs show the resolved spelling; paths without `..` keep the operator's spelling.
- A failed backup rotation leaves `<previous>.replaced` on disk; the error names it and the next replacement uses
  the same path.
- The archive and download limits are fixed constants; a future larger artifact needs a deliberate edit.
- Replacement links the current program beside the target before activation, so a filesystem without hard links
  cannot replace the program.
