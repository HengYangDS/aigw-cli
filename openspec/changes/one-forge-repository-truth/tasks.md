## 1. Change records

- [x] 1.1 Rewrite `openspec/changes/history-rebuild` proposal, design and tasks for one GitHub
      peer and the pinned ETHOS release. Done when `rg -i 'gitlab|beta\.14' openspec/changes/history-rebuild`
      finds no stale peer premise or old pin outside history, and the task 1.x conditions name the
      GitHub peer.
- [x] 1.2 Remove `release-sources` from the quality graph and update the graph tests that name
      it. Done when the gate list in `tools/ci/quality.go` and `tools/ci/main_test.go` match and
      `go test ./tools/ci/...` passes.

## 2. Tools

- [x] 2.1 Delete the unused `commands.source` from `.config/ci/pipeline.cue`, rewrite its
      two-Forge comments for the declared peer, and build the `ci` usage line from one command
      list. Done when `go run ./tools/ci project --check` passes and a test asserts the usage
      line lists every command and every command dispatches.
- [x] 2.2 Make `checkWorkflows` remove its `build/verification/workflows/check-*` directory and
      its empty parent on success, and keep them on failure. Done when the workflow tests pass
      and a passing run leaves no `build/verification/workflows/` directory.
- [x] 2.3 Record why `check-spelling` keeps its two `typos` passes: the passes cover different
      file sets and configurations, so a single merged pass would weaken one of them. Done when
      `design.md` states the rejection and the spelling and glossary tests pass unchanged.

## 3. Verification

- [x] 3.1 Run `mise run check` on the lane head. Done when it exits 0 and this task names the
      head and the statement coverage.
      Evidence: `mise run check` on head `4239ae78d` exited 0 (ticket `check-oneforge2`, queued
      2026-12-20T08:56:33Z, admitted 08:57:24Z, released 09:14:30Z); statement coverage 95.14%
      (24357/25602 statements, required > 95.00%).
- [x] 3.2 Record one independent review and answer its findings. Done when a review covers the
      whole Change.
      Evidence: fresh subagent review of `52e101bba..4239ae78d`; its five findings (proposal/design
      spelling contradiction, two-Forge pipeline comments, usage line neither generated nor
      tested, empty parent directory not asserted gone, history-rebuild review date) are
      answered in `4239ae78d` and `44b128bf8`, and it confirmed the answers with no blocking
      issue. Receipt `oneforge` is written on this head.
