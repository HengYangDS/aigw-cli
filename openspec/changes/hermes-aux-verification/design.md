## Context

Hermes verification runs one one-shot chat turn in a disposable home that holds the configuration AIGW would leave
(`verifyIsolated` in `internal/adapter/hermes`). The chat turn uses the main model only. The auxiliary slots that the
same configuration names are used by Hermes's smart approval, title generation and context compression, none of
which a one-shot turn reaches.

Hermes v0.23.5, the release floor of this verification, has no command that runs an auxiliary task: `doctor --live`
probes tools, `approvals test` never calls the model, a one-shot chat skips title generation
(`agent/turn_context.py`, line 225), the classic chat does not wait for its title thread before it exits, and the
gateway's `llm.oneshot` RPC needs a WebSocket client and returns only the answer text. Its auxiliary client,
`agent.auxiliary_client.call_llm`, takes a `route_info` mapping in which it records the provider and model that
served the request and, when a fallback answered, the failed model and a `fallback_label`
(`_ladder_provider_fallback`, lines 7667 to 7760). Two measurements rest the design on that client: on 2026-12-02 a
direct `call_llm(task="compression")` from a verification home reached the slot's route and answered, and on
2026-12-03 a compression request that exceeded Hermes's timeout fell back to the main model, with the fallback in the
log alone.

## Goals / Non-Goals

Goal: a Hermes check at the `client` depth fails when a slot that AIGW writes does not answer on the route AIGW wrote
into it, as Hermes would call it. Non-goals: proving that a conversation triggers a slot, judging the answer's
quality, and the slots of other clients; see the proposal.

## Decisions

### D1. The probe goes through Hermes's own auxiliary client

Each probe imports Hermes's start-up module and calls `call_llm(task=<task>, route_info=..., ...)` on the home's
interpreter. The cases considered:

| Way to reach the slot                         | Proves Hermes's routing | Reports the route | Rejected because                                                            |
| --------------------------------------------- | ----------------------- | ----------------- | --------------------------------------------------------------------------- |
| `call_llm` in the verification home           | yes                     | yes               | chosen                                                                      |
| Gateway `llm.oneshot` RPC                     | yes                     | no                | needs a WebSocket client; cannot see a fallback                             |
| A chat turn that triggers title generation    | yes                     | no                | one-shot skips it; a classic chat exits first; the slot is often the user's |
| Reading the slot back through `hermes config` | no                      | no                | proves the file, not the request                                            |
| AIGW calling the provider itself              | no                      | no                | proves the provider, not Hermes's path                                      |

`call_llm` and `route_info` are internal to Hermes, not a published contract. The coupling fails closed: a probe that
cannot import them, or prints no report, fails its slot. The native client acceptance runs the probe on the pinned
Hermes against the fixture provider (D6), so a Hermes update that changes them fails there first.

### D2. One process per slot, with its input in the environment

The probe program is a constant in the package and runs as `<home interpreter> -I -c <program>`, the form of
Hermes's own launcher command, in the home's environment. It is not a tracked Python file: the repository's carrier
policy gives every tracked carrier a declared responsibility and measured gate coverage, and no gate checks Python
source. Its input, the checkout and the task, travels in the
environment variable `AIGW_HERMES_AUXILIARY_PROBE`, because Hermes's start-up reads the process arguments as a Hermes
command and may re-execute the process to finish an update; the environment survives that, standard input does not.
The program pops the variables the launcher pops, puts the checkout first on the module path, and imports
`hermes_bootstrap`, as every Hermes entry point does. The chat probe has already started Hermes the same way in the
same home, so the guarantees of the requirement on installed dependency state hold for the probe too.

One process serves one slot: importing the auxiliary client took 0.14 and 0.16 seconds on the operator's selected
environment (2026-12-04, without Hermes's start-up module), so a process per slot costs little and gives each slot
its own bound and an unambiguous failure.

### D3. Hermes's own timeout inside AIGW's bound

The probe passes no timeout, so Hermes applies the one a real call gets: `auxiliary.<task>.timeout` or 30 seconds,
and at least 300 seconds for compression (`_effective_aux_timeout`, line 6159). A slow route then fails or falls back
as it would for approval. AIGW bounds each probe process by `clientverification.ProtocolTimeout`, one minute, as it
bounds the chat. A compression route slower than that fails verification although Hermes would still wait; the
error names the bound, so the operator can tell the two apart.

### D4. The report and its order of judgement

The program prints one JSON line: the provider and model that `route_info` recorded, whether a fallback answered,
the reason that Hermes recorded before the colon of its failure text, whether the answer carries `AIGW_AUX_OK`, and
the class name of an exception. It prints no answer, error text or credential. AIGW judges in this order, and the
first that holds decides: no report, a fallback, an exception that Hermes raised before it recorded a route, a route
other than the one AIGW wrote, an exception, a missing marker, an explicit native warning on standard error. The
report is the last line that parses as one, so a line that Hermes prints at start-up or shutdown does not hide it. A
reason or class name enters the error only when it matches a short word pattern; anything else is left out.

### D5. Only the slots that AIGW writes

The slots come from the plan's auxiliary status (`Written`), and the route of each from the verification
configuration as Hermes reads it. A slot that the user set or that AIGW withholds is not probed, and the scope names
only the slots proved; with none, it says so as before.

### D6. The request has smart approval's shape, and the acceptance covers it

The request is a system and a user message asking for `AIGW_AUX_OK`, at temperature 0, with 16 output tokens and the
reasoning setting of Hermes's smart approval (`tools/approval_smart.py`, lines 154 to 202): thinking off unless the
operator set reasoning for the task. Hermes then shapes the wire request as it shapes approval's. A run of the probe
against the installed Hermes v0.23.5 with a local fixture provider on 2026-12-04 measured that shape for an
`anthropic_messages` entry that AIGW writes: Hermes streamed the request and sent `max_tokens` 128000, its default
for the model, because it forwards a caller's `max_tokens` only to the routes that `_forwards_max_tokens` names
(line 6357), which a named `aigw-` entry is not. In the same run, a route that answered after the slot's timeout was
retried twice and then answered from the main model, and the probe reported the fallback with Hermes's reason,
`request timed out`.

The native client acceptance declares an auxiliary model and runs the client-depth check of the installed Hermes
against its fixture provider, which answers the auxiliary model's requests with the marker and records them; it
requires one request per written slot on the auxiliary model.

## Risks / Trade-offs

- Coupling to Hermes internals (D1): accepted for a check that no published interface can make; it fails closed and
  the acceptance catches a change on Hermes updates.
- Time: each written slot adds one request, bounded by its timeout and AIGW's minute; on UCloud the measured Haiku
  requests answered in 0.9 to 16 seconds (2026-12-03).
- Spend: one request per slot and check, of fewer than 100 input tokens (the 2026-12-02 request, with a longer
  prompt, used 92) and an answer of one marker (13 output tokens on 2026-12-02). Hermes does not cap the output of an
  `aigw-` entry's request (D6), so a model that ignores the instruction could write more; smart approval's own
  requests carry the same exposure.
- A route that answers slowly is retried before Hermes falls back (D6): with a 3-second approval timeout the probe
  reported the fallback after 14 seconds. A slot whose timeout is near AIGW's minute can therefore reach AIGW's bound
  before Hermes falls back, and the error then names the bound rather than the fallback.
- A Hermes warning on standard error fails a slot that answered, as the requirement on native warning symbols
  requires of every probe.
