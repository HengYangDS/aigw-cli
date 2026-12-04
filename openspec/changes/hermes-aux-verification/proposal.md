## Why

When a selection has an auxiliary model, AIGW writes it into Hermes's auxiliary slots (`approval`,
`title_generation` and `compression`, each unless the user set it or AIGW withholds it). Hermes verification at the
`client` depth proves only the main chat turn, so a slot that does not work passes the check. From 2026-12-02 to
2026-12-03 the slots named DMXAPI's Haiku: six of seven measured requests took longer than approval's 30-second
timeout, from 42 to over 300 seconds, and in one compression request Hermes gave up after 300 seconds and answered
from the main model, recording the fallback in its log alone. The client-depth check makes no auxiliary request, so
it cannot see either. The owner asked on 2026-12-03 that Hermes verification also prove the auxiliary slots.

## What Changes

- At the `client` depth, after the chat probe succeeds and in the same disposable home, Hermes verification makes one
  bounded auxiliary request for each slot that AIGW writes, through Hermes's own auxiliary client and with the
  timeout that Hermes gives that task.
- A slot passes only when Hermes routes the request to the provider and model that AIGW wrote into it, without
  falling back to another route, and the answer carries the verification marker. A failure names the slot and its
  cause category and discloses no response content, Token material, raw diagnostics or private paths.
- The verification scope that `aigw check` prints for Hermes names the slots it proved.
- The native client acceptance runs the installed Hermes against its fixture provider with an auxiliary model, so a
  Hermes release that changes the auxiliary client fails there before it reaches an operator.

Not breaking: no command, flag, file format or exit code changes. A Hermes check whose auxiliary slot does not work
now fails where it passed, and each check spends one short request per written slot.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-verification`: Hermes verification proves the auxiliary slots that AIGW writes.

## Impact

`internal/adapter/hermes` (the auxiliary probe, its embedded program and the verification flow) and its tests, the
native client acceptance in `tools/release`, and the accepted `client-verification` specification.

Authority: AIGW verifies only the slots it writes; the user's slots, Hermes's configuration and the operator's
installation are unchanged, as for the chat probe. AIGW reuses Hermes's own auxiliary client and start-up rather
than calling the provider itself, because a direct request would prove the provider and not Hermes's path.

Out of scope: whether a real conversation triggers a slot (compression's threshold, the timing of title
generation), the quality of an auxiliary answer, the auxiliary models of Claude Code and Codex, the choice of
provider for the slots, and an auxiliary-task command in Hermes itself.
