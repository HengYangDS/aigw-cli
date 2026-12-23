# Tasks: Refresh the Shipped Team File, 2026-12-23

## 1. Observation, curation and qualification

- [x] 1.1 Refresh `manifests/team-observation.toml` with `tools/team observe --aigw /opt/homebrew/bin/aigw`
      and judge each added or removed catalog ID against the curation rule; record the outcome in the design.
      Evidence: observation written for 2026-12-23T05:45:13Z; the December 23 section of the qualification
      evidence names the admitted and not-admitted entries.
- [x] 1.2 Drop the Nemotron 3 Ultra family, update the recommendation comment, and rebuild
      `manifests/team.toml` with `tools/team build --strict`; UCloud's Claude 5.5 families stay.
      Evidence: `build --strict` wrote the file with no findings; curation diff shows only the Nemotron
      family removal and the two comment lines.
- [x] 1.3 Qualify `ucloud/claude-opus-5-6` and `ucloud/claude-sonnet-5-6` with `tools/team qualify --client claude`
      in the temporary home that applies the rebuilt team file, and record why they stay out.
      Evidence: both entries `outcome = 'pass'`, `protocols = ['anthropic']` at 2026-12-23T05:50:29Z and
      05:50:42Z in the lane's local qualification record; the December 23 evidence records the deferral.

## 2. Tests, evidence and verification

- [x] 2.1 Update the shipped-team test for the removed Nemotron family and keep the other shipped routes'
      tests; the affected package tests pass.
      Evidence: `go test ./internal/store ./internal/adapter/claudedesktop ./tools/team` ok.
- [x] 2.2 Record the dated evidence in `docs/research/provider-model-qualification.md` under the 500
      non-blank line ceiling and the outcome in `CHANGELOG.md` under `[Unreleased]`.
      Evidence: December 23 section; 488 non-blank lines; `[Unreleased]` entry present.
- [ ] 2.3 Run `mise run check` in a host-admission ticket for the final head and record its result.
- [ ] 2.4 Answer the independent review findings and obtain the review verdict on the final range.
