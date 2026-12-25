# Design: Team Refresh, 2026-12-25

## Context

`manifests/team-observation.toml` records the four declared providers' catalogs as read at
2026-12-24T06:43:45Z. `manifests/curation.toml` declares the curated lines and holds, and
`tools/team build` derives `manifests/team.toml` from the two. The refresh follows
`docs/reference/team-file.md`: observe, judge every new or withdrawn entry, edit the curation when a
curated line moves, build `--strict`, qualify moved routes, verify `--strict`, and record the dated
section.

## Goals / Non-Goals

**Goals:**

- The observation record carries a December 25 reading of all four providers.
- Every added or removed identifier is judged, and the curation and shipped team file reflect the
  judgement.

**Non-Goals:**

- Changing the product, its tests or its specifications.
- Adding or removing curated lines beyond what the December 25 observation and vendor release notes
  support.

## Observation

On 2026-12-25, `go run ./tools/team observe --aigw /opt/homebrew/bin/aigw` read all four declared
providers at 2026-12-25T09:19:26Z and wrote `manifests/team-observation.toml`. The installed aigw
0.20.0 is used because it can read the Keychain items it stored. "Listed" counts the unique model IDs
that provider's protocols list together.

| Provider | Listed | Added                                                                                                                                             | Removed                               |
| -------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- |
| dmxapi   | 598    | none                                                                                                                                              | none                                  |
| ucloud   | 321    | `doubao-seed-realtime-1.0`, `doubao-seedance-2-6-flash-261215`, `hy4.1-flash`, `kimi-k3.2-flash`, `qwen3.7-text-embedding`, `qwen3.7-text-rerank` | `gemini-4-argon`, `gemini-4-hydrogen` |
| aihubmix | 623    | `oc-deepseek-v4-1-flash-economy`                                                                                                                  | `gpt-5.6-sol-pro`, `toolcall-free`    |
| suheai   | 131    | none                                                                                                                                              | none                                  |

`go run ./tools/team build --strict --check` reports that `manifests/team.toml` matches the
projection, and `go run ./tools/team verify` exits 0 with only the inherited unqualified entries.

## Candidates

The curated list was compared with the vendors' own release notes of December 10 to 25 before the
observation ran. Each entry names the vendor's source and what the judgement will turn on.

| Candidate                                                          | Vendor fact                                                                    | Judgement turns on                                                                 |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------- |
| `mistral-large-4-0` on AIHubMix                                    | Mistral lists Mistral Large 4 as its most capable model; Large 3 is deprecated | Whether AIHubMix serves it; the November 7 probe returned HTTP 400                 |
| `command-a-plus-05-2026` on AIHubMix                               | Cohere calls Command A+ the fastest and most performant Command A model        | Whether AIHubMix serves it; the November 7 probe returned HTTP 400                 |
| `muse-wonder` and `muse-wonder-1.0` on AIHubMix, DMXAPI and UCloud | Meta calls Muse Wonder its most capable model, in preview                      | Whether a route passes client-depth qualification; the list holds `muse-spark-1.3` |
| `mistral-5-nano`, `mistral-5-flash` (2026-12-17)                   | Mistral released both in Public Preview                                        | Whether any of the four providers lists them                                       |
| `muse-glimmer-1.5` (2026-12-18)                                    | Meta released a 30-billion-parameter open-weight model                         | Whether any of the four providers lists it                                         |

## Decisions

No curated line moves; `manifests/curation.toml` and `manifests/team.toml` stay byte-identical.

- UCloud's `hy4.1-flash` is Tencent's Hy4.1 Flash, the 2026-12-24 upgrade of Hy4 Flash: the vendor's
  own update log keeps the `hy4-flash` parameter and says the upgraded line is still the Flash tier
  while `hy4` remains the flagship. The curated `hy4` family holds only `hy4`; a Flash tier is not
  admitted.
- UCloud's `kimi-k3.2-flash` is Moonshot's first Flash model, released on Kimi Code on 2026-12-21 and
  not yet on the Kimi API platform; Moonshot says K3.1 Pro remains stronger. `kimi-k3.1-pro` stays
  the curated Kimi family, as on 2026-12-22 for AIHubMix's `coding-` listing.
- UCloud's `doubao-seed-realtime-1.0` is a real-time voice model and `doubao-seedance-2-6-flash-261215`
  is a Seedance video listing; both are outside the curated text lines, as `gpt-live-1.2` and the
  Seedance listings were on 2026-12-24. `qwen3.7-text-embedding` and `qwen3.7-text-rerank` are
  embedding and rerank models, not chat models.
- AIHubMix's `oc-deepseek-v4-1-flash-economy` is the economy serving tier of DeepSeek V4.1 Flash
  (Volcengine: same weights, lower price, slower output), not a new model; `deepseek-v4.1-flash-1214`
  stays.
- UCloud's removed `gemini-4-argon` and `gemini-4-hydrogen` were already deprecated by Google and
  never held; AIHubMix's removed `gpt-5.6-sol-pro` and `toolcall-free` were never held.
- The vendor review of December 10 to 25 found no stronger generally available general model that any
  of the four providers newly lists: Mistral 5 Nano and Flash (Public Preview), Meta Muse Glimmer 1.5
  and the other new open-weight models are not listed by any of the four; `mistral-large-4-0` and
  `command-a-plus-05-2026` on AIHubMix stay out as on the November 27 probe (HTTP 400), and
  `muse-wonder` stays out as a preview, as on November 23.

## Risks / Trade-offs

- A catalog listing is not a live model or native-client availability guarantee; only unchanged
  curated lines need no new qualification.
- A model that a provider lists but that fails its probe stays out of the shipped file, so the file
  may be behind a vendor's newest release until the provider serves it.

## Migration Plan

None: the team file is derived from the two committed inputs, and `aigw setup --from` applies it.

## Open Questions

None yet.

## Verification

`go run ./tools/team build --strict --check`, `go run ./tools/team verify`, and `mise run check` on
the lane head under one host ticket.
