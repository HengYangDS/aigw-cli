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

- A journey starts each client without any variable that the client's check removes, whoever runs the acceptance.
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

- **Choice:** `nativeJourneyEnvironment`, which `newNativeJourney` calls with the caller's environment, filters it
  through the three rules, removes `OPENAI_API_KEY` (D3), then sets `HOME`, `CODEX_HOME`, `CLAUDE_CONFIG_DIR`,
  `HERMES_HOME` and the rest. Hermes's rule removes `HERMES_HOME`, so the order keeps the journey's own home.
  `prepareNativeClient` keeps no list.
- **Alternative rejected:** filtering in `prepareNativeClient`. It runs after the homes are set, so Hermes's rule
  would remove the journey's `HERMES_HOME`, and journeys that start no client through it would stay unfiltered.

### D3. The journey names `OPENAI_API_KEY` itself

- **Choice:** `aigw check` reports `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` and `OPENAI_API_KEY` as credentials
  that compete with AIGW's Token (`conflictingVariables` in `internal/cli/check`). Claude's rule removes the first two;
  the journey removes the third where it applies the rules, so a journey that runs `aigw check` without preparing a
  client (`lifecycle_test.go`, `published_predecessor_test.go`) no longer fails when the operator's shell sets it.
- **Alternative rejected:** importing the check's list. The architecture policy keeps repository tools above the
  command tree (`layer_floors."tools"`), and moving the list below it would be a product change that no product
  behavior needs.

### D4. The test checks the composition, not the names

- **Choice:** a test calls `nativeJourneyEnvironment` with one session variable of each client, a caller's
  `HERMES_HOME` and `OPENAI_API_KEY`, and a neutral variable. For each adapter's rule it first requires that the rule
  removes one of them, then that nothing the rule removes reaches the journey's environment; the journey's own
  `HERMES_HOME` and the neutral variable stay and `OPENAI_API_KEY` leaves. It repeats no adapter's list, which the
  adapters' own tests pin. Without the Codex rule, without the `OPENAI_API_KEY` removal, or with the rules applied
  after the homes, the test fails.

## Risks / Trade-offs

- Claude's rule now leaves out of every journey, not only those that prepare a client, the names that AIGW's settings
  file owns (`ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_BASE_URL`, `ANTHROPIC_MODEL`), the
  `ANTHROPIC_DEFAULT_*` and `ANTHROPIC_SMALL_FAST_MODEL` model names, `CLAUDE_AGENT_SDK_*`, `CLAUDECODE`,
  `CLAUDE_EFFORT`, `CLAUDE_PID` and every `CLAUDE_CODE_*` name but the user's own. A journey that relied on one of
  these, or on an inherited Codex or Hermes session variable, would change; a search of `tools/release` found none,
  and CI sets none of them.
- If `aigw check` comes to report another competing variable, the journey does not follow until it names it too.
