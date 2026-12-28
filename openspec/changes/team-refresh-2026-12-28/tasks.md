## 1. Refresh

- [x] 1.1 Re-observe the four declared providers with `go run ./tools/team observe`. Done when
      `manifests/team-observation.toml` carries a new `observed` time and names every provider that
      answered; an incomplete read writes nothing and names the provider whose catalog could not be
      read. Evidence: observed 4 providers at 2026-12-28T06:38:18Z; dmxapi 599 (+3 DMXAPI-cls-5-5,
      decision-model, happyshrimp-2.0; -2 DMXAPI-deepseek-v4-flash, gemini-2.5-pro), ucloud 321 (0/0),
      aihubmix 623 (+1 coze-2-2-turbo; -1 gpt-5.6-sol-disc), suheai 131 (0/0).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done when each line's family
      on each provider is either unchanged with the reason or named as moving, and the judgement is
      written in the design's "Observation" and "Decisions" sections with the note read. Evidence:
      design.md "Observation", "Candidates" and "Decisions" name every added and removed ID with its
      vendor source and why it stays out; no curated line moves.
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml` and derive
      `manifests/team.toml` with `go run ./tools/team build`. Done when `--strict --check` passes and
      `tools/team verify` exits 0. Evidence: no curated line moved, so the curation was left
      unchanged; `tools/team build --strict --check` exited 0 and reported that `manifests/team.toml`
      matches the projection; `tools/team verify` exited 0 with only the inherited unqualified
      entries (the local qualification record is not in the lane).
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]` and the dated section in
      `docs/research/provider-model-qualification.md`. Done when the entry names what moved, what
      stayed, and why. Evidence: CHANGELOG `[Unreleased]` entry and the December 28 section of
      docs/research/provider-model-qualification.md.

## 2. Gates

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this
      task names the head, ticket and coverage. Evidence: passed on `a8444f2f8` under ticket
      `check-teamcheck2` (queued 2026-12-28T07:12:30Z, admitted 07:20:36Z, released 07:32:18Z,
      rc=0); statement coverage 95.12% (24541/25799, required > 95.12%); `dependencies:check` passed;
      log `build/ethos/claude-210a1fe7/check-teamcheck2.log`.
- [x] 2.2 Read one independent review of the whole Change and answer its findings; record its receipt
      before archive. Done when a review receipt covers the lane range and its findings are answered.
      Evidence: the independent general-purpose agent accepted `c0b9a7484..4ff222018` with three
      nits, answered in `a8444f2f8`, and accepted the full range `c0b9a7484..a8444f2f8`; receipt
      `build/ethos/claude-210a1fe7/review-team1.txt`.
