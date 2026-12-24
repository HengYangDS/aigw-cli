## 1. Refresh

- [x] 1.1 Re-observe the four declared providers with `go run ./tools/team observe`. Done when
      `manifests/team-observation.toml` carries a new `observed` time and names every provider that
      answered; an incomplete read writes nothing and names the provider whose catalog could not be
      read. Evidence: observed 4 providers at 2026-12-24T06:43:45Z; dmxapi 598 (+2 doubao-seedance video
      listings, -1 DMXAPI-cls-5-5), ucloud 317 (+1 gpt-live-1.2, -1 gemini-helium), aihubmix 624 (+2
      nemotron-3-ultra-550b-a55b-free, toolcall-free), suheai 131 (-1 deepseek-v4.1-flash-1214-pcp8).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done when each line's family
      on each provider is either unchanged with the reason or named as moving, and the judgement is
      written in the design's "Observation" section with the note read. Evidence: design.md
      "Observation" names every added and removed ID and why each stays out or was never held; the
      restored Nemotron 3 Ultra route failed qualification (HTTP 404 endpoint_mismatch on Chat).
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml` and derive
      `manifests/team.toml` with `go run ./tools/team build`. Done when `--strict --check` passes and
      `tools/team verify` exits 0. Evidence: no curated line moved, so the curation was left unchanged;
      `tools/team build --strict --check` exited 0 and `manifests/team.toml` stayed byte-identical.
      `tools/team verify` (without `--strict`) exited 0 with 102 models reported as having no
      qualification entry in this lane's local, untracked record, and no stale or failing entry;
      `verify --strict` fails on those 102 inherited entries as on previous refreshes.
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]` and the dated section in
      `docs/research/provider-model-qualification.md`. Done when the entry names what moved, what
      stayed, and why. Evidence: CHANGELOG [Unreleased] entry and the December 24 section of
      docs/research/provider-model-qualification.md (490 non-blank lines).

## 2. Gates

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this
      task names the head, ticket and coverage.
      Evidence: passed on `5e1c82ed7` under ticket `check-rel0200` (queued 2026-12-24T07:16:51Z, admitted
      07:32:43Z, released 07:45:44Z, exit 0); statement coverage 95.14% (24457/25707, required > 95.12%);
      `dependencies:check` passed.
- [x] 2.2 Read one independent review of the whole Change and answer its findings; record its receipt
      before archive. Done when a review receipt covers the lane range and its findings are answered.
      Evidence: independent subagent review of `a46f619cd..f5c98cac7` first requested changes (task 1.2
      unticked, missing review task, verify wording, nits), answered in `a8dc58fa0` and `f5c98cac7`;
      the reviewer approved `a633876fd..f5c98cac7` and confirmed the final range; receipt `review-1224`.
