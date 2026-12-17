- [x] 1.1 Re-observe the four declared providers with
      `go run ./tools/team observe`. Done when `manifests/team-observation.toml`
      carries a new `observed` time and names every provider that answered; a
      provider whose Token is missing keeps its previous record and the
      outcome names it.
      Evidence: observed 4 providers at 2026-12-17T07:03:56Z; dmxapi 582 listed
      (+5, -1), ucloud 312 (+7, -0), aihubmix 630 (+2, -4), suheai 126 (+4, -1).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done
      when each line's family on each provider is either unchanged with the
      reason or named as moving, and the judgement is written in the design's
      "Observation" section with the note read.
      Evidence: design.md "Observation" names three moved lines (GPT-6.3 Astra
      on suheai, DeepSeek V4.1 Flash 1214 on dmxapi, plain Gemini 4 Argon gone
      from dmxapi) and every addition that stays out with its reason.
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml`
      and derive `manifests/team.toml` with `go run ./tools/team build`. Done
      when `--check` passes and `tools/team verify` exits 0 with no stale
      model; unqualified entries are the historical gap of models with no local
      qualification record, as in the 2026-12-15 refresh.
      Evidence: `tools/team build --strict --check` passed; `tools/team verify`
      exit 0, no stale model, 106 unqualified (the historical gap of models
      with no local qualification record); the three moved refs qualified
      through the installed aigw against a temporary home carrying the new
      team file: `dmxapi/deepseek-v4.1-flash-1214` passed codex and hermes,
      `suheai/gpt-6.3-astra` and `suheai/codex-gpt-6.3-astra` passed codex.
      team.toml 110 to 109 model entries, 37 to 35 families.
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]`. Done when
      the entry names what moved, what stayed, and why.
      Evidence: CHANGELOG [Unreleased] entry names the three changes and the
      models that stay out.
- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done
      when it exits 0 and this task names the head and the counts.
      Evidence: `check-team17b` on head `bc20e30d` exited 0 (ticket
      2026-12-17T08:11:28Z..08:22:58Z); statement coverage 95.32%
      (22770/23888 statements, required > 95.00%).
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered.
      Evidence: review receipt `team17b` covers `25f19d8e1..bc20e30db` (fresh
      subagent); its four findings are answered in `bc20e30db`.
