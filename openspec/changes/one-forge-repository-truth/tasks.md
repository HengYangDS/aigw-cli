## 1. Change records

- [x] 1.1 Rewrite `openspec/changes/history-rebuild` proposal, design and tasks for one GitHub
      peer and the pinned ETHOS release. Done when `rg -i 'gitlab|beta\.14' openspec/changes/history-rebuild`
      finds no stale peer premise or old pin outside history, and the task 1.x conditions name the
      GitHub peer.
- [x] 1.2 Remove `release-sources` from the quality graph and update the graph tests that name
      it. Done when the gate list in `tools/ci/quality.go` and `tools/ci/main_test.go` match and
      `go test ./tools/ci/...` passes.

## 2. Tools

- [x] 2.1 Delete the unused `commands.source` from `.config/ci/pipeline.cue` and add
      `check-workflows` to the `ci` usage line. Done when `go run ./tools/ci project --check` and
      the usage tests pass.
- [x] 2.2 Make `checkWorkflows` remove its `build/verification/workflows/check-*` directory on
      success and keep it on failure. Done when the workflow tests pass and a passing run leaves
      no `build/verification/workflows/` entry.
- [x] 2.3 Record why `check-spelling` keeps its two `typos` passes: the passes cover different
      file sets and configurations, so a single merged pass would weaken one of them. Done when
      `design.md` states the rejection and the spelling and glossary tests pass unchanged.

## 3. Verification

- [ ] 3.1 Run `mise run check` on the lane head. Done when it exits 0 and this task names the
      head and the statement coverage.
- [ ] 3.2 Record one independent review and answer its findings. Done when a review covers the
      whole Change.
