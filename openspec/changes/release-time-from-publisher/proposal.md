## Why

The repository holds every release for its declared 24-hour age, and Renovate's candidate calculation is what
enforces that age for a proposal. Two of its datasources date a release by a day without a time, so a release can
look up to a day or more older than it is:

- `node-version` reads nodejs.org's `index.json`. On 2026-12-10 Renovate 45.19.1 dated Node 26.15.0
  `2026-12-07T00:00:00Z`, while the publisher's GitHub release `v26.15.0` was published at 2026-12-09T08:56:45Z, so a
  14-hour-old release was reported as past the age. Change `supply-refresh-dec10` took it under the security-fix
  scenario and recorded the gap.
- `golang-version`, which reads the `go` directive of `go.mod`, dated Go 1.27.5 `2026-12-08T00:00:00Z`; its release
  tag's commit is dated 16:43:44Z that day. The Mise manager already reads the same toolchain from the `golang/go`
  tags with that time, and the two belong to one group, so the `go.mod` side could be proposed first.

## What Changes

- `.config/checks/renovate/renovate.json5` gains two package rules: a `node-version` lookup goes to the GitHub
  releases of `nodejs/node`, and a `golang-version` lookup goes to the release tags of `golang/go`, the source that
  the Mise manager already uses for Go. Each keeps the versioning its manager selects.
- `tools/ci/dependencies_test.go` gains a regression that fails while either datasource is read for its dated day.
- `docs/governance/dependency-maintenance.md` states the rule beside the release age.
- The `supply-chain` requirement `Candidate calculation reads every pin` says that a release's age runs from its
  publication, with a scenario for a datasource that dates a release earlier.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `supply-chain`: `Candidate calculation reads every pin` measures each release's age from its publisher's release
  record.

## Impact

The Renovate policy, one test file, one document and one specification. No product behavior changes and no pin
moves, so no changelog entry.

- **Authority boundary:** the declared age stays in Mise's `minimum_release_age`; the rules change where a time is
  read, not how long a release is held, and the `release-age` gate's admitted paths are unchanged.
- **Non-goals:** Mise's own release-age filter (design.md, Risks); the supply of openai-responses-proxy, which its
  own session owns.
