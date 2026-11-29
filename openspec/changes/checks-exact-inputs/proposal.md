## Why

Two repository checks read more than their declared inputs. Renovate holds a release for the declared age plus its
`minimumReleaseAgeBuffer`, whose default is 30 minutes, so its effective age is 24.5 hours against the 24 that Mise
declares: on 2026-11-29 its dry runs at 11:24 and 11:26 CST still held Hermes v0.23.5, whose declared age had
passed at 11:20. The Go
formatter of `tools/ci check-go` runs without paths, so it walks the whole checkout, generated output included
(137,167 files on 2026-11-28), and fails when another process removes a file under `build/` during the walk.

## What Changes

- Renovate's policy holds `minimumReleaseAgeBuffer` at zero beside the root age, and the release-age reader refuses a
  policy whose buffer is missing or other than zero, as it refuses any other rule that changes the age.
- `tools/ci check-go` passes the formatter the same current Go sources that it passes the linter: tracked and unignored
  files that the Go tool reads as package source, so neither a name that starts with `.` or `_` nor a `testdata`
  directory. A repository without Go source is refused before either tool runs.
- The formatter's exclusion of `build/`, which only the walk needed, is removed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The supply-chain requirement already says that every source other than Mise's declaration holds the declared
age; this Change makes Renovate do so. The scenario "Retained evidence contains Go source" of `repository-organization`
keeps holding: an ignored file is never named to the formatter. This Change declares `skip_specs: true`.

## Impact

`.config/checks/renovate/renovate.json5`, `tools/ci/release-age.mjs` with its Node and Go tests,
`docs/governance/dependency-maintenance.md`, `tools/ci/checks.go` with its tests, and
`.config/checks/golangci-lint/golangci-lint.toml`.

- **Authority boundary:** Mise's `minimum_release_age` stays the one declared age; the buffer is a fixed zero, not a
  second value.
- **Non-goals:** a change of the declared age; Renovate's image; the linter's package list.
