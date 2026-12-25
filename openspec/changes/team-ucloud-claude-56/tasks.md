# Tasks: Hold Claude 5.6 on UCloud

## 1. Curation and qualification

- [x] 1.1 Move UCloud's Claude holds in `manifests/curation.toml` to `claude-opus-5-6` and
      `claude-sonnet-5-6` on Anthropic Messages without `tool_search`, retire the Claude Opus 5.5 and
      Claude Sonnet 5.5 families, and move the Claude and Claude Desktop UCloud alternative to
      `ucloud/claude-opus-5-6`; derive `manifests/team.toml` with `go run ./tools/team build --strict`.
      Done when `--strict` writes the file with no findings. Evidence: `build --strict` wrote
      `manifests/team.toml` with no findings; `build --strict --check` reports it matches the
      projection; the UCloud holds are `protocols = { anthropic = [] }`.
- [x] 1.2 Qualify `ucloud/claude-opus-5-6` and `ucloud/claude-sonnet-5-6` with `tools/team qualify
--client claude` in the temporary home that applies the rebuilt team file, then run
      `go run ./tools/team verify`. Done when both entries pass with the digest of the emitted routes
      and `verify` names no new problem. Evidence: temp home
      `build/runtime/work/team-qualify-home` applied `manifests/team.toml` (rc=0); both entries
      `outcome = 'pass'` at 2026-12-25T13:55:17Z and 13:55:37Z after one transient
      `The endpoint did not answer` at 13:54:34Z; `tools/team verify` lists 100 inherited unqualified
      entries and none for these two routes, with no stale or failing entry.

## 2. Tests, evidence and gates

- [x] 2.1 Update the shipped-team tests and the acceptance fixtures that named the retired UCloud 5.5
      routes; the desktop tool-search test asserts the UCloud 5.6 routes do not declare
      `tool_search`. Done when the affected package tests pass. Evidence: `go test ./internal/store
./tools/team ./internal/adapter/claudedesktop` passed (380 tests in 3 packages);
      `go test ./internal/cli/acceptance ./internal/adapter/claude ./internal/adapter/hermes
./internal/domain ./internal/app/synchronization` passed (2078 tests in 5 packages).
- [x] 2.2 Record the decision and the pending Desktop tool-search evidence in the December 25 section
      of `docs/research/provider-model-qualification.md` and the outcome in `CHANGELOG.md` under
      `[Unreleased]`. Done when both name the change and the trade-off. Evidence: December 25 section
      paragraph and the superseded sentence in the December 23 section; `[Unreleased]` entry;
      493 non-blank lines in the qualification file.
- [x] 2.3 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this
      task names the head, ticket and coverage. Evidence: passed on `a0c502e8c` under ticket
      `check-ucloudcheck5` (queued 2026-12-25T20:37:31Z, admitted 20:38:11Z, released 20:50:15Z,
      rc=0); statement coverage 95.13% (24505/25760, required > 95.12%); `dependencies:check` passed;
      log `build/ethos/claude-210a1fe7/check-ucloudcheck5.log`. The earlier `ucloudcheck3` on the same
      head failed in `tools/release` native tests on loopback endpoint timeouts under host load, and
      `ucloudcheck4` was refused by the network gate during a VPN outage; neither touched the Change.
- [x] 2.4 Read one independent review of the whole Change and answer its findings; record its receipt
      before archive. Done when a review receipt covers the lane range and its findings are answered.
      Evidence: a fresh general-purpose agent requested changes on `72137d3fb..c0bd89227` (a stale
      `docs/guides/team-rollout.md` line, a false fixture comment, two qualification-doc wording
      nits), answered in `9f4031616`, and accepted `72137d3fb..9f4031616`; receipt
      `build/ethos/claude-210a1fe7/review-team1.txt`.
