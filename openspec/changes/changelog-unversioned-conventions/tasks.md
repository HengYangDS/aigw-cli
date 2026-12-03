## 1. Specification

- [x] 1.1 Write the `release-distribution` delta that names Keep a Changelog and Semantic Versioning without a
      version. Done when `openspec validate changelog-unversioned-conventions --strict` passes and the lane's
      archive rehearsal reports every merged specification within the size limit.

## 2. The changelog and its gate

- [x] 2.1 Link both conventions without a version in `CHANGELOG.md`, and make the release gate require those links
      and refuse a pinned version of either. Done when `go run ./tools/release validate-changelog` passes on the lane
      and `TestChangelogRefusesAPinnedConventionVersion` passes.
- [x] 2.2 Give every CHANGELOG fixture of `tools/release` and `tools/release/construction` the unversioned links. Done
      when no tracked file outside `openspec/changes/archive/` links `keepachangelog.com/en/` or `semver.org/spec/`
      except the refusal branch's own comment, its negative fixtures and this Change's documents, and the package
      tests of `tools/release/...` pass (read 2026-12-03: the four remaining occurrences are those).

## 3. Review

- [ ] 3.1 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change.

## 4. Exact-HEAD proof

- [ ] 4.1 Pass the ETHOS full proof of the lane head.

## 5. Hosted CI

- [ ] 5.1 Pass the proposal's GitHub checks and its GitLab pipeline on the macOS and Linux runners.

## 6. Publication

- [ ] 6.1 Publish the proven lane head as the lane's proposal branch on both forges. Done when each forge reads back
      the exact head.
