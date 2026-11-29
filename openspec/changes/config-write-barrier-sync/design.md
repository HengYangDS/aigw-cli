## Context

Measured on 2026-11-29, each run in its own host ticket from a clean export of dev, with its own temporary folder (the
evidence folder `build/runtime/work/matrix-shards-20261129` of the main checkout):

| Selection matrix run                          | Wall     | 1-minute load at the end |
| --------------------------------------------- | -------- | ------------------------ |
| As is (`F_FULLFSYNC` everywhere)              | 264.07 s | about 11                 |
| Plain `fsync` everywhere                      | 90.93 s  | 17.99                    |
| `F_BARRIERFSYNC` everywhere                   | 118.66 s | 31.04                    |
| `F_BARRIERFSYNC` for `internal/platform` only | 108.26 s | 36.08                    |

A separate count on the same host completed about 240 `F_FULLFSYNC` per second whatever the parallelism, against 15,000
to 25,000 plain `fsync` and 3,000 to 4,700 `F_BARRIERFSYNC`. Sharding the matrix into three processes (251 s) and
hard-linking its test programs (259 s) changed nothing; the full flush is its bound. The two barrier runs ran under much
higher load than the others, so they are not directly comparable with them.

`man fcntl` (macOS 27.2): `F_FULLFSYNC` returns when data flushed before it is on permanent storage.
`F_BARRIERFSYNC` flushes like `fsync` and then orders the drive: what was flushed before the barrier is persisted
before any I/O that follows it, with no promise about what is persisted when the call returns; the page calls it
useful "when ordering is a concern but durability is not". Go's own darwin `Sync` falls back to `fsync` when
`F_FULLFSYNC` answers `ENOTSUP`. A probe on the same day: the barrier succeeds on a regular file, answers `EBADF` on a
pipe and `ENODEV` on `/dev/null` (where Go's `Sync` fails the same way), and a closed file fails before any call.

## Goals / Non-Goals

**Goals:**

- Configuration and client file replacements on macOS wait for order, not for the drive's cache.
- Unchanged errors: a failed flush reports what Go's `Sync` reports today.

**Non-Goals:**

- Token writes, which the `secret-storage` requirement on durable replacement governs.
- Linux, where Go's `Sync` is `fsync` already.
- A flush that differs between tests and the released program.

## Decisions

### Configuration and client files are ordered, Tokens stay durable

- **Rests on:** the table and the manual page above. `commitTemporaryFile` flushes the temporary file and renames it,
  with no folder flush after the rename, so under either flush a power loss leaves the old file or the complete new one,
  and neither makes the rename itself durable. The policy already says that two renames give "recoverable replacement,
  not power-loss atomicity". Token writes flush the file and then its folder, which is what lets AIGW prove a Token
  change durable.
- **Considered:** the barrier for every write; the barrier for configuration and client files only; plain `fsync` in
  tests through a build tag; no change.
- **Chosen because:** the repository owner chose this option on 2026-11-29. It keeps the Token guarantee, and the tests
  run the flush that the released program runs, while the measured matrix falls from 264 s to about 108 s.
- **Applies to:** `commitTemporaryFile` on darwin; every caller of the atomic writers in `internal/platform`.

### A failed barrier falls back to the flush it replaces

- **Rests on:** Go's darwin `Sync` falls back to `fsync` on `ENOTSUP` (SMB mounts); the probe above. A barrier that
  fails for any reason leaves the file no worse flushed than before the call.
- **Considered:** report the barrier's own error; fall back on `ENOTSUP` only; fall back on any failure.
- **Chosen because:** falling back on any failure reports exactly the error that the write reports today, covers a file
  system that refuses the barrier, and keeps every branch reachable by a test (a pipe fails both calls).
- **Applies to:** `orderedSync` on darwin. A file without a system descriptor, such as a test's stand-in, uses its
  `Sync`.

## Risks / Trade-offs

- **A power loss right after a command can leave the previous version of a file** → the file is whole either way, and
  the command can be run again; Token changes keep their durability proof.
- **A drive that ignores the barrier** → the same drives ignore `F_FULLFSYNC` too, as the manual page says of some
  FireWire drives; nothing gets worse than today.
