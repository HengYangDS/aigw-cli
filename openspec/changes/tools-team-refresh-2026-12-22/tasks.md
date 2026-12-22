# Tasks: Repository Tool Follow-Ups and Team Refresh, 2026-12-22

## 1. Tool refusal frames

- [ ] 1.1 Render `tools/ci` refusals on standard output through `terminal.Renderer`, drop the stderr log
      line, and assert the frame and empty stderr in `tools/ci` tests; `go test ./tools/ci` passes.
- [ ] 1.2 Do the same for `tools/team` and assert it in `tools/team` tests; `go test ./tools/team` passes.

## 2. Local gates

- [ ] 2.1 Add `forge subjects` over the shared commit-subject grammar with its tests; `go test ./tools/forge`
      passes.
- [ ] 2.2 Add the `commit-subjects` fast gate to the quality graph and assert it in `tools/ci` tests;
      `go run ./tools/ci fast` passes in the lane.
- [ ] 2.3 Add `platform_minimum_statement_percent` to the coverage policy and apply the host's floor in
      `tools/coverage` with tests; `go test ./tools/coverage` passes and the policy comment records the
      observed gap.

## 3. Team refresh and Helium qualification

- [ ] 3.1 Refresh the observation record with `tools/team observe` and judge every new, changed or removed
      catalog entry against vendor release notes; record the outcome in the design.
- [ ] 3.2 Add `anthropic` to the Gemini Helium holds, apply the day's curation edits, and rebuild
      `manifests/team.toml` with `tools/team build --strict`.
- [ ] 3.3 Qualify the three Helium routes on Claude Code and Hermes, qualify every added model on its
      clients, and run `tools/team verify --strict`.
- [ ] 3.4 Record the dated evidence in `docs/research/provider-model-qualification.md` and the outcome in
      `CHANGELOG.md` under `[Unreleased]`.

## 4. Verification

- [ ] 4.1 Run `mise run check` in a host-admission ticket and record its result.
- [ ] 4.2 Obtain an independent review of the Change range and answer its findings.
