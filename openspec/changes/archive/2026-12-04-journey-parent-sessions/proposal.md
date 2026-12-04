## Why

The native client journey of `tools/release` builds each journey's environment from the caller's and removes only
`AIGW_TOKEN_*` variables, so a client it starts inherits the variables through which a parent agent session
configures its own client. On 2026-12-04 the 0.15.1 candidate acceptance, started from a Claude Code session in the
desktop app, failed `claude-auxiliary-model`: Claude Code reported an inherited session marker and "Not logged in"
and sent no request; the same binary and client supply passed once the session's variables were removed. Each client
adapter already owns this rule for its own check, and the journey keeps a partial hand-written copy of it instead.

## What Changes

- The Claude Code, Codex and Hermes adapters expose their parent-session rules unchanged, and each adapter's own
  check uses the exposed rule.
- The native journey starts every environment without the variables that these three rules remove and without
  `OPENAI_API_KEY`, which `aigw check` reports as a credential that competes with AIGW's Token; its client
  preparation no longer lists any name.

Out of scope: what the product's checks remove (unchanged), CI (whose runners set none of these variables), and
Claude Desktop, whose adapter starts no client process.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The adapters' rules and the checks that use them do not change, and nothing reaches an operator; only the
release acceptance's own test environment changes. The Change declares `skip_specs: true`.

## Impact

`internal/adapter/claude`, `internal/adapter/codex` and `internal/adapter/hermes` each gain one exported function;
`tools/release` uses them when it builds a journey's environment. An acceptance started from inside an agent session
behaves as one started from a clean shell. No changelog entry, since no operator-visible behavior changes.
