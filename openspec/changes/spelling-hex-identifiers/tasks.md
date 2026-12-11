## 1. The rule and its test

- [x] 1.1 Declare `[default] extend-ignore-identifiers-re` in `.config/checks/spelling/policy.toml`: seven entries that together match a run of seven or more hexadecimal characters holding a digit, in either case (design.md Decisions 2 and 3). Done when `go run ./tools/ci check-spelling .` passes on the lane, whose design names hexadecimal heads.
- [x] 1.2 Add `TestSpellingIgnoresHexIdentifiers` to `tools/ci/quality_test.go`. Done when `go test ./tools/ci/ -run '^TestSpelling'` passes, and the test fails when any one entry of the rule is removed from the policy it copies (design.md Decision 5).

## 2. Verification

- [x] 2.1 Run `mise run check` on the lane head. Done when it passes with statement coverage above the floor of `.config/checks/coverage/policy.toml` (2026-12-11, `5324606ab`, ticket `check-c1211e`: rc 0, 95.44% of 24,064 statements against a floor of 95.00%).
