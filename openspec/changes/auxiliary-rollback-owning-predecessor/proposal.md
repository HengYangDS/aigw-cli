## Why

The candidate acceptance of 0.14.1 against the published 0.14.0 failed on 2026-12-01 at 20:05 CST in the
published-predecessor journey: after the rollback to 0.14.0 and its synchronization, Claude Code's settings held no
`ANTHROPIC_DEFAULT_HAIKU_MODEL`, where the journey required the value that the candidate wrote. The requirement "The
previous release keeps every auxiliary setting as written" was written for 0.13.1, the previous release when
auxiliary slots arrived, which does not know them and leaves them alone. 0.14.0 owns them: it reads the restored
configuration, which declares no auxiliary family, and returns them to what they held before, as the candidate does
when a selection loses its auxiliary model. The requirement and the journey state a predecessor that will never be
published again.

## What Changes

- The requirement is replaced by one that holds for a previous release that owns the auxiliary settings: it reads
  the newer program's records as its own and, after a rollback with a configuration without `auxiliary`, returns
  the settings to what they held before.
- The published-predecessor journey requires that return after the previous release's synchronization, and that the
  newer program leaves the settings so when it returns.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `auxiliary-models`: the rollback requirement now states what the previous release, which owns the settings, does.

## Impact

`openspec/specs/auxiliary-models/spec.md`, `tools/release/published_predecessor_test.go`, and a comment in
`internal/adapter/hermes/auxiliary_threshold_test.go` that cites the replaced requirement. No product code changes;
the records keep their form, which the requirement "A record that the previous release reads keeps its shape" of
`client-adapters` governs.
