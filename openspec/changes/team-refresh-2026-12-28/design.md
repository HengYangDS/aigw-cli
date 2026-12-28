# Design: Team Refresh, 2026-12-28

## Context

`manifests/team-observation.toml` records the four declared providers' catalogs as read at
2026-12-25T09:19:26Z. `manifests/curation.toml` declares the curated lines and holds, and
`tools/team build` derives `manifests/team.toml` from the two. The refresh follows
`docs/reference/team-file.md`: observe, judge every new or withdrawn entry, edit the curation when a
curated line moves, build `--strict`, qualify moved routes, verify `--strict` (the non-strict `verify`
when no curated line moves and the local qualification record is not in the lane), and record the
dated section.

## Goals / Non-Goals

**Goals:**

- The observation record carries a December 28 reading of all four providers.
- Every added or removed identifier is judged, and the curation and shipped team file reflect the
  judgement.

**Non-Goals:**

- Changing the product, its tests or its specifications.
- Adding or removing curated lines beyond what the December 28 observation and vendor release notes
  support.

## Observation

On 2026-12-28, `go run ./tools/team observe --aigw /opt/homebrew/bin/aigw` read all four declared
providers at 2026-12-28T06:38:18Z and wrote `manifests/team-observation.toml`. The installed aigw
0.20.0 is used because it can read the Keychain items it stored. "Listed" counts the unique model IDs
that provider's protocols list together.

| Provider | Listed | Added                                                 | Removed                                      |
| -------- | ------ | ----------------------------------------------------- | -------------------------------------------- |
| dmxapi   | 599    | `DMXAPI-cls-5-5`, `decision-model`, `happyshrimp-2.0` | `DMXAPI-deepseek-v4-flash`, `gemini-2.5-pro` |
| ucloud   | 321    | none                                                  | none                                         |
| aihubmix | 623    | `coze-2-2-turbo`                                      | `gpt-5.6-sol-disc`                           |
| suheai   | 131    | none                                                  | none                                         |

`go run ./tools/team build --strict --check` reports that `manifests/team.toml` matches the
projection, and `go run ./tools/team verify` exits 0 with only the inherited unqualified entries.

## Candidates

The curated list was compared with the vendors' own release notes of December 22 to 28 before the
observation ran. Each entry names the vendor's source and what the judgement turns on.

| Candidate                                                                            | Vendor fact                                                                                                                                                                                 | Judgement turns on                                                                                                                                 |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `coze-2-2-turbo` on AIHubMix                                                         | ByteDance Seed launched Coze 2.2 Turbo (`coze-2-2-turbo-261215`) on Volcano Engine Ark on 2026-12-16 as the first Coze-series model, beside `doubao-seed-2-2-turbo-261215`, both 1M context | Whether a provider holding the curated ByteDance line (`doubao-seed-2-1-pro-260915` on DMXAPI and UCloud) lists it, and whether it is the Pro tier |
| `DMXAPI-cls-5-5` on DMXAPI                                                           | DMXAPI's own code for Claude Sonnet 5.5, listed again after the 2026-12-24 drop                                                                                                             | Whether a curated Claude line is newer: Claude Sonnet 5.6 was released 2026-12-21 and is already held on all four providers                        |
| `decision-model` on DMXAPI                                                           | Alibaba Cloud Model Studio's structured decision model: classifies, scores and returns probabilities from text, images or business state                                                    | Whether it is a chat model: it is not, like `u2-decision` and `decision-model-preview`                                                             |
| `happyshrimp-2.0` on DMXAPI                                                          | Alibaba's HappyShrimp 2.0 music generation and editing model, released 2026-12-25                                                                                                           | Whether it is a text model: it is audio/music                                                                                                      |
| `Ling-3.3-flash` (2026-12-25, Ant Group inclusionAI)                                 | Open-weight 560B/25B-active multimodal model under MIT                                                                                                                                      | Whether any of the four providers lists it: none does; DMXAPI lists `Ling-3.2-flash` and UCloud `ling-3.2-air`                                     |
| `Hy4.1 flash` weights (2026-12-24)                                                   | Tencent published open weights for the Flash tier                                                                                                                                           | Already judged on 2026-12-25: UCloud lists `hy4.1-flash`, a Flash tier beside the curated flagship `hy4`                                           |
| `GLM-5.4` weights (2026-12-23)                                                       | Z.ai published the weights of the flagship whose API came earlier                                                                                                                           | Already held on DMXAPI, UCloud and AIHubMix                                                                                                        |
| `Gemini Titanium` (2026-12-16), `GPT-Ada` (2026-12-21), `GPT-6.2 Cyber` (2026-12-21) | Limited-access models: Google approved partners only, OpenAI Voyager partners only, OpenAI approved security customers                                                                      | Whether any provider lists them: none does                                                                                                         |

## Decisions

No curated line moves; `manifests/curation.toml` and `manifests/team.toml` stay byte-identical.

- `coze-2-2-turbo` is ByteDance Seed's dedicated coding model, a twin endpoint of
  `doubao-seed-2-2-turbo` priced below Doubao Seed 2.1 Pro; it is a turbo tier and not the Pro tier
  the curated `doubao-seed-2-1-pro-260915` line holds. Neither provider holding that line (DMXAPI and
  UCloud) lists it or `doubao-seed-2-2-turbo`; AIHubMix lists both but holds no curated ByteDance line.
  It stays out, as `kimi-k3.2-flash` did on 2026-12-25.
- `DMXAPI-cls-5-5` follows DMXAPI's own naming (`DMXAPI-clf-5` Fable, `DMXAPI-clo-4-6` Opus,
  `DMXAPI-cls-5` Sonnet) and is Claude Sonnet 5.5, back after the 2026-12-24 drop. The curated Claude
  Sonnet line is Claude Sonnet 5.6, released 2026-12-21 and held on all four providers, so no line
  moves.
- `decision-model` is Alibaba Cloud Model Studio's structured decision model, not a chat model, and
  `happyshrimp-2.0` is Alibaba's music generation and editing model; both are outside the curated
  text lines, as `u2-decision` and the Seedance, TTS and embedding listings were.
- DMXAPI's removed `DMXAPI-deepseek-v4-flash` is DMXAPI's prefixed listing of the older DeepSeek V4
  Flash (DMXAPI still lists the unprefixed `deepseek-v4-flash`), not the curated DeepSeek V4.1 Flash
  `deepseek-v4.1-flash-1214`; `gemini-2.5-pro` is a long-retired model; AIHubMix's removed
  `gpt-5.6-sol-disc` was never held. None belongs to a curated family.
- The vendor review of December 22 to 28 found no new generally available general model listed by
  any of the four providers: the only releases were the open-weight Ling-3.3-flash (2026-12-25) and
  HappyShrimp 2.0 (2026-12-25), the Hy4.1 Flash and GLM-5.4 weights (2026-12-24 and 23), and the
  API release notes of OpenAI, Anthropic, Google, xAI and Mistral list no new model for December 22
  to 27. Mistral 5 Nano and Flash (preview), Muse Glimmer 1.5 and the limited-access Gemini Titanium,
  GPT-Ada and GPT-6.2 Cyber are not listed by any of the four; `mistral-large-4-0`,
  `command-a-plus-05-2026` and `muse-wonder` on AIHubMix stay out as on the December 25 refresh.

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
