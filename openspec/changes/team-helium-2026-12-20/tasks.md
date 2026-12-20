## 1. Curation and derived file

- [x] 1.1 Add the `gemini-helium` family to `manifests/curation.toml` with its holds on DMXAPI (Responses, `ant`
      channel as `ANT`) and AIHubMix (Responses); remove `gemini-4-hydrogen` and `gemini-4-argon`; point the
      `auxiliary` of `gemini-4-carbon` and `gemini-4-neon` at `gemini-helium`. Done when `go run ./tools/team
      build --strict --check` passes and the file lists Carbon, Helium and Neon as the Google families.
      Evidence: `tools/team build --strict --check` reports the projection matches.
- [x] 1.2 Change the `codex` and `hermes` recommendations to `gpt-6.3-astra` in the file's provider order, with
      DMXAPI primary, UCloud, AIHubMix and Suhe.AI alternatives, Codex naming the CDX channel on DMXAPI and
      Suhe.AI and Hermes naming the Responses protocol. Done when `go run ./tools/team build --strict --check`
      passes and the derived recommendations name `gpt-6.3-astra`.
      Evidence: `manifests/team.toml` recommends `dmxapi/gpt-6.3-astra-cdx` and `dmxapi/gpt-6.3-astra` with
      alternatives on UCloud, AIHubMix and Suhe.AI.
- [x] 1.3 Derive `manifests/team.toml` with `go run ./tools/team build --strict` and qualify every added model
      with the installed `aigw` in a temporary home that links the user's Keychains directory. Done when
      `tools/team verify` exits 0, no added model has a failing or stale qualification, and the task names the
      qualified refs, protocol and outcome of each.
      Evidence: `dmxapi/gemini-helium`, `dmxapi/gemini-helium-ant` and `aihubmix/gemini-helium` each passed
      `aigw check codex --depth client` (Responses) with installed AIGW 0.18.3 in a temporary home on
      2026-12-20T08:11:51Z to 08:12:05Z; `tools/team verify` exits 0 with only historical unqualified entries.
- [x] 1.4 Update the repository's tests and documents for the retired and added families and the new
      recommendations: the line, family, wire-identity, recommendation and acceptance expectations, the rollout
      guide, the qualification evidence and `CHANGELOG.md`. Done when the tests name the current lines and the
      changed files agree.
      Evidence: `go test ./internal/store` and the changed acceptance test pass; `check-markdown` and
      `check-spelling` pass.

## 2. Gates

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this task names
      the head and the counts.
      Evidence: passed on `cbde05d0` under ticket `01797755261371320000-80972-8cdc112a19e42e1d` (queued
      08:27:41Z, admitted 16:36:56, released 16:49:16, exit 0); statement coverage 95.13% (24348/25594,
      required > 95.00%).
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt covers the range and its findings
      are answered.
      Evidence: fresh read-only subagent on a copy in `/tmp/aigw-review-helium` covered
      `52e101bba..cbde05d0`; no must-fix or should-fix findings. It noted two nice-to-have items: the
      qualification table said AIHubMix listed Helium "since release", which the observation cannot show,
      fixed to "on 2026-12-20"; the Hermes and Codex examples keep GPT-6.2 Sol because it stays in the file
      as the daily main line.
