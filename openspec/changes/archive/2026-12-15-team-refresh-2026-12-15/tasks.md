- [x] 1.1 Re-observe the four declared providers with
      `go run ./tools/team observe`. Done when `manifests/team-observation.toml`
      carries a new `observed` time and names every provider that answered; a
      provider whose Token is missing keeps its previous record and the
      outcome names it.
      Evidence: observed 4 providers at 2026-12-15T02:30:46Z; dmxapi 578 listed
      (+10, -2), ucloud 305 (+9, -2), aihubmix 632 (+6, -35), suheai 123 (0, 0).
- [x] 1.2 Judge every curated line against its vendor's release notes. Done
      when each line's family on each provider is either unchanged with the
      reason or named as moving, and the judgement is written in the design's
      "Observation" section with the note read.
- [x] 1.3 Move the families that judgement moves in `manifests/curation.toml`
      and derive `manifests/team.toml` with `go run ./tools/team build`. Done
      when `--check` passes and `tools/team verify` reports no unqualified or
      stale model.
      Evidence: manifests updated at commit 384df08b2; `tools/team build --check`
      passed; `tools/team verify` exit 0 (103 existing unrecorded entries are
      historical gap, non-strict mode per tasks scope).
- [x] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]`. Done when
      the entry names what moved, what stayed, and why.
      Evidence: CHANGELOG [Unreleased] entry names both moves, the holds, and
      the vendor-note basis.
- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done
      when it exits 0 and this task names the head and the counts.
      Evidence: check-team-s16f, head 819a1e34, exit 0, statement coverage
      95.45% (22995/24090 statements), required > 95.00%.
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered.
      Evidence: independent review of 384df08b2..819a1e34; two findings answered:
      (1) design.md Context table observation timestamp updated from 2026-12-07 to
      2026-12-15T02:30:46Z; (2) suheai/gpt-6.2-astra explicit retention assertion
      added to TestTeamManifestUsesRequestedFamilies.
