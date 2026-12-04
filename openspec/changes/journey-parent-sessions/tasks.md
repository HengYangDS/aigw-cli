## 1. Adapter rules

- [x] 1.1 Expose the parent-session rules of the Claude Code, Codex and Hermes adapters unchanged as
      `WithoutParentSession`, and call each from its adapter's own check. Done when
      `go test ./internal/adapter/claude/... ./internal/adapter/codex/... ./internal/adapter/hermes/...` passes.

## 2. The native journey

- [x] 2.1 Build each journey's environment through the three rules before the journey sets its homes, and drop the
      names they cover from the client preparation's list. Done when a test shows that no rule changes the journey's
      environment while a neutral variable stays, and `go test ./tools/release -run 'TestJourneyEnvironment'` passes.
- [ ] 2.2 Run `accept-native --diagnostic-client claude` on the 0.15.1 bundle from inside a Claude Code session, with
      its variables in place. Done when `claude-auxiliary-model` passes.

## 3. Local gates and review

- [ ] 3.1 Run the lane's commit gates on each commit. Done when they pass.
- [ ] 3.2 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change.
