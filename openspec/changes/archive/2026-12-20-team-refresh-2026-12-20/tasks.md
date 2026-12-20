## 1. Refresh

- [x] 1.1 Re-observe the four declared providers with `go run ./tools/team observe`. Done when
      `manifests/team-observation.toml` carries a new `observed` time and names every provider that answered; an
      incomplete read writes nothing and names the provider whose catalog could not be read.
      Evidence: observed 4 providers at 2026-12-20T01:18:21Z; dmxapi 588 listed (+7, -1), ucloud 315 (+3, -0),
      aihubmix 630 (+1, -1), suheai 128 (+2, -0).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done when each line's family on each provider
      is either unchanged with the reason or named as moving, and the judgement is written in the design's
      "Observation" section with the note read.
      Evidence: design.md "Observation" names one moved line (DeepSeek V4.1 Flash 1214 on suheai) and every
      addition that stays out with its reason, including Gemini Helium from Google's 2026-12-18 release notes.
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml` and derive `manifests/team.toml` with
      `go run ./tools/team build`. Done when `--strict --check` passes and `tools/team verify` exits 0.
      Evidence: `tools/team build --strict --check` passed; `tools/team verify` exit 0 with no stale model and no
      failed qualification, and 108 unqualified entries (the historical gap of models with no local qualification
      record); `suheai/deepseek-v4.1-flash-1214` qualified with hermes at the client depth; team.toml stays at 109
      model entries and 34 families (35 before). The undated `deepseek-v4.1-flash` family leaves.
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]`. Done when the entry names what moved, what
      stayed, and why.
      Evidence: the CHANGELOG [Unreleased] entry names the Suhe.AI move and the models that stay out.

## 2. Gates

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this task names
      the head and the counts.
      Evidence: `mise run check` on head `150dab8d6` exited 0 (ticket
      `01797734257180898000-34604-056da49db59b6129`, queued 2026-12-20T02:37:37Z, admitted 02:40:42Z, released
      02:52:22Z); statement coverage 95.14% (24349/25594 statements, required > 95.00%).
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt covers the range and its findings are
      answered.
      Evidence: review receipt `team20` covers `e26b02290..150dab8d6` (fresh subagent). Its one Should fix
      (design.md cited the wrong accepted scenario and said existing explicit selections move to 1214) and four
      Nits (task 1.3 omitted the 108 unqualified entries; task 2.1 named an earlier head; a vacuous retired
      DeepSeek pair in team_refresh_test.go; an unsourced Keychain note) are answered in `d66c3cb5b` and
      `150dab8d6`.
