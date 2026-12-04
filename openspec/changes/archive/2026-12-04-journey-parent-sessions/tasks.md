## 1. Adapter rules

- [x] 1.1 Expose the parent-session rules of the Claude Code, Codex and Hermes adapters unchanged as
      `WithoutParentSession`, and call each from its adapter's own check. Done when
      `go test ./internal/adapter/claude/... ./internal/adapter/codex/... ./internal/adapter/hermes/...` passes.

## 2. The native journey

- [x] 2.1 Build each journey's environment through the three rules and without `OPENAI_API_KEY` before the journey
      sets its homes, and drop the client preparation's list. Done when a test shows that nothing a rule removes
      reaches the journey's environment while the journey's homes and a neutral variable stay, and
      `go test ./tools/release -run 'JourneyEnvironment'` passes.
- [x] 2.2 Run `accept-native --diagnostic-client claude` on the 0.15.1 bundle from inside a Claude Code session, with
      its variables in place. Done when `claude-auxiliary-model` passes (2.04 s at `55f634e68` with 66 inherited
      variables; `build/verification/55f634e6…/diagnostic-claude-20261204`).

## 3. Local gates and review

- [x] 3.1 Run the lane's commit gates on each commit. Done when they pass.
- [x] 3.2 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change.
