## Why

Hermes verification links the operator's committed dependency state (`facts.json`, `environments`,
`pm-runtime`, `.install.lock`) into a disposable home and keeps the home's leases private. Hermes writes
`facts.json` by replacing the file, and its collector looks for leases only in the running home, so any
dependency sync in that home makes the operator's selected and leased environments look unselected and
unleased, and Hermes deletes them through the link. `HERMES_DISABLE_LAZY_INSTALLS` stops the launch sync but
not Hermes's start-up repair, which runs when the shared checkout carries an interrupted update's marker.
On 2026-12-01 a home built the same way by a measurement script deleted the operator's environment; every
new Hermes launch then failed until it was rebuilt.

## What Changes

- **BREAKING (verification internals):** the verification home holds no link into the operator's Hermes data
  root. Hermes starts with a private named install-state folder (`HERMES_INSTALL_STATE_DIR`), the launcher
  contract Hermes documents for an interpreter its launcher prepared, so it repairs, selects, builds and
  collects nothing.
- The interpreter is a private copy of the operator's selected dependency environment (a copy-on-write clone
  where the file system offers one). The command comes from the installed launcher's
  `--print-runtime-command`, with its interpreter replaced by the copy's.
- Verification refuses before starting Hermes when the selected environment is missing or lies outside the
  install, and names the native repair; it never repairs.
- The release journey's Hermes home uses the same construction.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `client-verification`: the requirement "Hermes verification reuses installed dependency state" changes from
  borrowing the committed state to running a private copy of it under a named state folder.

## Impact

- Code: `internal/adapter/hermes` (the verification home and the verification run) and the release journey's
  Hermes fixture in `tools/release`.
- Operators: `aigw check --depth client` for Hermes takes a few more seconds for the copy; it no longer
  exercises Hermes's own start-up maintenance, which it must not run in the operator's install.
- Out of scope: changing Hermes itself. Hermes's start-up repair acting on an owning root's markers from a
  borrowing root is a Hermes defect to report upstream, with the owner's agreement before anything is posted.
