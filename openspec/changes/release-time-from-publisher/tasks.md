## 1. Policy

- [x] 1.1 Add the two package rules that move `node-version` lookups to the GitHub releases of `nodejs/node` and `golang-version` lookups to the release tags of `golang/go`. Done when Renovate's config validator accepts the policy and the `release-age` gate passes: `mise run dependencies:check` validated the policy, and the `TestReleaseAge` tests passed.
- [x] 1.2 Add `TestRenovateReadsToolchainReleaseTimesFromTheirPublishers` to `tools/ci/dependencies_test.go`. Done when it fails without the rules and passes with them: it failed before the rules were added and passed after.
- [x] 1.3 State the rule in `docs/governance/dependency-maintenance.md`. Done when the prose gate passes.

## 2. Verification

- [x] 2.1 Run Renovate's candidate calculation on the lane head. Done when no lookup reports a release time at midnight UTC, Node 26.15.0 reads 2026-12-09T08:56:45Z, and the `go.mod` directive's Go 1.27.5 reads 2026-12-08T16:43:44Z: dry run `rt1` (Renovate 45.19.1, 2026-12-10 08:40) read 63 release times with none at midnight, Node 26.15.0 at 2026-12-09T08:56:45Z and the directive's Go 1.27.5 at 2026-12-08T16:43:44Z.
- [x] 2.2 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass: check `rt1210a` of `e0a1c504` passed with statement coverage 95.44% over the 95.00% floor, and `dependencies:check` passed (2026-12-10 08:52).
