# Tasks

## 1. A Token stays while a client file may still read it

- [x] 1.1 In `internal/app/synchronization/setup.go` and `selection.go`, make each deferred Token rollback keep the
      Token of each provider that the configuration after the failure names, when the failure wraps
      `adapter.ErrProjectionRollbackFailed`, through `secret.ReplaceKeeping`, and join a `platform.KeptError` naming
      the kept providers that `internal/terminal` states in the impact. Done when a test drives `Setup` and
      `selectModel` through a client adapter whose own undo fails and finds the Token kept with the note, removed when
      the restored configuration lacks the provider or the client file was restored, a two-provider setup keeping
      only the configured provider's Token or, when the configuration was not restored, both under a plural note, no
      note on a selection that stored no Token, and `internal/secret` shows `ReplaceKeeping` keeping the backend
      choice of a kept Token.

## 2. The check leaves custom headers out

- [x] 2.1 Remove `ANTHROPIC_CUSTOM_HEADERS` in `claude.WithoutParentSession` and say why in its comment, and name
      the variable, never its value, in a failed session whose caller set it. Done when
      `internal/adapter/claude/plan_test.go` lists the variable among those the plan drops, a failed `verifyRuntime`
      with the variable set names it, and the package tests pass.

## 3. The credential command refuses a terminal

- [x] 3.1 Add `OutputTerminal` to `invocation.Context`, filled from standard output at the composition root, and
      refuse in `aigw credential` before any read when it is set, naming `aigw check <client> --depth local`. Done when
      a test in `internal/cli/credential` with `OutputTerminal` set gets the refusal, an empty output buffer and no
      configuration or Token read (a store that fails to load), the existing helper tests still pass with it unset, a
      test through `Execute` shows the App's own `OutputTerminal` reaching the command, and a test of `run` refuses
      on a pseudo-terminal and not on a buffer.

## 4. Verification

- [x] 4.1 Run `mise exec --locked -- go run ./tools/ci fast` and the touched packages' tests. Done when both exit
      zero. Green before the first commit: `fast`, and `internal/app/synchronization`, `internal/adapter/claude`,
      `internal/cli`, `internal/cli/check`, `internal/cli/credential` and `internal/cli/invocation`.
- [x] 4.2 Run `mise run check` at the branch head. Done when it exits zero with coverage at or above the floor. rc0 on
      `c0f1e5e3e`; statement coverage 95.32% (22756/23874) against the 95.00% floor.

## Workflow follow-up

- Independent review of the whole range, then archive, full proof, land, closeout, propose, PR, publish and retire.
