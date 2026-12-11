## 1. The rule and its test

- [x] 1.1 Declare `[default] extend-ignore-identifiers-re` in `.config/checks/spelling/policy.toml`: seven entries that together match a run of seven or more hexadecimal characters holding a digit, in either case (design.md Decisions 2 and 3). Done when the gate accepts `814a5ba49` and `814A5BA49` and still refuses a misspelling of `quick` and the misspelling of `embedded` that drops its `m`, run through typos with the policy (2026-12-11, `build/runtime/work/spelling-probe-20261211`).
- [x] 1.2 Add `TestSpellingIgnoresHexIdentifiers` to `tools/ci/quality_test.go`. Done when `go test ./tools/ci/ -run 'TestSpelling'` passes, and the test fails when the rule is removed from the policy it copies (2026-12-11: three tests pass with the rule; without it the new test fails at `814a5ba49`).

## 2. Verification

- [x] 2.1 Run `mise run check` on the lane head. Done when it passes and statement coverage stays at or above the policy's floor (2026-12-11, `673b87cea`, ticket `check-c1211b`: rc 0, 95.44% of 24,064 statements against 95.00%).
- [ ] 2.2 Run the full proof on the head that is published. Done when `ethos prove --full` reads `pass proven gaps []`.
