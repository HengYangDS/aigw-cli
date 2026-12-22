# Tasks: Repository Tool Follow-Ups and Team Refresh, 2026-12-22

## 1. Tool refusal frames

- [x] 1.1 Render `tools/ci` refusals on standard output through `terminal.Renderer`, drop the stderr log
      line, and assert the refusal frame on standard output in `tools/ci` tests; `go test ./tools/ci` passes.
      Evidence: `TestExecuteRendersARefusalOnStandardOutput` passes; `go test ./tools/ci` ok; the
      frame helper is shared as `terminal.Execute`.
- [x] 1.2 Do the same for `tools/team` and assert it in `tools/team` tests; `go test ./tools/team` passes.
      Evidence: `TestExecuteRendersARefusalOnStandardOutput` passes; `go test ./tools/team` ok; the
      `team observe` refusal appeared as a frame during the refresh.

## 2. Local gates

- [x] 2.1 Add `forge subjects` over the shared commit-subject grammar with its tests; `go test ./tools/forge`
      passes.
      Evidence: `tools/forge/subjects.go` and `subjects_test.go`; `go test ./tools/forge` ok.
- [x] 2.2 Add the `commit-subjects` fast gate to the quality graph and assert it in `tools/ci` tests;
      `go run ./tools/ci fast` passes in the lane.
      Evidence: gate in `repositoryQualityGraph` and its common list; `go test ./tools/ci` ok; the lane's
      commit and gate steps report `fast gates ok`.
- [x] 2.3 Add `platform_minimum_statement_percent` to the coverage policy and apply the host's floor in
      `tools/coverage` with tests; `go test ./tools/coverage` passes and the policy comment records the
      observed gap.
      Evidence: `policy.toml` sets `darwin = 95.12` with the 2026-12-21 pair; `go test ./tools/coverage` ok.

## 3. Team refresh and Helium qualification

- [x] 3.1 Refresh the observation record with `tools/team observe` and judge every new, changed or removed
      catalog entry against vendor release notes; record the outcome in the design.
      Evidence: observation written for 2026-12-22T08:03:11Z; the December 22 section of the qualification
      evidence names the admitted and not-admitted entries.
- [x] 3.2 Add `anthropic` to the Gemini Helium holds, apply the day's curation edits, and rebuild
      `manifests/team.toml` with `tools/team build --strict`.
      Evidence: `tools/team build --strict` wrote the file with no findings.
- [x] 3.3 Qualify the three Helium routes on Claude Code and Hermes, qualify every added model on its
      clients, and run `tools/team verify --strict`.
      Evidence: six Helium and ten Claude 5.6 client-depth passes in the local record; `verify --strict`
      still reports the file's older unqualified entries as before this Change.
- [x] 3.4 Record the dated evidence in `docs/research/provider-model-qualification.md` and the outcome in
      `CHANGELOG.md` under `[Unreleased]`.
      Evidence: December 22 section and the `[Unreleased]` entry.

## 4. Verification

- [x] 4.1 Run `mise run check` in a host-admission ticket and record its result.
      Evidence: passed on `0720f3b6` under ticket `check-tools-team-3` (queued 2026-12-22T09:33:50Z,
      admitted 09:36:06Z, released 09:47:26Z, exit 0); statement coverage 95.14% (24457/25707,
      required > 95.12%); `dependencies:check` passed. Earlier heads failed on the selection matrix
      (`600e03afa` fixed) and the claudedesktop shipped-file tests (`0720f3b67` fixed).
- [x] 4.2 Obtain an independent review of the Change range and answer its findings.
      Evidence: first read `b62ff5187..f30d74274` returned request changes (full-quality base
      resolution, doc examples, platform floor validation, arithmetic, test gaps, shared frame), all
      answered in `600e03afa`/`0720f3b67` and the design's Review answers; follow-up read
      `600e03afa..0720f3b67` returned approve, with wording notes applied in the final commit.
