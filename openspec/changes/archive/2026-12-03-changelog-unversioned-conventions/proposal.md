## Why

The owner's shared paradigm (2026-12-03, with the Data Department work guidelines as its model) says a changelog
names Keep a Changelog and Semantic Versioning without a version of either. AIGW pins both: `CHANGELOG.md` links
Keep a Changelog 1.1.0, the release gate refuses an introduction that lacks that exact link, the
`release-distribution` specification requires 1.1.0, and seven test fixtures repeat it. Keep a Changelog 2.0.0 was
published on 2026-06-07, so a pinned 1.1.0 is already one major version behind, and every new release of either
convention would need a Change in every repository.

## What Changes

- `CHANGELOG.md` links Keep a Changelog as `https://keepachangelog.com/` and Semantic Versioning as
  `https://semver.org/`; the rest of its introduction is unchanged.
- The release gate (`go run ./tools/release validate-changelog`) requires those two unversioned links and refuses an
  introduction that pins a version of either.
- The `release-distribution` specification names the conventions without a version.

Not breaking: no command, flag, file format or output of `aigw` changes; only the release gate's accepted
introduction does.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `release-distribution`: the changelog follows Keep a Changelog and Semantic Versioning, named by unversioned link.

## Impact

`CHANGELOG.md`, `tools/release/identity/changelog.go` and its tests, the CHANGELOG fixtures of `tools/release` and
`tools/release/construction`, and the accepted `release-distribution` specification.

Out of scope: a shared introduction sentence for every repository (ETHOS's to write; AIGW adopts it when it exists),
and any reorganization of the file's sections under Keep a Changelog 2.0.0's guidance.
