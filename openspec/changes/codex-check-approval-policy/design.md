## Context

The Codex check at the `client` depth runs `codex exec` in a disposable Codex home whose configuration is a copy of
the operator's, so that the check proves the configuration AIGW wrote (`internal/adapter/codex/client.go`,
`VerificationPlan`). It already passes overrides that keep the session to the checked model, such as
`features.memories=false`, and it fails on any native-client warning or error. Codex 0.174.0, installed on the
owner's machine on 2026-12-04, warns at the start of `codex exec` when the configuration's approval policy asks a
person; the owner's configuration sets `approval_policy = "on-request"` for interactive use.

## Goals / Non-Goals

**Goals:**

- The check's Codex turns pass on a configuration whose approval policy asks a person, without hiding any other
  warning.

**Non-Goals:**

- Changing what the check proves, the operator's configuration, or how AIGW reads native diagnostics.

## Decisions

### D1. The check's turns disable approval on the command line

- **Rests on:** the warning names the override itself (`--config 'approval_policy="never"'`); a hand reproduction on
  2026-12-04 in a home built as the check builds it answered without the warning with that override and with it
  otherwise; `codex exec` rejects approval requests whatever the policy says, and the check's turn runs in a
  read-only sandbox and asks for no tool that needs approval.
- **Considered:** the command-line override; rewriting `approval_policy` in the disposable copy; ignoring this one
  warning in the diagnostic reader.
- **Chosen because:** the override changes only the session the check starts and keeps the copy equal to the
  operator's configuration apart from what the check already removes. Ignoring the warning would make the reader
  keep a list of tolerated messages that changes with each Codex release.
- **Applies to:** both turns that `VerificationPlan` builds, the first and the resumed one, placed beside the other
  `-c` overrides before `resume`.

## Risks / Trade-offs

- A Codex release that renames `approval_policy` would refuse the override under `--strict-config` and the check
  would fail with Codex's own message; the hosted real-client acceptance runs the CI-pinned Codex on each release.
- With approval disabled the check cannot observe a turn that would have asked for approval; the check's prompt asks
  for none, so nothing it proves changes.
