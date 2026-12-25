## 1. Refresh

- [x] 1.1 Re-observe the four declared providers with `go run ./tools/team observe`. Done when
      `manifests/team-observation.toml` carries a new `observed` time and names every provider that
      answered; an incomplete read writes nothing and names the provider whose catalog could not be
      read. Evidence: observed 4 providers at 2026-12-25T09:19:26Z; dmxapi 598 (0/0), ucloud 321 (+6
      doubao-seed-realtime-1.0, doubao-seedance-2-6-flash-261215, hy4.1-flash, kimi-k3.2-flash,
      qwen3.7-text-embedding, qwen3.7-text-rerank; -2 gemini-4-argon, gemini-4-hydrogen), aihubmix 623
      (+1 oc-deepseek-v4-1-flash-economy; -2 gpt-5.6-sol-pro, toolcall-free), suheai 131 (0/0).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done when each line's family
      on each provider is either unchanged with the reason or named as moving, and the judgement is
      written in the design's "Observation" and "Decisions" sections with the note read. Evidence:
      design.md "Observation" and "Decisions" name every added and removed ID with its vendor source
      and why it stays out; no curated line moves.
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml` and derive
      `manifests/team.toml` with `go run ./tools/team build`. Done when `--strict --check` passes and
      `tools/team verify` exits 0. Evidence: no curated line moved, so the curation was left
      unchanged; `tools/team build --strict --check` reported `manifests/team.toml matches the
projection` (rc=0); `tools/team verify` exited 0 with only the inherited unqualified entries.
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]` and the dated section in
      `docs/research/provider-model-qualification.md`. Done when the entry names what moved, what
      stayed, and why. Evidence: CHANGELOG `[Unreleased]` entry and the December 25 section of
      docs/research/provider-model-qualification.md.

## 2. Gates

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this
      task names the head, ticket and coverage. Evidence: passed on `5f8ee3b7f` under ticket
      `check-teamcheck3` (queued 2026-12-25T10:31:16Z, admitted 10:51:38Z, released 11:04:32Z,
      rc=0); statement coverage 95.13% (24505/25760, required > 95.12%); `dependencies:check` passed;
      log `build/ethos/claude-210a1fe7/check-teamcheck3.log`.
- [x] 2.2 Read one independent review of the whole Change and answer its findings; record its receipt
      before archive. Done when a review receipt covers the lane range and its findings are answered.
      Evidence: the independent general-purpose agent accepted `6b4f6e0b8..749a02b5a` with two nits,
      answered in `5f8ee3b7f`, and accepted the full range `6b4f6e0b8..5f8ee3b7f`; receipt
      `build/ethos/claude-210a1fe7/review-team1.txt`.
