## Why

Codex 0.174.0 prints a warning when `codex exec` runs with an approval policy that asks a person: `codex exec` is
non-interactive and rejects every approval request it receives. AIGW's Codex check at the `client` depth runs
`codex exec` on a copy of the operator's configuration, and that configuration may set such a policy as its own
interactive choice; the owner's sets `approval_policy = "on-request"`. The check counts every native-client warning
as a failure, so since the owner's Codex moved to 0.174.0 on 2026-12-04 the check fails Codex although the turn
answers. Reproduced the same day in a throwaway home built as the check builds it: as configured, Codex answers and
warns; with `-c approval_policy="never"` it answers without the warning, the override that Codex's warning names.

## What Changes

- The check's Codex turns, the first and the resumed one, run with `approval_policy="never"` on the command line,
  beside the overrides that the check already passes. No configuration file changes.
- A test pins the override on both turns, as it pins the memory override.

Not breaking: no command, flag, file format or exit code changes. A check that failed on this warning passes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-verification`: the Codex check's turns never wait for approval.

## Impact

`internal/adapter/codex` (the verification plan) and its tests, and the accepted `client-verification`
specification.

Authority: the override applies to the check's own disposable session only. The operator's `approval_policy`, every
other setting of the operator's configuration and the operator's Codex sessions are unchanged, and AIGW writes no
approval setting into any client file.

Out of scope: other Codex warnings, the Codex version that CI pins, and Codex probes that do not run a turn.
