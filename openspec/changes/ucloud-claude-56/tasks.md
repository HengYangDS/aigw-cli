# Tasks: Update the Shipped Team File, 2026-12-23

## 1. Observation and curation

- [x] 1.1 Refresh `manifests/team-observation.toml` with `tools/team observe --aigw /opt/homebrew/bin/aigw`
      and judge each added or removed catalog ID against the curation rule; record the outcome in the design.
      Evidence: observation written for 2026-12-23T05:45:13Z; the December 23 section of the qualification
      evidence names the admitted and not-admitted entries.
- [x] 1.2 Add the UCloud holds for `claude-opus-5-6` and `claude-sonnet-5-6`, retire the Claude Opus 5.5 and
      Claude Sonnet 5.5 families and the Nemotron 3 Ultra family, move the Claude and Claude Desktop UCloud
      alternative to `ucloud/claude-opus-5-6`, and rebuild `manifests/team.toml` with `tools/team build --strict`.
      Evidence: `build --strict` wrote the file with no findings.
- [x] 1.3 Qualify `ucloud/claude-opus-5-6` and `ucloud/claude-sonnet-5-6` with `tools/team qualify --client claude`
      in the temporary home that applies the rebuilt team file.
      Evidence: both entries `outcome = 'pass'`, `protocols = ['anthropic']` at 2026-12-23T05:50:29Z and
      05:50:42Z in the lane's local qualification record.

## 2. Tests, evidence and verification

- [x] 2.1 Update the shipped-team tests and the acceptance fixtures that named the retired UCloud 5.5
      routes or the Nemotron family; the affected package tests pass.
      Evidence: `go test ./internal/store ./tools/team` ok; `go test ./internal/adapter/... ./internal/domain/... ./internal/app/...` ok; `go test ./internal/cli/acceptance` ok.
- [x] 2.2 Record the dated evidence in `docs/research/provider-model-qualification.md` under the 500
      non-blank line ceiling and the outcome in `CHANGELOG.md` under `[Unreleased]`.
      Evidence: December 23 section; 489 non-blank lines; `[Unreleased]` entry present.
- [x] 2.3 Run `mise run check` in a host-admission ticket and record its result.
      Evidence: passed on `01c96c5a` under ticket `check-ucloud-1` (queued 2026-12-23T06:05:20Z, admitted
      06:06:21Z, released 06:18:22Z, exit 0); statement coverage 95.14% (24457/25707, required > 95.12%);
      `dependencies:check` passed.
- [ ] 2.4 Obtain an independent review of the Change range and answer its findings.
