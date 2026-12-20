# Design: Team File Refresh, 2026-12-20

## Context

Three files make the shipped team file, and only the middle one is written by a person:

| File                              | Writer               | What it holds                                                                                         |
| --------------------------------- | -------------------- | ----------------------------------------------------------------------------------------------------- |
| `manifests/team-observation.toml` | `tools/team observe` | What each provider's authenticated catalog listed, per protocol, at `observed` (2026-12-20T01:18:21Z) |
| `manifests/curation.toml`         | a person             | Which family each curated line holds on each provider, on which protocols, and the recommendations    |
| `manifests/team.toml`             | `tools/team build`   | The derived, shipped file (version 9, 109 model entries, 34 families)                                 |

## Observation

On 2026-12-20 the owner rotated the DMXAPI Token (`aigw provider rotate dmxapi`), and
`go run ./tools/team observe --aigw /opt/homebrew/bin/aigw` then read all four declared providers at
2026-12-20T01:18:21Z and wrote `manifests/team-observation.toml`. The installed aigw 0.18.3 is used because the
dev binary cannot read the Keychain items it stored, as in the 2026-12-15 and 2026-12-17 refreshes.

| Provider | Listed | Added                                                                                                                                                  | Removed             |
| -------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------- |
| dmxapi   | 588    | `DMXAPI-cls-4-6`, `claude-opus-4-6-thinking`, `gemini-2.5-flash`, `gemini-2.5-pro`, `gemini-3-pro-preview-ssvip`, `gemini-helium`, `gemini-helium-ant` | `gpt-4o-2024-11-20` |
| ucloud   | 315    | `jev-1.16.0`, `kling-v4.5-preview`, `qwen4-35b-a3b`                                                                                                    | none                |
| aihubmix | 630    | `gemini-helium`                                                                                                                                        | `mistral-nemo`      |
| suheai   | 128    | `deepseek-v4.1-flash-1214`, `deepseek-v4.1-flash-1214-pcp8`                                                                                            | none                |

No curated hold other than Suhe.AI's undated DeepSeek Flash line matches an added or removed identifier, so the
derivation changes only the entry judged below.

### Lines that moved

- **DeepSeek V4.1 Flash 1214 on Suhe.AI.** DeepSeek's API changelog of 2026-12-14, the note the 2026-12-17
  refresh read, says the model was updated to DeepSeek-V4.1-Flash-1214. Suhe.AI now lists that build beside its
  undated `deepseek-v4.1-flash`; the `deepseek-v4.1-flash-1214` family is already held on DMXAPI, UCloud and
  AIHubMix, and it is the dated build the vendor names. The Suhe.AI hold moves from `deepseek-v4.1-flash` to
  `deepseek-v4.1-flash-1214` on the Chat Completions protocol, and the undated `deepseek-v4.1-flash` family
  loses its only hold and leaves the file. `suheai/deepseek-v4.1-flash-1214` qualified with hermes at the
  client depth. The `-pcp8` ID is a serving variant of the 1214 build (vLLM's recipe names a PCP8 Prefill
  configuration), not a new family and not a declared channel of the hold, so it stays out.

### Models that stay out

- **Gemini Helium on DMXAPI and AIHubMix.** Google's Gemini API release notes of 2026-12-18 make
  `gemini-helium` generally available as a low-end model ($1.50 / $7.50 per million tokens, 1M context); the
  Gemini 4 model page lists only Argon, Carbon, Hydrogen and Neon, the four Google lines the owner named. No
  new curated line unless the owner names one. `gemini-helium-ant` on DMXAPI is its channel.
- **Other DMXAPI additions.** `claude-opus-4-6-thinking` is the thinking variant of the older Claude Opus 4.6
  line, below the curated Claude Opus 5.5. `gemini-2.5-flash` and `gemini-2.5-pro` are older Gemini 2.5
  models. `gemini-3-pro-preview-ssvip` is a preview channel of the superseded Gemini 3 Pro line.
  `DMXAPI-cls-4-6` is a DMXAPI-only identifier with no vendor counterpart, like the uncurated `DMXAPI-cls-5`;
  no curated line holds it. The removed `gpt-4o-2024-11-20` was uncurated.
- **Jev 1.16.0 on UCloud.** TypeSafe AI's Jev 1.16 (2026-12-16) is a decision model served on a
  `/v1/decisions` endpoint, like the uncurated `gemini-decision-2`.
- **Kling V4.5 Preview on UCloud** stays out: a preview video-generation model.
- **Qwen4-35B-A3B on UCloud** stays out: the open-weight 35B-A3B sibling of the curated `qwen4-max` general
  line, smaller than it.
- **The removed `mistral-nemo` on AIHubMix** was uncurated; no curated hold matches it.

## Goals / Non-Goals

**Goals:**

- Every curated line holds the newest generally available model the vendor's release notes name and the provider's
  catalog lists and qualifies.
- The shipped file is derived, not hand-edited.

**Non-Goals:**

- Adding a vendor line the owner has not named, or changing the curation schema, recommendations or qualification
  rules.

## Decisions

### Judge lines against the vendor's release notes, then the provider's catalog

- **Rests on:** the shipped-team-file requirement above; the 2026-12-17 refresh's method.
- **Chosen because:** a catalog identifier alone does not say whether a model is generally available or a channel
  variant, and the owner's rule is to move a line only where the vendor states general availability.

### Qualify the moved ref through the installed aigw and a temporary home

- **Rests on:** `tools/team qualify` resolves the model from the installed configuration, so it runs the installed
  `aigw check` with `HOME` pointing at a temporary home that carries the new team file.
- **Chosen because:** the real configuration is not edited by a refresh. Observed on 2026-12-20: with `HOME` at
  a temporary home and no link, `aigw provider show suheai` reported the provider's Token as absent; after
  linking the temporary home's `Library/Keychains` to the user's Keychains directory, the qualification passed.

## Risks / Trade-offs

- Removing a family from a provider is visible to anyone who applies the file. Under the accepted scenario "A
  vendor's more capable general model becomes available", the file replaces the undated DeepSeek V4.1 Flash
  family with the dated 1214 build on Suhe.AI, and applying the file keeps explicit client selections of the
  replaced model; new selections from the file see only the 1214 build.
- The observation is a point-in-time reading; a model listed after it is next refresh's work.
