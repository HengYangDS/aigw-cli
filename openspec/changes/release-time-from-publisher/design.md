## Context

Sources read on 2026-12-10:

- Renovate 45.19.1's dry run at `dev fc9b47092`, 06:40 CST (`build/evidence/supply-chain-20261210/`, local). Of
  the release times it reported, 62 carry a time of day: `docker`, `github-releases`, `github-tags`,
  `gitlab-releases`, `go` and `npm`. Three are midnight UTC, all from two datasources: `node-version` for Node
  (26.14.0 `2026-11-30`, 26.15.0 `2026-12-07`) and `golang-version` for the `go.mod` directive (1.27.5
  `2026-12-08`). The Mise manager reads Go from `github-tags` `golang/go` with `extractVersion: ^go(?<version>\S+)`
  and dates 1.27.5 at 2026-12-08T16:43:44Z.
- Renovate 45.19.1's source: `node-version` takes `asTimestamp(date)` from `index.json` and sets `isStable` to
  `lts !== false`; `golang-version` builds `${year}-${month}-${day}T00:00:00.000Z` from a date in its listing;
  `github-releases` takes GraphQL's `publishedAt` and drops drafts; `github-tags` takes the tagger's date of an
  annotated tag or the commit date of a lightweight one; `versioning/node` admits a release only when its line's LTS
  start has passed, from Renovate's bundled Node schedule.
- Renovate's documentation, `packageRules.overrideDatasource` and `overridePackageName`: they change the datasource
  and package that a matched dependency is looked up in.
- The publishers, 07:0x CST: GitHub release `v26.15.0` `published_at` 2026-12-09T08:56:45Z; nodejs.org
  `SHASUMS256.txt.sig` `last-modified` 08:24:33Z the same day. `golang/go` tag `go1.27.5` is a lightweight tag on
  commit `f5502b77`.

## Goals / Non-Goals

**Goals:**

- Every candidate's age runs from a time its publisher records, not from the start of a dated day.

**Non-Goals:**

- Mise's release-age filter, the supply of openai-responses-proxy, and any change of the declared age.

## Decisions

1. **Look each release up where its publisher records it.** A rule for `node-version` sets `overrideDatasource` to
   `github-releases` and `overridePackageName` to `nodejs/node`; the GitHub release's time came 32 minutes after
   nodejs.org's signed checksums, so it never admits a release earlier than they do. A rule for `golang-version` sets
   them to `github-tags` and `golang/go`, with `extractVersion` `^go(?<version>\d+\.\d+\.\d+)$`, so both Go
   lookups read one source; the pattern admits release tags only, as the Hermes rule does.
2. **Keep each manager's versioning.** The override changes the lookup, not the versioning: `node` versioning still
   holds a major release until its line reaches LTS, which `node-version` also expressed through `isStable`, and
   `go-mod-directive` still reads the directive.
3. **Pin the rules with a regression, as for Hermes' release tags.** The dependency checks run offline, so the test
   reads the parsed policy and fails while either datasource is looked up as itself; the candidate calculation is
   verified in the lane's dry run.
4. **Change the requirement that owns lookups.** `Candidate calculation reads every pin` already binds each pin to its
   publisher's datasource; the age's starting point belongs there.

## Risks / Trade-offs

- For Go the publisher's record is the release tag's commit, which can precede the published downloads by the length
  of the publisher's release run. It is the source the Mise manager already used, and it is never earlier than the
  start of that day.
- Mise locked Node 26.15.0 on 2026-12-10 while it was about 14 hours old, under the same declared age; whether Mise
  read the index date or skipped the filter for an exact pin was not established. Mise's filter is not what admits a
  proposal, so this Change leaves it.
- `overrideDatasource` is marked advanced in Renovate's documentation. The validator, the regression and the dry run
  each check the rules.

## Migration Plan

The rules take effect at the next candidate calculation; no pin moves.
