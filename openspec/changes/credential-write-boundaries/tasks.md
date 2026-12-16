# Tasks

## 1. A Token stays while a client file still reads it

- [x] 1.1 In `internal/app/synchronization/setup.go` and `selection.go`, make each deferred Token rollback keep the
      Token when the failure wraps `adapter.ErrProjectionRollbackFailed`, and join a recognizable note that it was
      kept. Done when a test drives `Setup` and `selectModel` through a client adapter whose own rollback fails and
      finds the Token still stored, the error carrying the note and not "credentials were rolled back", and an
      existing test of an ordinary failure still finds the Token removed.

## 2. The check leaves custom headers out

- [x] 2.1 Remove `ANTHROPIC_CUSTOM_HEADERS` in `claude.WithoutParentSession` and say why in its comment. Done when
      `internal/adapter/claude/plan_test.go` lists the variable among those the plan drops, and the package tests
      pass.
- [x] 2.2 Add the variable to `conflictingVariables` in `internal/cli/check/local.go` and widen the message to a
      variable sent beside the Token. Done when `local_test.go` reports the variable by name with an empty value
      ignored, and `check_test.go`'s expected problem text matches the new wording.

## 3. The credential command refuses a terminal

- [x] 3.1 Add `OutputTerminal` to `invocation.Context`, filled from standard output at the composition root, and
      refuse in `aigw credential` before any read when it is set, naming `aigw check <client> --depth local`. Done when
      a test in `internal/cli/credential` with `OutputTerminal` set gets the refusal, an empty output buffer and no
      configuration or Token read, and the existing helper tests still pass with it unset.

## 4. Verification

- [x] 4.1 Run `mise exec --locked -- go run ./tools/ci fast` and the touched packages' tests. Done when both exit
      zero. Green before the first commit: `fast`, and `internal/app/synchronization`, `internal/adapter/claude`,
      `internal/cli`, `internal/cli/check`, `internal/cli/credential` and `internal/cli/invocation`.
- [ ] 4.2 Run `mise run check` at the branch head. Done when it exits zero with coverage at or above the floor.

## Workflow follow-up

- Independent review of the whole range, then archive, full proof, land, closeout, propose, PR, publish and retire.
