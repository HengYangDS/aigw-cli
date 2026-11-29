## Why

On macOS, Go's `os.File.Sync` issues `F_FULLFSYNC`, which asks the drive to write its whole cache to permanent storage.
On the development host about 240 complete per second across all processes (measured 2026-11-29). Every file that
AIGW replaces through `internal/platform` pays one: its configuration, each client projection with its sidecars,
rollback copies, the staged program of an update and the credential helper program. A replacement writes a temporary
file, flushes it and renames it over the target; it needs the flushed bytes to reach the disk before the rename, not to
be on the disk when the flush returns. The selection matrix, 176 parallel units, took 264 s as it is and 108 s when only
these writes used a write barrier.

## What Changes

- On macOS, a replacement through `internal/platform` flushes its temporary file with `F_BARRIERFSYNC`: the bytes reach
  the disk before the rename that follows, without waiting for the drive's cache. Where the descriptor or its file
  system refuses the barrier before any I/O, the flush runs as before; any other failure is reported as the flush's
  failure, without a retry.
- Token writes in `internal/secret` keep `F_FULLFSYNC`; Linux keeps `fsync`.
- The change and release policy calls the update's staging and the projection work ordered, not durable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No requirement promises that a configuration or client file is on permanent storage when a command returns;
the one durability requirement, "Durable replacement or deletion fails" of `secret-storage`, governs Tokens, which keep
the full flush. This Change declares `skip_specs: true`.

## Impact

`internal/platform` (`files.go` and a flush for each platform, with tests), `docs/governance/change-and-release-policy.md`
and `CHANGELOG.md`.

- **Authority boundary:** the write path stays the one owner of how AIGW replaces a file; Token storage keeps its own.
- **Non-goals:** Token writes; any change on Linux; a test-only flush.
