## 1. Specification

- [x] 1.1 Write the `model-selection` delta that requires the Codex check's turns to run with approval disabled.
      Done when `openspec validate codex-check-approval-policy --strict` passes.

## 2. The verification plan

- [x] 2.1 Pass `approval_policy="never"` as a `-c` override on both turns that `VerificationPlan` builds. Done when a
      test pins the override before `--model` on the first and the resumed turn and
      `go test ./internal/adapter/codex/...` passes.
- [x] 2.2 Record the change under Unreleased in `CHANGELOG.md`. Done when the entry is there and
      `go run ./tools/release validate-changelog` passes.

## 3. Local gates and review

- [x] 3.1 Run the lane's commit gates and `mise run check` on the lane head. Done when both pass. Passed on
      `69a49cfc0` (2026-12-04 18:38, statement coverage 95.73%).
- [x] 3.2 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change. Approved with changes; answered in the next commit: the rule moved beside the memory
      override in `model-selection`, design.md names the release journey, the CI-pinned Codex and the offline profile
      reproduction (a legacy profile key is refused by Codex 0.174.0), and the rollout guide names the override.
- [x] 3.3 Check the operator's Codex at the `client` depth with the lane's build. Done when it reports the client
      depth, or its failure and cause are recorded in this Change. It stopped at the local Token check on
      2026-12-04 18:15, before any Codex turn: the Keychain item trusts the installed, signed aigw, not an unsigned
      lane build. design.md records this and where the full check runs.
