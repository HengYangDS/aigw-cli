## 1. Implementation

- [ ] 1.1 The quality graph's `format` gate runs `ethos lane format --check`, and the
      `toml` gate runs only `taplo lint`. Done when `tools/ci/quality.go` and
      `tools/ci/checks.go` say so and their unit tests pass.
- [ ] 1.2 `tools/ci format`, `check-format`, `tools/ci/format.mjs` and
      `.config/checks/prettier/prettierignore` are removed with their tests. Done when
      no tracked file outside the OpenSpec archive names them.
- [ ] 1.3 `mise run fix` applies `ethos lane format --apply --authorize --expect-head`
      with the head read in the same command. Done when `.config/mise/config.toml`
      says so.
- [ ] 1.4 `http:ethos` joins `toolchainTools.portableQuality` and the CI files are
      projected again. Done when `go run ./tools/ci project --check` passes.
- [ ] 1.5 A Go test runs `ethos lane format --check` on a temporary repository: asterisk
      emphasis in authored Markdown is refused without mutation and accepted in an
      active Change's design; the Node text test computes canonical output with the
      Prettier API. Done when both pass.
- [ ] 1.6 `CONTRIBUTING.md`, `docs/governance/text-layout.md`,
      `docs/governance/change-and-release-policy.md` and `CHANGELOG.md` name ETHOS as
      the format owner. Done when they read so.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head. Done when it exits 0.
- [ ] 2.2 An independent review of the whole change has no open finding. Done when every
      finding is answered in code or in design.md.
