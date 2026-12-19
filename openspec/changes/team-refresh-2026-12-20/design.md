# Design: Team File Refresh, 2026-12-20

## Context

Three files make the shipped team file, and only the middle one is written by a person:

| File                              | Writer               | What it holds                                                                                         |
| --------------------------------- | -------------------- | ----------------------------------------------------------------------------------------------------- |
| `manifests/team-observation.toml` | `tools/team observe` | What each provider's authenticated catalog listed, per protocol, at `observed` (2026-12-17T07:03:56Z) |
| `manifests/curation.toml`         | a person             | Which family each curated line holds on each provider, on which protocols, and the recommendations    |
| `manifests/team.toml`             | `tools/team build`   | The derived, shipped file (version 9, 109 model entries)                                              |

## Observation

Attempted on 2026-12-20 with `go run ./tools/team observe --aigw /opt/homebrew/bin/aigw`. DMXAPI rejected its
stored Token with HTTP 401 on both protocols, so the catalog read was incomplete and `tools/team observe` refused
to write, per "An incomplete catalog read stops the observation". `manifests/team-observation.toml` still holds
the 2026-12-17T07:03:56Z record. The refresh waits for the owner to rotate the DMXAPI Token
(`aigw provider rotate dmxapi`).

The other three providers were read completely on 2026-12-20 with the installed aigw 0.18.3
(`aigw model search --json --provider ucloud --provider aihubmix --provider suheai`). Their difference from the
2026-12-17 record:

| Provider | Listed | Added                                                       | Removed        |
| -------- | ------ | ----------------------------------------------------------- | -------------- |
| ucloud   | 315    | `jev-1.16.0`, `kling-v4.5-preview`, `qwen4-35b-a3b`         | none           |
| aihubmix | 630    | `gemini-helium`                                             | `mistral-nemo` |
| suheai   | 128    | `deepseek-v4.1-flash-1214`, `deepseek-v4.1-flash-1214-pcp8` | none           |

Preliminary judgement of these additions, to be confirmed when `tools/team observe` writes the record:

- **DeepSeek V4.1 Flash 1214 on Suhe.AI** moves the line. DeepSeek's API changelog of 2026-12-14 (the note the
  2026-12-17 refresh read) names DeepSeek-V4.1-Flash-1214; the curated `deepseek-v4.1-flash-1214` family is held
  on DMXAPI, UCloud and AIHubMix, and Suhe.AI now lists the same build beside its undated
  `deepseek-v4.1-flash`. The undated family would leave the file once the Suhe.AI hold moves. The `-pcp8` ID is
  a serving variant of the 1214 build (vLLM's recipe names a PCP8 Prefill configuration), not a new family.
- **Gemini Helium on AIHubMix** stays out. Google's Gemini API release notes of 2026-12-18 make `gemini-helium`
  generally available as a low-end model ($1.50 / $7.50 per million tokens, 1M context); the Gemini 4 model
  page lists only Argon, Carbon, Hydrogen and Neon, the four Google lines the owner named. No new curated line
  unless the owner names one.
- **Jev 1.16.0 on UCloud** stays out. TypeSafe AI's Jev 1.16 (2026-12-16) is a decision model served on a
  decisions endpoint, like the uncurated `gemini-decision-2`.
- **Kling V4.5 Preview on UCloud** stays out: a preview video-generation model.
- **Qwen4-35B-A3B on UCloud** stays out: the open-weight 35B-A3B sibling of the curated `qwen4-max` general
  line, smaller than it.
- **The removed `mistral-nemo`** was uncurated; no curated hold matches it.

## Goals / Non-Goals

**Goals:**

- Every curated line holds the newest generally available model the vendor's release notes name and the provider's
  catalog lists and qualifies.
- The shipped file is derived, not hand-edited.

**Non-Goals:**

- Adding a vendor line the owner has not named, or changing the curation schema or qualification rules.

## Decisions

### Judge lines against the vendor's release notes, then the provider's catalog

- **Rests on:** the shipped-team-file requirement above; the 2026-12-17 refresh's method.
- **Chosen because:** a catalog identifier alone does not say whether a model is generally available or a channel
  variant, and the owner's rule is to move a line only where the vendor states general availability.

## Risks / Trade-offs

- A provider whose Token is unavailable keeps its previous record; its lines are judged on the previous observation
  and the design names that.
- The observation is a point-in-time reading; a model listed after it is next refresh's work.
