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

- **Rests on:** the warning names the override itself (`--config 'approval_policy="never"'`). A hand reproduction on
  2026-12-04 in a home built as the check builds it warned without the override and answered without the warning
  with it. A second reproduction the same day, offline against a closed local port, showed the same for the root key
  and showed that Codex 0.174.0 refuses a legacy `profile = "<name>"` key outright, so no profile in the operator's
  file can set the policy over the override; a profile of the current form applies only with `--profile`, which the
  check does not pass (canonical checkout, `build/evidence/codex-check-approval-20261204/profile-repro/`).
  `codex exec` rejects approval requests whatever the policy says, and the check's turn runs in a read-only sandbox
  and asks for no tool that needs approval.
- **Considered:** the command-line override; rewriting `approval_policy` in the disposable copy; ignoring this one
  warning in the diagnostic reader.
- **Chosen because:** the override changes only the session the check starts and keeps the copy equal to the
  operator's configuration apart from what the check already removes. Ignoring the warning would make the reader
  keep a list of tolerated messages that changes with each Codex release.
- **Applies to:** both turns that `VerificationPlan` builds, the first and the resumed one, placed beside the other
  `-c` overrides before `resume`; Codex 0.174.0 accepts `-c` there for `exec` and for `exec resume`. The release
  tool's tool-loop journey (`tools/release/clients_codex_test.go`) builds its turn with the same plan and runs one
  shell command in the read-only sandbox, which needs no approval either.

## Risks / Trade-offs

- The real-client evidence for the warning and the fix is the two reproductions above. An unsigned lane build cannot
  read the operator's Token, which the Keychain keeps for the installed, signed aigw, so its check stopped before any
  Codex turn (canonical checkout, `build/evidence/codex-check-approval-20261204/lane-check/`). The full check of the
  operator's Codex runs on the installed 0.15.1, in the release's acceptance. CI pins Codex 0.172.0, which does not
  print the warning, so the hosted acceptance neither reproduces it nor proves the fix.
- A Codex release that renames or drops `approval_policy` would make the override inert or refused; the warning would
  then come back and the check would fail on it, as it did before this Change, not pass wrongly.
- With approval disabled the check cannot observe a turn that would have asked for approval; the check's prompt asks
  for none, so nothing it proves changes.
