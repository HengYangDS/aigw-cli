## Context

`newNativeJourney` (`tools/release/journey_test.go`) builds a journey's environment with `environmentWith`, which
removes only `AIGW_TOKEN_*` from the caller's variables, and `prepareNativeClient` (`tools/release/clients_test.go`)
removes five more names by hand. The product's own checks start each client with its adapter's rule: Claude Code's
removes the settings AIGW owns and every `CLAUDE_CODE_*` name but the user's own (`internal/adapter/claude/plan.go`),
Codex's removes a parent session's thread, sandbox and credentials (`internal/adapter/codex/client.go`), and Hermes's
removes a parent session's provider, profile and state folders (`internal/adapter/hermes/adapter_verification.go`).

Measured on 2026-12-04: the candidate acceptance of `da5e53292`, started from a Claude Code desktop session that set
66 `CLAUDE*` and `ANTHROPIC*` variables, failed `TestNativeClientJourney/claude-auxiliary-model` after 120 s with
Claude Code's screen reading "inherited CLAUDE_CODE_CHILD_SESSION marker" and "Not logged in"
(`build/verification/da5e5329…/candidate-acceptance-20261204/lifecycle.stdout`). The rerun with those variables
removed and the same Claude Code binary and supply passed the subtest in 2.34 s (`candidate-acceptance-20261204b`).

## Goals / Non-Goals

**Goals:**

- A journey starts each client as the product's check starts it, whoever runs the acceptance.
- Each client's rule has one owner, its adapter.

**Non-Goals:**

- Changing any adapter's rule or what a check removes.
- A rule for Claude Desktop, whose adapter starts no client process.

## Decisions

### D1. Each adapter exposes its rule; the journey composes the three

- **Choice:** `claude.WithoutParentSession`, `codex.WithoutParentSession` and `hermes.WithoutParentSession` each
  return the environment without the variables that the adapter's check removes; each check calls its own.
- **Alternative rejected:** listing the variables in `tools/release`. That is the copy that went stale: it held five
  names and missed every `CLAUDE_CODE_*` session marker.

### D2. The journey applies the rules before it sets its own homes

- **Choice:** `newNativeJourney` filters the caller's environment through the three rules, then sets `HOME`,
  `CODEX_HOME`, `CLAUDE_CONFIG_DIR`, `HERMES_HOME` and the rest. Hermes's rule removes `HERMES_HOME`, so the order
  keeps the journey's own home. `prepareNativeClient` keeps only `OPENAI_API_KEY` in its list.
- **Alternative rejected:** filtering in `prepareNativeClient`. It runs after the homes are set, so Hermes's rule
  would remove the journey's `HERMES_HOME`, and journeys that start no client through it would stay unfiltered.

### D3. The test checks the composition, not the names

- **Choice:** a test seeds the caller's environment with one session variable of each client and a neutral variable,
  and requires that each adapter's rule leaves the journey's environment unchanged while the neutral variable stays.
  It does not repeat any adapter's list, which the adapters' own tests pin.

## Risks / Trade-offs

- A journey that relied on an inherited `CLAUDE_CODE_*`, Codex or Hermes session variable would change; a search of
  `tools/release` found none, and CI sets none of them.
