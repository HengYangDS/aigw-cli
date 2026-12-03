## 1. Specification

- [x] 1.1 Write the `release-distribution` delta that names Keep a Changelog and Semantic Versioning without a
      version. Done when `openspec validate changelog-unversioned-conventions --strict` passes and the lane's
      archive rehearsal reports every merged specification within the size limit.

## 2. The changelog and its gate

- [x] 2.1 Link both conventions without a version in `CHANGELOG.md`, and make the release gate require those links
      and refuse a versioned page of either anywhere in the introduction. Done when
      `go run ./tools/release validate-changelog` passes on the lane and the introduction tests of
      `tools/release/identity` pass, including a versioned page in another language and a versioned page below the
      introduction being accepted.
- [x] 2.2 Give every CHANGELOG fixture of `tools/release` and `tools/release/construction` the unversioned links. Done
      when no tracked file outside `openspec/changes/archive/` links `keepachangelog.com/en/` or `semver.org/spec/`
      except the refusal branch's own comment, its negative fixtures and this Change's documents, and the package
      tests of `tools/release/...` pass (read 2026-12-03: the remaining places are `tools/release/identity/changelog.go`,
      `tools/release/identity/changelog_test.go`, this Change's `design.md` and its `tasks.md`).

## 3. Review

- [x] 3.1 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change. The review of 2026-12-04 named five defects: the design described one rule where the
      gate has two; the versioned-page match accepted only the `en` path; the convention check reached the
      release-epoch lookup; only the bracketed link form counted; and no test held the introduction's boundary. The
      gate now matches by target URL and by version segment in any language, `validateIntroduction` runs from
      `ValidateChangelog` alone, and four tests hold those cases. The lane's reference-transaction hook refuses
      rewriting a lane ref, so the first commit's message keeps its wording; the second names the mixed case it adds.
