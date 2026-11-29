## Why

The repository takes every declared input at its latest stable release that its 24-hour release age admits. A sweep on
2026-11-29 between 11:24 and 11:30 CST at dev `1186e29ce` found two moves: Hermes v0.23.5, which the previous refresh
held because it was then under 24 hours old, and the transitive npm releases that a lock refresh under the release age
takes. The projection test of the native client supply repeats the pinned versions, so every refresh edits a test to
restate the declaration; the repository owner ruled on 2026-11-18 that a test which repeats a configured value is
hard-coding.

## What Changes

- Hermes v0.23.4 to v0.23.5 in the CUE authority's `nativeClients`, by its release commit. Its installer is
  byte-identical, so the installer digest stays.
- An npm lock refresh: fifteen `@inquirer` patch releases and `@inquirer/editor` 5.4.0 to 5.5.0, `brace-expansion`
  5.0.13 to 5.1.0 and `tar` 7.5.23 to 7.5.24.
  `mute-stream` moves from 4.0.0 to 3.0.0 because `@inquirer/core` 12.1.1 asks for `^3.0.0`, and the lock places
  `chalk` anew.
- The projection test of the native client supply reads the pins from the CUE authority instead of repeating them.
- Held, with the reason in the design: the Renovate image and `jdx/mise-action` v5.4.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.

## Impact

`.config/ci/pipeline.cue` and the GitHub workflow generated from it, `package-lock.json` and
`tools/ci/projection/native_clients_test.go`.

- **Authority boundary:** each pin stays with its one declared owner.
- **Non-goals:** the held releases; any change of a supply rule.
