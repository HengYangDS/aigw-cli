## Why

The first candidate acceptance of 0.14.1 against the published 0.14.0 failed in the published-predecessor journey:
after the rollback to 0.14.0 and its synchronization, Claude Code's settings held no `ANTHROPIC_DEFAULT_HAIKU_MODEL`,
where the journey required the value that the candidate wrote. The requirement "The previous release keeps every
auxiliary setting as written" was written for 0.13.1, the previous release when auxiliary slots arrived, which does
not know them and leaves them alone. 0.14.0 owns them: it reads the restored configuration, which declares no
auxiliary family, and returns them to what they held before, as any release that owns them does when a selection
loses its auxiliary model. The requirement and the journey state a predecessor that will never be published again.

## What Changes

- The requirement is renamed and restated for a previous release that owns the auxiliary settings: it reads the
  newer program's records as its own and, after a rollback with a configuration without `auxiliary`, returns the
  settings to what they held before.
- The published-predecessor journey records both clients' auxiliary settings before the candidate writes them, and
  requires them back as they were, with no record entry of Claude Code's auxiliary variable, after the previous
  release's synchronization and again after the candidate's.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `auxiliary-models`: the rollback requirement states what the previous release, which owns the settings, does.

## Impact

`openspec/specs/auxiliary-models/spec.md`, the release journey under `tools/release/`, and a comment in
`internal/adapter/hermes/auxiliary_threshold_test.go` that described the old behavior.

- **Authority boundary:** no product code changes; the records keep their form, which `client-adapters`'s "A record
  that the previous release reads keeps its shape" governs, including the sentence that the replaced requirement
  carried about the previous release's digests.
- **Non-goals:** a journey branch for a predecessor without auxiliary settings; any change to what a release writes.
- **Breaking:** none.
