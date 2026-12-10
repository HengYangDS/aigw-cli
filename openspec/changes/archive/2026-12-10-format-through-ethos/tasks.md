## 1. Implementation

- [x] 1.1 The quality graph's `format` gate runs `ethos lane format --check`, and the
      `toml` gate lints every TOML file and keeps Taplo's layout check on
      `.config/mise/mise.lock`, which ETHOS's ownership leaves to the package manager.
      Done when `tools/ci/quality.go` and `tools/ci/checks.go` say so and their unit
      tests pass.
- [x] 1.2 `tools/ci format`, `check-format`, `tools/ci/format.mjs` and
      `.config/checks/prettier/prettierignore` are removed with their tests. Done when
      no tracked file outside the OpenSpec archive names them.
- [x] 1.3 `mise run fix` applies `ethos lane format --apply --authorize --expect-head`
      with the head read in the same command and the root taken from the configuration.
      Done when `.config/mise/config.toml` and `tools/ci/mise_tasks_test.go` say so.
- [x] 1.4 `http:ethos` joins `toolchainTools.portableQuality` and the CI files are
      projected again. Done when `go run ./tools/ci project --check` passes.
- [x] 1.5 A Go test runs `ethos lane format --check` on a temporary repository: asterisk
      emphasis in authored Markdown is refused without mutation and accepted in an
      active Change's design; the Node text test computes canonical output from the
      Prettier options file ETHOS reads. Done when both pass.
- [x] 1.6 `CONTRIBUTING.md`, `docs/governance/text-layout.md`,
      `docs/governance/change-and-release-policy.md` and `CHANGELOG.md` name ETHOS as
      the format owner. Done when they read so.

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head. Done when it exits 0. It ran under a host ticket at 16:41 and exited 0 at 16:48:31, statement coverage 95.44% above the 95.00% floor (`build/evidence/format-through-ethos/check.log`).
- [x] 2.2 An independent review of the whole change has no open finding. Done when every
      finding is answered in code or in design.md. It ran in a fresh session that had not
      seen the change and reported six findings, two of them "should fix"; the lock's
      layout check, the fix task's root, the formatter options and the scenarios are
      answered in 41fd7500e and design.md, and the rest were nits answered the same way.
