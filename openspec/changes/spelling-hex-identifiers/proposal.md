## Why

The spelling gate reads a short hexadecimal head as an English word. On 2026-12-11 `./tools/ci check-spelling .`
refused the commit head `814a5ba49` in a task's evidence, reading two of its letters as a misspelling of `by`, and the
commit had to be rewritten without it. The repository asks its evidence to name heads, and this gate refuses the form
the evidence takes. The owner approved letting such strings through on 2026-12-11.

## What Changes

- `.config/checks/spelling/policy.toml` declares one rule: an identifier of seven or more hexadecimal characters
  that holds a digit is not a word, case-insensitively.
- `tools/ci/quality_test.go` gains a test that runs the declared policy through the real binary on a temporary
  repository: hexadecimal heads are accepted, with the digit at every position the rule covers, and a misspelling
  beside them, or one made only of the letters a to f, is still refused.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No specification states what the spelling gate accepts; its policy file is the one owner of that rule, so this
Change declares `skip_specs: true`.

## Impact

`.config/checks/spelling/policy.toml` and `tools/ci/quality_test.go`.

- **Authority boundary:** the rule lives in the policy file that `check-spelling` already reads; the test reads that
  file rather than repeating the rule.
- **Non-goals:** which files are checked, the archived-history exclusion and the rejected-synonym check; any word
  whitelist; any other gate or product behavior.
- No product behavior changes, so no changelog entry (design.md).
