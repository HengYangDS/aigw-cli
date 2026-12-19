## Why

PR #378's `Native Linux acceptance` job failed on head `81865032` with
`coverage 94.98% does not exceed 95.00% (24224/25504 statements)`. The `cli-input-admission` change added 84
statements on Linux and left 10 of them unexecuted; the Linux statement base is smaller than macOS's, so the same
10 hold macOS at 95.10% and drop Linux below the policy floor in `.config/checks/coverage/policy.toml`. The tests
below exercise those 10 statements, so the change's own branches are covered and the Linux job passes without
touching the policy.

## What Changes

- `internal/cli/config/rollback_test.go`: an empty restored protocol when the rollback selection does not resolve
  (unknown reference, and a client that is not selected).
- `internal/cli/invocation/catalog_test.go`: a cancelled catalog check returns the context's cancellation.
- `internal/cli/setup/guided_test.go`: a cancelled guided model read returns the context's cancellation.
- `internal/cli/sync/sync_test.go`: the sync preview of a waiting client names the Token reason.
- `internal/cli/use/protocol_test.go`: `--protocol` narrows the interactive client and model choices and names the
  protocol when no client or no added model fits it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change adds tests and changes no behavior of the product, so it declares `skip_specs: true`. The behavior
they exercise is already stated by accepted requirements and scenarios:

- `client-chosen-model` "A rollback names the selections that it restores", scenario "A rollback changes the
  protocol of a selection": a selection that does not resolve restores without a protocol.
- `client-chosen-model` "A Token that its store cannot observe makes its clients wait", scenario "A waiting
  client's sync preview names the reason".
- `model-selection` "The client decides a model's protocol", scenario "A protocol narrows the interactive choices".
- `client-adapters` "Cancellation precedes mutation admission" and its scenario "Preparation observes cancellation
  before persistence": the catalog and guided model reads stop on a cancelled request before any write.

## Impact

Tests only: the five files above. No production code, configuration, coverage policy or specification changes.

- **Authority boundary:** the coverage policy in `.config/checks/coverage/policy.toml` stays as it is; the tests
  reach the product code, the floor is not relaxed.
- **Non-goals:** any change to the `cli-input-admission` behavior, to the coverage policy, or to other uncovered
  code.
