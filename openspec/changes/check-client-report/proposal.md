## Why

On 2026-12-04 two of five Hermes checks at the `client` depth failed without an error from Hermes or the provider:
once on the compression slot, once on the main model, each reporting that the answer lacked AIGW's marker. Neither
failure kept what Hermes answered, so their cause is unknown. `aigw check` already has the channel for this: with
`--verbose` its text and its JSON (`failure.client_report`) show a failed session's own lines, bounded and without
the session's Token. Only the warnings that Codex and Claude Code print fill it. Every Hermes failure returns a plain
message, the auxiliary slot's probe prints no answer at all, and the missing-marker failures of Claude Code and Codex
keep nothing either.

## What Changes

- A session that the client completed but AIGW does not accept keeps the client's output as its report, through one
  constructor shared by the clients' verifications: an answer without the marker (Claude Code, Codex, Hermes), and
  each judgement of a Hermes auxiliary slot after its probe ran (a fallback, an exception, another route, a missing
  marker, a native warning, no report).
- Hermes's own warnings on standard error take the explanation that Codex's and Claude Code's already take, with its
  report and its remedy for a deprecated key or missing model metadata.
- The auxiliary slot's probe also prints the start of the answer and the exception's text, for the report only.
- AIGW's messages keep carrying none of the client's sentences. The `--verbose` rule, the four-line and 300-character
  bounds, the redaction and the condition that AIGW holds the session's credential are unchanged, and so is every
  verdict: each failure still fails at the same point, at the `client` depth.

Not breaking: no command, flag, field or exit code changes. A failure that showed no client lines may now show them
with `--verbose`, and its Fix then says to run the same check with `--verbose` when it ran without it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-selection`: the requirement that runs the client privately names Hermes among the clients whose warnings are
  explained and reported, and adds the case of a completed session that AIGW does not accept.

## Impact

`internal/adapter/verification` (the shared constructor), the verifications of `internal/adapter/claude`,
`internal/adapter/codex` and `internal/adapter/hermes` with their tests, the accepted `model-selection`
specification, the terminal experience page and the changelog.

Out of scope: request failures, where the client process itself failed (they keep their fixed summaries and the
external credential policy); whether `--json` should carry the report without `--verbose`; and the cause of the
Hermes misses, which this Change makes visible and does not settle.
