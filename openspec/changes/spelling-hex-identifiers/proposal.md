## Why

The spelling gate reads a short hexadecimal head as an English word. `./tools/ci check-spelling .` refused
`814a5ba49`, reading two of its letters as a misspelling of `by`, on 2026-12-11, for the third time in a month (11-18, 11-30, today); each stop was
on text a person wrote for evidence, never on a product string. The repository asks its evidence to name heads, and
this gate refuses the form the evidence takes. The owner approved letting such strings through on 2026-12-11.

## What Changes

- `.config/checks/spelling/policy.toml` declares one rule: an identifier of seven or more hexadecimal characters
  that holds a digit is not a word, case-insensitively.
- `tools/ci/quality_test.go` gains a test that runs the declared policy through the real binary on a temporary
  repository: a hexadecimal head is accepted, a misspelling beside it is still refused.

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
