---
subject: aigw:provider-model-qualification
role: research
state: canonical
relations: {}
---

# Provider Model Qualification Evidence

These observations inform the November 13, 2026 team manifest; they neither
maintain a live catalog nor override the [model inventory](../../manifests/team.toml).
For setup/selection, use the [team rollout guide](../guides/team-rollout.md#reviewed-model-defaults).
Listings, bounded inference and native-client tool loops prove distinct claims.

Account, Route and commands such as `aigw catalog`, `aigw verify` and
`aigw use --for` name 0.6.1 as it was when each dated record below was made.
They appear only in those dated records of what was run or qualified, including their
table headings and Route counts, never as current guidance. Current
names are provider, `provider/model` and `aigw model search`, `aigw check` and
`aigw use`.

## Curated model choices

The owner names the Anthropic, OpenAI and Google product lines, and each line keeps only its newest generally
available model: a successor such as GPT-6.2 Astra replaces GPT-6 Astra. Select one general model for each other
vendor, and
admit only exact provider and protocol pairs qualified by inference and native-client evidence; positioning, suffixes, listings and vendor
benchmarks inform selection but do not prove independent quality rankings.

The October 1, 2026 primary-source review closes four missing rationales:

- Google's Gemini 3.8 Flash, selected over 3.1 Pro Preview on October 5, is replaced by the [October 16 admission](#october-16-gemini-4-argon-admission).
- Z.ai's [GLM 5.3 model card](https://huggingface.co/zai-org/GLM-5.3)
  reports coding/long-horizon post-training improvements over GLM 5.2, supporting
  general coding use. Vendor-reported cross-model scores are not AIGW benchmarks.
- Moonshot's [Kimi K3 source](https://github.com/MoonshotAI/Kimi-K3) called K3 its most
  capable model; the [October 27 refresh](#october-27-model-refresh) replaces it with K3.1 Pro.
- Qwen's [3.8 model card](https://huggingface.co/Qwen/Qwen3.8-2.4T-A95B) calls
  Qwen3.8-Max its managed flagship; the October 27 refresh pins its 0902 snapshot.

The October 4, 2026 review did not admit speculative replacements. Anthropic's
[Fable page](https://www.anthropic.com/claude/fable) still identified Fable 5.1,
without a verified Fable 5.5 API identity, and Gemini 4 Argon was trusted-tester-only.
MiniMax's [language models](https://platform.minimax.io/docs/guides/models-intro) identified
M3 for coding; [H3](https://www.minimax.io/blog/minimax-h3) generates video and
sound, not text-agent inference. Step 5 Preview was discovery-only at the
September 25 read; its later [admission](#october-56-model-refresh) supersedes that observation.

Public catalogs returned 417 AIHubMix and 128 UCloud IDs; anonymous UCloud omitted
GPT/Claude, while DMXAPI required authentication. Neither omission nor anonymous
401/disabled-pricing 403 proves model absence. Bindings, credentials and models were unchanged.

Stable tool admission does not make inference models GA. Qualified general-agent
Previews may remain explicitly named, non-default models; unqualified ones remain
discovery-only. Preserve this distinction and explicit local selections.

## December 28 refresh: no curated line moved

The four providers' catalogs were read again at 2026-12-28T06:38:18Z. Compared with 2026-12-25, DMXAPI added `DMXAPI-cls-5-5`, `decision-model` and `happyshrimp-2.0` and dropped `DMXAPI-deepseek-v4-flash` and `gemini-2.5-pro`; AIHubMix added `coze-2-2-turbo` and dropped `gpt-5.6-sol-disc`; UCloud and Suhe.AI changed no listing. `DMXAPI-cls-5-5` is DMXAPI's code for Claude Sonnet 5.5, back after its 2026-12-24 drop, and the curated Claude Sonnet line is Sonnet 5.6, released 2026-12-21; `decision-model` is Alibaba Cloud Model Studio's structured decision model and `happyshrimp-2.0` is Alibaba's HappyShrimp 2.0 music generation and editing model, both outside the curated text lines; the removed IDs belong to no curated family. `coze-2-2-turbo` is ByteDance Seed's dedicated coding model, a twin endpoint of `doubao-seed-2-2-turbo` released on Volcano Engine Ark on 2026-12-16, a turbo tier beside the curated Pro line `doubao-seed-2-1-pro-260915`; neither provider holding that line (DMXAPI and UCloud) lists it, and AIHubMix holds no curated ByteDance line, so it stays out. The vendor review of December 25 to 28 found only the open-weight Ling-3.3-flash (2026-12-25) and HappyShrimp 2.0 (2026-12-25), the Hy4.1 Flash and GLM-5.4 weights (2026-12-24 and 23), and no new model on the API release notes of OpenAI, Anthropic, Google, xAI and Mistral for December 22 to 27; none of the four providers lists a newer model of a curated line. No curated hold moved and the team file is unchanged.

## December 25 refresh and UCloud Claude 5.6

The four providers' catalogs were read again at 2026-12-25T09:19:26Z. Compared with 2026-12-24, UCloud added `doubao-seed-realtime-1.0`, `doubao-seedance-2-6-flash-261215`, `hy4.1-flash`, `kimi-k3.2-flash`, `qwen3.7-text-embedding` and `qwen3.7-text-rerank`, and dropped `gemini-4-argon` (deprecated by Google on 2026-12-15) and `gemini-4-hydrogen` (which Helium succeeded on 2026-12-18), neither curated; AIHubMix added the economy serving tier `oc-deepseek-v4-1-flash-economy` and dropped the unheld `gpt-5.6-sol-pro` and `toolcall-free`; DMXAPI and Suhe.AI changed no listing. Tencent's update log of 2026-12-24 names Hy4.1 Flash as the upgrade of Hy4 Flash, still the Flash tier beside the flagship `hy4`; Moonshot's `kimi-k3.2-flash`, released on Kimi Code on 2026-12-21, is its first Flash model, is not yet on the API platform, and Moonshot says K3.1 Pro remains stronger; the real-time voice, Seedance video, embedding and rerank listings are outside the curated text lines. No curated hold moved in the refresh itself; the UCloud Claude 5.6 hold recorded below followed on the same day.

On 2026-12-25 the owner corrected the December 23 withhold: the team file holds the newest of each line, and `tool_search` is a capability and not an admission condition. UCloud's holds moved to `claude-opus-5-6` and `claude-sonnet-5-6` on Anthropic Messages without `tool_search`, the Claude Opus 5.5 and Claude Sonnet 5.5 families left the file, and the Claude and Claude Desktop UCloud alternative became `ucloud/claude-opus-5-6`. Both routes passed `tools/team qualify --client claude` at client depth on Claude Code in the temporary home (2026-12-25T13:55:17Z and 13:55:37Z, after one transient `The endpoint did not answer` at 13:54:34Z; they had first passed on 2026-12-23). Until a native Claude Desktop session declares `tool_search` on them, Desktop host tool search is off for UCloud's Claude profile (Fable 5.2 and Haiku 5.5 keep their declared capability but share the profile setting).

## December 24 refresh: no curated line moved

The four providers' catalogs were read again at 2026-12-24T06:43:45Z. Compared with 2026-12-23, DMXAPI added `doubao-seedance-2-6-261215` and `doubao-seedance-2-6-flash-261215` and dropped `DMXAPI-cls-5-5`; UCloud added `gpt-live-1.2` and dropped `gemini-helium`; AIHubMix added `nemotron-3-ultra-550b-a55b-free` and `toolcall-free`; Suhe.AI dropped `deepseek-v4.1-flash-1214-pcp8`. Seedance are video listings and `gpt-live-1.2` is OpenAI's full-duplex voice model, both outside the curated text lines; `toolcall-free`, `DMXAPI-cls-5-5` and the `-pcp8` variant belong to no curated family or were never held. AIHubMix listed the free NVIDIA Nemotron 3 Ultra again; restoring the family and qualifying it with installed AIGW 0.19.0 in a temporary home that applied the rebuilt team file returned HTTP 404 (`endpoint_mismatch`) on the Chat endpoint, so the family stays out. No curated hold moved and the team file is unchanged.

## December 23 refresh: Claude 5.6 on UCloud

The four providers' catalogs were read again at 2026-12-23T05:45:13Z. Compared with 2026-12-22, UCloud newly lists `claude-opus-5-6` and `claude-sonnet-5-6` on its three protocols and dropped `gemini-4-carbon`, `gemini-4-neon` and `LingDT-3.0-flash`; DMXAPI added `DMXAPI-cls-5-5`, `eleven_v4`, `eleven_v4_turbo`, `gemini-3.8-flash-lite-tts`, `gemini-3.8-flash-tts` and `gemini-4-argon`, and AIHubMix dropped twelve older listings (`o1`, `o1-2024-12-17`, `o3`, `o3-pro`, `o4-mini`, `codex-mini-latest`, `computer-use-preview`, `gpt-4o-mini-audio-preview`, `gpt-4o-mini-search-preview`, `gpt-4o-search-preview`, `nemotron-3-ultra-550b-a55b-free` and `toolcall-fast-free`). `gemini-4-argon` was deprecated by Google per the December 20 section, so it stays out; the TTS IDs, `DMXAPI-cls-5-5` and the other added or removed IDs belong to no curated family. The observation lists no `nemotron-3-ultra-550b-a55b-free`, so the NVIDIA Nemotron 3 Ultra family leaves the file. UCloud's `claude-opus-5-6` and `claude-sonnet-5-6` are listed but stay out of the file: both passed `tools/team qualify --client claude` at client depth on Anthropic Messages (2026-12-23T05:50:29Z and 05:50:42Z), but declaring `tool_search` needs a native Claude Desktop session on them, and holding them without `tool_search` would turn Desktop host tool search off for UCloud's Fable 5.2, Opus 5.5, Sonnet 5.5 and Haiku 5.5, as the November 12 record decided for Fable 5.2. The UCloud Claude 5.5 families and the `ucloud/claude-opus-5-5` alternative stayed until the owner's December 25 correction, recorded above; the December 25 section supersedes that withholding.

## December 22 refresh: Claude 5.6 and Helium on Claude Code and Hermes

The four providers' catalogs were read again at 2026-12-22T08:03:11Z. Compared with 2026-12-20, DMXAPI,
AIHubMix and Suhe.AI newly list `claude-opus-5-6` and `claude-sonnet-5-6` (DMXAPI with `-cc`, Suhe.AI with
`claude-code-` channels), UCloud lists neither, and UCloud newly lists `gemini-helium` on its three
protocols. The removals, DMXAPI's `DMXAPI-cls-5-5` and AIHubMix's `step-2-16k`, belong to no curated family.
Google Cloud's [Claude Opus 5.6 page](https://docs.cloud.google.com/gemini/platform/models/partner-models/claude/opus-5-6)
gives `claude-opus-5-6` launch stage GA and release date 2026-12-21, and Anthropic announced Claude Opus 5.6
and Claude Sonnet 5.6 as available that day. Both replace 5.5 on the providers that list them; UCloud keeps
5.5, and it is Claude's alternative on that provider so a UCloud Token still configures Claude. Gemini
Helium's DMXAPI and AIHubMix holds add Anthropic Messages beside Responses, as both catalogs list them.

With the installed AIGW 0.19.0 in a temporary home that linked the Keychains directory and applied the
rebuilt team file, the three Helium routes passed client-depth qualification on Claude Code, Anthropic
Messages, `dmxapi/gemini-helium` 08:16:55Z, `dmxapi/gemini-helium-ant` 08:17:24Z and `aihubmix/gemini-helium`
08:17:29Z, and on Hermes, Responses, `dmxapi/gemini-helium-ant` 08:19:59Z, `aihubmix/gemini-helium` 08:23:45Z
and `dmxapi/gemini-helium` 08:24:28Z; Hermes's first `dmxapi/gemini-helium` run timed out at the gateway and
passed on retry, and the two multi-protocol routes resolved only while Hermes selected each route on
Responses in the temporary home. The ten added Claude 5.6 routes passed `aigw check claude --depth client`
between 08:25:17Z and 08:27:37Z: AIHubMix's `claude-opus-5-6` and `claude-sonnet-5-6`; DMXAPI's plain and
`-cc` routes of both; Suhe.AI's plain and `claude-code-` routes of both. All are in the local
`build/runtime/work/team-qualify.toml`.

Not admitted: UCloud's `gemini-helium`, listed but not qualified in this refresh; AIHubMix's
`coding-kimi-k3.2-flash`, a `coding-` tier listing like GLM 5.4's on November 27, so Kimi K3.1 Pro stays the
general Kimi family; AIHubMix's `intellect-4-free` and `toolcall-fast-free`, free serving tiers; DMXAPI's
`kling-4.5-preview` and `wand-vega-image-2.0-pro`, UCloud's `doubao-seedance-2-6-261215` and
`pixverse-v7`, video and image models.

## December 21: ERNIE 5.1 window re-read

On December 21 the [Baidu Qianfan model list](https://cloud.baidu.com/doc/qianfan/s/rmh4stp0j) was read again for the
declared ERNIE 5.1 window. The built-in fetch returned no data within 30 seconds, so the page was read through Jina
Reader. Its table lists ERNIE 5.1 (`ernie-5.1`) with a context length of 128k, a maximum input of 119k and a maximum
output of [1, 65536] tokens; the 128,000 declared on November 22 stands. The same day the installed AIGW 0.19.0 passed
`aigw check codex --model aihubmix/ernie-5.1 --depth model`, and `tools/team qualify aihubmix/ernie-5.1` passed at the
client depth with Codex and Hermes on Responses (2026-12-21T07:06:09Z).

## December 20 refresh: Gemini Helium and recommended primary models

The owner asked on December 20 to admit Gemini Helium and to align the recommended primary models with the curated table. Google's
[Gemini API changelog](https://aistudio.google.com/docs/changelog) made `gemini-helium` generally available on December 18, "Succeeding
`gemini-4-hydrogen`", with a unified 1M-token context, a 64K default output per request and five thinking levels: minimal, low,
medium, high (the default) and xhigh. Its entries of December 1 and 15 deprecated `gemini-4-argon`: it is no longer selectable in AI
Studio, and requests route to `gemini-4-carbon`, with Neon suggested for faster work. The
[models page](https://aistudio.google.com/docs/models) describes Carbon as the strongest reasoning line, Neon as fast and Helium for
speed and efficiency. The curated Gemini line therefore holds Carbon, Neon and Helium; Hydrogen and Argon leave the file. Gemini 4
Neon's [model page](https://aistudio.google.com/docs/models/gemini-4-neon) lists the thinking levels `low`, `medium`, `high` and
`xhigh`, so it joins Sol and Opus 5.5 as the daily main line at `xhigh`.

Provider catalogs read on 2026-12-20T01:18:21Z list `gemini-helium` and `gemini-helium-ant` on DMXAPI, and `gemini-helium` on AIHubMix;
UCloud and Suhe.AI list no Helium. Three routes passed `aigw check codex --depth client` on the installed AIGW 0.18.3 in a temporary
home, from 2026-12-20T08:11:51Z to 08:12:05Z: DMXAPI's Responses routes `gemini-helium` and `gemini-helium-ant`, and AIHubMix's
Responses route `gemini-helium`. Gemini Helium is the auxiliary model of Gemini 4 Carbon and Gemini 4 Neon. UCloud's and Suhe.AI's
listings of Argon and Hydrogen, and DMXAPI's and AIHubMix's, leave with them.

| Model                                        | Admitted provider / protocol | Note                       |
| -------------------------------------------- | ---------------------------- | -------------------------- |
| Gemini Helium, and its ANT channel on DMXAPI | DMXAPI / Responses           | Succeeds Gemini 4 Hydrogen |
| Gemini Helium                                | AIHubMix / Responses         | Listed there on 2026-12-20 |

The recommended primary model of Codex and Hermes moves from GPT-6.2 Sol to GPT-6.3 Astra, the curated Astra line on all four
providers: DMXAPI is primary (Codex its CDX channel, Hermes Responses), with UCloud, AIHubMix and Suhe.AI as alternatives. Claude Code
and Claude Desktop keep Claude Opus 5.5. AIGW's own qualification used Codex on Responses; the other native clients remain unrun for
these three routes.

## December 4 refresh: GLM-5.4, MiniMax M4, Step 5, Amazon and RadixArk

The owner asked on December 4 whether the file should be updated, and to ship it with release 0.15.1. The providers'
catalogs of that day were compared with those of November 29: every model in the file is still listed, 32 IDs are new
and 42 are gone, none of them held. Two runs of the three turns of November 12 used the stock Hermes v0.23.5
(`a428f5344f77`) that CI pins, 17:38 to 18:03 and 18:03 to 18:07, each with a control of DMXAPI's GLM-5.3. Raw results
are in the canonical checkout's `build/evidence/team-refresh-20261204/`.

| Model                         | Admitted provider / protocol                            | Note                                   |
| ----------------------------- | ------------------------------------------------------- | -------------------------------------- |
| GLM-5.4                       | DMXAPI, AIHubMix / Responses; UCloud / Chat Completions | Replaces GLM-5.3; API open December 2  |
| MiniMax M4                    | all three / Responses                                   | Replaces MiniMax M3.1 Flash            |
| Step 5                        | DMXAPI, AIHubMix / Responses                            | Replaces Step 3.7 Flash; declares none |
| Gemini 4 Carbon               | UCloud / Responses                                      | Listed there again                     |
| Gemini 4 Hydrogen, SSVIP, ANT | DMXAPI / Responses                                      | Channels new since November 29         |
| Gemini 4 Neon, SSVIP, ANT     | DMXAPI / Responses                                      | Channels new since November 29         |
| Amazon Ergo 1.0               | AIHubMix, UCloud / Responses                            | New vendor; family `amazon.ergo-1.0`   |
| RadixArk DaisyRose-27B        | AIHubMix / Responses                                    | New vendor; declares 262,144           |

Sources, read on December 4 as raw page text unless named otherwise; copies are in the evidence's
`vendor-pages/`. [Z.ai's GLM-5.4 page](https://docs.z.ai/guides/llm/glm-5.4), modified on December 2, gives a Model
API with the model code `glm-5.4` and "Context Length 1M", and no longer carries the sentence of November 27 that kept
the API back for a security assessment. [MiniMax's model list](https://platform.minimax.io/docs/guides/models-intro)
names `MiniMax-M4` first among its language models, with "a 1M token context window". [StepFun's Step 5
page](https://platform.stepfun.com/docs/zh/guides/models/step-5), modified on December 1, gives the model ID `step-5`
and "上下文窗口 1M tokens", apart from Step 5 Preview. [Amazon Bedrock's model
card](https://docs.aws.amazon.com/bedrock/latest/userguide/model-card-amazon-ergo-1-0.html) gives Ergo 1.0 a launch on
December 1, the lifecycle "Active" and "1M tokens". RadixArk's [DaisyRose-27B
card](https://huggingface.co/RadixArk/DaisyRose-27B) gives "Context length | 262,144 tokens", and its `config.json`
sets `max_position_embeddings` to 262144. The release dates come from news reports: GLM-5.4's API on December 2
([IT之家](https://www.ithome.com/1/035/646.htm)), M4 on December 3 ([Crypto
Briefing](https://cryptobriefing.com/minimax-rolls-out-m4-model/)) and Step 5 on December 1
([Dataconomy](https://dataconomy.com/2026/12/01/stepfun-launches-step-5-with-36-lower-per-task-costs/)). On November
12 UCloud's Gemini 4 Carbon entered over Chat Completions; this refresh ran it over Responses, as UCloud's Gemini 4
Neon is held, and did not run Chat Completions.

Not admitted:

- DMXAPI's `glm-5.4-guan`: HTTP 400 at the first turn, "该模型始终思考，不支持关闭思考；请使用 low、high 或 max". The
  cell runs Hermes with `--reasoning medium`; the request that Hermes sent is not recorded.
- Not run, since none could enter under the rule: image, audio and voice models (DMXAPI's MAI-Image 2.7 and its
  Flash, Doubao Seed Audio 1.5 and Seed TTS 3.0, UCloud's two ElevenLabs realtime voices, Suhe.AI's Gemini 2.5 Flash
  Image); models below one the file holds for their vendor (AIHubMix's Qwen4 35B A3B and Mistral Nemo, DMXAPI's
  `gpt-5.6-luna-cdx`, UCloud's `deepseek-v4.1-flash-sg`); DMXAPI's Xing 4.1 Preview; DMXAPI's Spark X2.6 (iFlytek is
  left out by decision); and AIHubMix's two free Flint listings, whose developer AIHubMix does not name.
- Suhe.AI lists neither GLM-5.4 nor M4 and keeps GLM-5.2 and MiniMax M2.5.

## November 27 refresh: every held line and vendor on every provider

The owner asked on November 27 for the file to be updated again, naming UCloud's Gemini 4 Neon. The providers'
catalogs of that day were compared with those of November 23 for every line and vendor that the file holds: every
model in the file is still listed, and no Anthropic or OpenAI line has a newer model. Four runs of the three turns of
November 12 used the stock Hermes v0.23.2 (`ae2a81ccc00e`, clean): 12:19 to 12:27, 12:34 to 12:37, 13:39 to 13:52 and
14:14 to 14:26, the last three with a control of DMXAPI's GPT-6.2 Sol. The third and fourth ran after a fresh review
found listings that the first two had not covered. Raw results are in the canonical checkout's
`build/evidence/team-refresh-20261127/`.

| Model                      | Admitted provider / protocol                     | Note                                    |
| -------------------------- | ------------------------------------------------ | --------------------------------------- |
| Gemini 4 Neon              | UCloud / Responses (Chat Completions passed too) | New there since November 23             |
| Gemini 4 Neon              | DMXAPI / Responses                               | New there since November 23             |
| Gemini 4 Carbon, `-ant`    | DMXAPI / Responses                               | DMXAPI does not document the suffix     |
| Doubao Seed 2.1 Pro 260915 | UCloud / Responses (Chat Completions passed too) | The build that the file holds on DMXAPI |
| Step 3.7 Flash             | DMXAPI / Responses                               | StepFun returns; declares 256,000       |
| Ling-3.1-Flash             | AIHubMix / Chat Completions                      | Replaces Ling-3.0-Flash; declares none  |
| LongCat 2.0                | AIHubMix / Chat Completions                      | Meituan's strongest model listed there  |

Windows, each read on November 27 and relayed by the fetch tool's summarising model. [Google's Gemini 4 Neon
page](https://aistudio.google.com/docs/models/gemini-4-neon) gives a unified window of 1,048,576 and lists
`gemini-4-neon` as stable. [Ant Ling's developer FAQ](https://developer.ant-ling.com/en/docs/faq/) gives Ling 3.1 Flash
and Ling 3.2 Flash 1M each and Ling 3.0 Flash 256K, shared between input and output. [StepFun's model
page](https://platform.stepfun.ai/docs/en/guides/models/step-3.7-flash) gives Step 3.7 Flash 256K. Meituan's LongCat
2.0 page returned no text; [MarkTechPost's release report](https://www.marktechpost.com/2026/07/05/meituan-releases-longcat-2-0-a-1-6t-parameter-open-moe-model-with-native-1m-context-and-longcat-sparse-attention/)
gives it a native 1M context, so it declares none. [Z.ai's GLM-5.4 page](https://docs.z.ai/guides/llm/glm-5.4) offers
GLM-5.4 to GLM Coding Plan users and says "The Model API will be made available upon completion of the security
assessment". AIHubMix lists it only as `coding-glm-5.4` and `coding-glm-5.4-free`, so GLM-5.4 is not generally
available, and GLM-5.3 stays on every provider that holds it.

Not admitted, each from the provider's answer:

- UCloud's Gemini 4 Hydrogen: `content_policy_blocked` at the third turn over Chat Completions, as on November 23, and
  HTTP 500 "not implemented" over Responses.
- DMXAPI's ERNIE 5.1: HTTP 500 "not implemented". AIHubMix keeps ERNIE 5.1.
- Suhe.AI's Gemini 4 Argon, Carbon, Hydrogen and Neon: HTTP 400 "Model not found" though listed.
- AIHubMix's Cohere Command A Plus and Mistral Large 4: HTTP 400 "cannot be served at the moment"; Command A and
  Mistral Large 3 stay.
- AIHubMix's Step 3.7 Flash: HTTP 402, "You exceeded your current quota".
- AIHubMix's free Ling 3.2 Flash: HTTP 429 on five of six requests; the first call was answered on its third attempt.

Two vendors that the file does not hold were run once, to inform whether a vendor should be added: Agnes 3.0 Pro on
DMXAPI (HTTP 503, no available channel) and [Thinking Machines' Inkling 2
Small](https://thinkingmachines.ai/news/inkling-2-small/) on AIHubMix (HTTP 400 "cannot be served at the moment").
Neither qualified. DMXAPI's `yinchao-v3.5` and `yinchao-v4.5` name no vendor that the file holds, and AIHubMix's
`solar-pro-4-contributor`, by its name a second ID of Solar Pro 4, was not run.

## November 23 refresh: Gemini 4 Neon and the vendors' current models

The owner asked on November 22 for the whole file per provider and line, naming Gemini 4 Neon and Qwen4. Google's
Gemini API release notes made Gemini 4 Neon generally available on November 18, a fourth Gemini 4 line between
Hydrogen and Carbon that replaces no model. Each vendor's own pages were read for its strongest generally available
model: Meta's Muse Wonder and StepFun's Step 5 are previews, whose strongest models that are not previews are Muse
Spark 1.3 and Step 3.7 Flash; Ant Ling released 3.1 and 3.2 Flash without ranking them. Each cell ran the three turns
of November 12 on the stock Hermes v0.23.2 (`ae2a81ccc00e`, clean), with a control of DMXAPI's GPT-6.2 Sol in the
same run. Raw results are in the canonical checkout's `build/evidence/team-refresh-20261123/`.

| Model                                   | Admitted provider / protocol                       | Note                                      |
| --------------------------------------- | -------------------------------------------------- | ----------------------------------------- |
| Gemini 4 Neon                           | AIHubMix / Responses (Chat Completions passed too) | Google's fourth Gemini 4 line             |
| Gemini 4 Carbon, with its SSVIP channel | DMXAPI / Responses                                 | Listed there since this refresh           |
| Qwen4-Max                               | UCloud / Responses (Chat Completions passed too)   | Listed there since this refresh           |
| GPT-6.2 Astra and Sol, SSVIP channels   | DMXAPI / Responses                                 | Listed there since this refresh           |
| Muse Spark 1.3                          | UCloud, AIHubMix / Chat Completions                | Replaces the Muse Wonder preview          |
| Ling-3.2-Flash                          | DMXAPI / Responses                                 | AIHubMix lists only a free variant of 3.2 |

Not admitted, each from the provider's answer: UCloud's Gemini 4 Hydrogen (a safety filter refused the third turn),
Suhe.AI's Gemini 4 Argon and Carbon ("Model not found" though listed, as on November 19), AIHubMix's Cohere Command
A Plus and Mistral Large 4 ("cannot be served at the moment"; their current families stay), and Step 3.7 Flash
(DMXAPI kept the tool's line numbers in its third answer; AIHubMix reported an exhausted quota). StepFun leaves the
file until a model of it that is not a preview qualifies. UCloud no longer lists Gemini 4 Carbon nor AIHubMix
Mercury 2.5; both leave.

## November 22: context windows below the default

AIGW tells Hermes each listed model's context window and Codex the selected model's. A model that declares none has
1,000,000 tokens; the team file declares a lower number for a family whose vendor documents one, and for a retired
family whose vendor page is gone, on the named source below. Each vendor's own page was fetched on November 22 for
every family that the file then held; Gemini 4 Neon, Ling 3.2 Flash and Muse Spark 1.3 joined it on
November 23, and their vendors' pages were not read. The numbers of Baidu and xAI were read as raw page text; those of Cohere, Ant Ling, Mistral
and Upstage were relayed by the fetch tool's summarising model, one step further from the page. Where a
page gives a rounded figure such as 256k, the file declares the
decimal reading, the lower of the two, so a declared window is never above the documented one. MiniMax retired M2.5 on
November 18 and its pages give no window any more; the number is the one in Hermes v0.23.3's own model table, and
Artificial Analysis lists 205k. A documented window is the vendor's; whether a provider's channel serves all of it
is not established, and no session near any of these limits was run. Raw results are in the canonical checkout's
`build/evidence/client-windows-20261122/`.

| Family           | Declared | Source, as read                                                                        |
| ---------------- | -------- | -------------------------------------------------------------------------------------- |
| Ernie 5.1        | 128,000  | [Baidu Qianfan](https://cloud.baidu.com/doc/qianfan/s/rmh4stp0j): 128k                 |
| MiniMax M2.5     | 204,800  | Hermes v0.23.3's model table; no vendor page since the retirement                      |
| Cohere Command A | 256,000  | [Cohere](https://docs.cohere.com/docs/models), as `command-a-03-2025`: 256k¹           |
| Ling 3.0 Flash   | 256,000  | [Ant Ling](https://developer.ant-ling.com/en/docs/faq/): 256K, input and output shared |
| Mistral Large 3  | 256,000  | [Mistral](https://docs.mistral.ai/models/mistral-large-3-25-12): 256k                  |
| Grok 4.7         | 500,000  | [xAI](https://docs.x.ai/docs/models/grok-4.7): 500,000 tokens                          |
| Solar Pro 4      | 512,000  | [Upstage](https://console.upstage.ai/docs/models/solar-pro-4): 512K                    |

¹ The page names no `cohere-command-a`; the file's ID is matched to `command-a-03-2025` by inference. If the provider
serves another Command A model under that ID, its documented window may be 128k.

Every other family that November 22 covered documents 1,000,000 tokens or more, or "1M" without a figure, and declares nothing.
One of them rests on a deployment: NVIDIA's hosted catalog gives Nemotron 3 Ultra 1,048,576 tokens, and its
self-hosting guide a native 262,144 that a longer window must be configured over, so the window that a provider
serves depends on how it deployed the model.

## November 19: Suhe.AI

Suhe.AI (`suheai.cn`) serves each Claude and GPT model under two IDs: the plain one, a direct model, and one with a
client prefix (`claude-code-`, `codex-`), a reverse model priced apart (its operators' tutorial of November 3). Its
catalog listed 125 models on all three protocols. Candidates followed the per-provider line rule; each cell passed the
three turns of November 12 on the stock Hermes v0.23.2 (`ae2a81ccc00e`, clean), with a control of DMXAPI's GPT-6.2 Sol
in the same run. Suhe.AI refused the other vendors' models on Responses ("not supported for path: /v1/responses") but
Kimi K3.1 Pro, so they enter on Chat Completions. Gemini 4 Carbon and Argon answered "Model not found" though listed,
and GLM-5.3-Flash was refused upstream, so GLM 5.2 enters, tried on Chat Completions alone. Suhe.AI lists
`deepseek-v4.1-flash` under no dated ID, so that family stays there beside the other providers' `-1017` family; which
build it serves cannot be read from outside. On their Suhe.AI recommendation, Claude Code, Codex and Hermes passed
`aigw check --depth client`, and Claude Desktop the `model` depth, the deepest that the check runs for it. Raw results
are in the canonical checkout's `build/evidence/suheai-20261119/` and `setup-partial-tokens-20261119/`.

| Model                                                        | Admitted protocol | Note                         |
| ------------------------------------------------------------ | ----------------- | ---------------------------- |
| Claude Fable 5.2 (prefixed only), Opus, Sonnet and Haiku 5.5 | Anthropic         | Plain and `claude-code-` IDs |
| GPT-6.2 Astra, GPT-6.2 Sol, GPT-6.1 Terra, GPT-6 Luna        | Responses         | Plain and `codex-` IDs       |
| Kimi K3.1 Pro                                                | Responses         |                              |
| Qwen4-Max, DeepSeek V4.1 Flash, MiniMax M2.5                 | Chat Completions  | Refused on Responses         |
| GLM 5.2                                                      | Chat Completions  | Responses not tried          |

## November 18: Qwen4-Max, and the line rule per provider

Alibaba's Model Studio page calls `qwen4-max` its latest model and a new-generation flagship, with tool calling on
Chat Completions, Responses and Anthropic Messages; Qwen4-Max is the general successor of Qwen 3.8 Max. The owner
stated the same day that the line rule is per provider, since providers list a successor at different times. DMXAPI
and AIHubMix list `qwen4-max`; UCloud lists only `qwen3.8-max`, which the file has not held since October 27. Each
cell passed the three turns of November 12 on the stock Hermes v0.23.1 (`3b4215785882`). AIHubMix's Chat Completions
passed as well; its model keeps Responses alone, as Qwen 3.8 Max did, so a client with both endpoints needs no
protocol choice. The previews (`qwen4-max-preview`, `coding-qwen4-max-preview`) stay out. Raw results are in the
canonical checkout's `build/evidence/team-gpt62-20261118/` (run 4).

| Model     | Admitted provider / protocol | Vendor basis                   |
| --------- | ---------------------------- | ------------------------------ |
| Qwen4-Max | DMXAPI, AIHubMix / Responses | Alibaba's newest general model |

## November 18: GPT-6.2

OpenAI released GPT-6.2 Astra and GPT-6.2 Sol on November 17 for the Responses API and Chat Completions, tool calling
on Responses; Terra stays at 6.1 and Luna at 6. By the line rule they replace GPT-6 Astra and GPT-6.1 Sol. Each cell
passed the three turns of November 12 on the stock Hermes v0.23.1 (`3b4215785882`); a control of DMXAPI's GPT-6.1 Sol
passed in the same run. AIHubMix's Sol 6.2 called `read_file` on its first recall turn and passed its one retry.
DMXAPI lists no SSVIP model of 6.2, so the SSVIP channels of both lines leave the file. Raw results are in the
canonical checkout's `build/evidence/team-gpt62-20261118/`.

| Model         | Admitted provider / protocol                     | Vendor basis          |
| ------------- | ------------------------------------------------ | --------------------- |
| GPT-6.2 Astra | DMXAPI, DMXAPI CDX, UCloud, AIHubMix / Responses | OpenAI's newest Astra |
| GPT-6.2 Sol   | DMXAPI, DMXAPI CDX, UCloud, AIHubMix / Responses | OpenAI's newest Sol   |

## November 13 line refresh

The owner's rule of November 13: every product line of Claude (Fable, Opus, Sonnet, Haiku), GPT (Astra, Sol, Terra,
Luna) and Gemini takes its newest generally available model, and each other vendor keeps its single strongest one.
OpenAI's GPT-6 guide names GPT-6 Astra for the most demanding work and GPT-6 Luna for focused, high-volume tasks;
Google's model page lists three Gemini 4 lines, Carbon, Argon and Hydrogen, and calls Gemini 3.8 Flash its
previous-generation Flash. Anthropic lists Claude Mythos 5.2 only under limited availability, so it stays out. Each
cell passed the three turns of November 12 on the stock Hermes v0.23.1 (`3b4215785882`) that CI now pins. Raw results
are in the canonical checkout's `build/evidence/team-lines-20261113/`.

| Model             | Admitted provider / protocol                               | Vendor basis                       |
| ----------------- | ---------------------------------------------------------- | ---------------------------------- |
| GPT-6 Astra       | DMXAPI, DMXAPI CDX and SSVIP, UCloud, AIHubMix / Responses | OpenAI's newest Astra              |
| GPT-6 Luna        | DMXAPI, UCloud, AIHubMix / Responses                       | OpenAI's newest Luna               |
| Gemini 4 Hydrogen | DMXAPI / Responses; AIHubMix / Chat                        | Google's Gemini 4 Hydrogen line    |
| Claude Fable 5.2  | UCloud / Anthropic, with Claude Desktop tool search        | the line's model on a new provider |

UCloud's Fable 5.2 also answered Claude Desktop's tool-search request shape on November 13 at 01:18: a deferred
`mcp__` tool found through a client tool search returning `tool_reference` blocks, as UCloud's Opus 5.5 does. So it
declares `tool_search`, and Desktop keeps host tool search for UCloud. AIHubMix's Responses relay returned empty output
three times on Hydrogen's resumed tool turn, while its Chat Completions passed. DMXAPI's `gemini-4-carbon` again
missed the 240 s bound on the resumed tool turn and stays out. The stock Hermes supply lacks the Anthropic SDK until
`hermes pm install --extra anthropic` runs, which the first Fable attempt showed.

## November 12 model refresh

The owner's curation: Claude Fable 5.2, Opus 5.5, Sonnet 5.5 and Haiku 5.5; GPT-6.1 Sol and Terra; every Gemini 4
model; and each other vendor's strongest generally available model, judged by the vendor's own notes. Each curated
family brings every provider model that qualifies, DMXAPI's CC, SSVIP and CDX channels included. Each cell passed three
turns on the stock Hermes v0.23.0 (`2bd378ed1b8d`) that CI pins: an isolated `read_file` turn, a tool-free resumed
recall, and a resumed `read_file` of a second file, the resumed tool turn that the November 7 record required. Raw
results are in the canonical checkout's `build/evidence/team-model-refresh-20261112/`.

| Model                      | Admitted provider / protocol                      | Vendor basis                                  |
| -------------------------- | ------------------------------------------------- | --------------------------------------------- |
| Claude Fable 5.2           | DMXAPI, DMXAPI CC, AIHubMix / Anthropic           | Anthropic's November 9 release, active latest |
| Claude Opus 5.5            | DMXAPI CC and SSVIP / Anthropic                   | channels of a curated family                  |
| Claude Sonnet, Haiku 5.5   | plain DMXAPI / Anthropic                          | the resumed tool turn passed                  |
| GPT-6.1 Sol, Terra         | DMXAPI SSVIP; Terra also plain DMXAPI / Responses | channels; the resumed tool turn passed        |
| Gemini 4 Carbon            | AIHubMix / Responses; UCloud / Chat               | Google: GA on November 10, its most capable   |
| Gemini 4 Argon             | DMXAPI SSVIP / Responses                          | a channel of a curated family                 |
| HY4                        | UCloud / Responses                                | passed after the November 7 gateway failures  |
| Doubao Seed 2.1 Pro 260915 | DMXAPI / Responses (only family kept)             | Volcengine's recommended build                |

DMXAPI's `gemini-4-carbon` took 166 s for one turn and then missed the 240 s bound twice, and its SSVIP channel
returned HTTP 403, a terms-of-use rejection that was not retried. AIHubMix still returns HTTP 400 for Mistral Large 4
and Command A+, so Large 3 and Command A stay. Plain DMXAPI Sonnet 5.5, retired on October 2 as unqualified, now
qualifies. Volcengine lists 260628 and 260915 as builds of one model,
`doubao-seed-2-1-pro`, so 260628 leaves UCloud and AIHubMix and Doubao keeps one family. No other vendor made a
stronger general model generally available after November 7: Qwen 4 Max, ERNIE 5.5 Flash and Microsoft's MAI
Thinking 1 are previews, and Perplexity's decider models only score options. UCloud's Fable 5.2 passed the three
turns but stays out: Claude Desktop enables host tool search for a provider only when every Claude model it lists
declares `tool_search`, and Fable 5.2 has no Desktop evidence yet, so adding it would turn tool search off for
UCloud's Opus, Sonnet and Haiku.

## November 7 model refresh

The owner's rule: Claude 5.5 or later, GPT 6.1 or later, and each other vendor's strongest generally
available model, judged by the vendor's own notes. `aigw catalog --json` read all eight authenticated
surfaces; each candidate passed an isolated `read_file` turn and a tool-free resumed recall on the stock
Hermes v0.22.7 (`b200f5bc60e3`) that CI pinned then; CI now pins v0.23.0 (`2bd378ed1b8d`), on which
these turns were not run again. Raw results are in the canonical checkout's
`build/evidence/team-model-refresh-20261107/`.

| Model                      | Admitted Account / protocol                  | Vendor basis                                             |
| -------------------------- | -------------------------------------------- | -------------------------------------------------------- |
| HY4                        | DMXAPI / Responses; AIHubMix / Chat          | Tencent's November 4 release, no longer a Preview        |
| LongCat 2.5                | DMXAPI / Responses, exact wire `LongCat-2.5` | Meituan's November 2 release; its docs list only this ID |
| Doubao Seed 2.1 Pro 260915 | DMXAPI / Responses                           | Volcengine's recommended build; others list only 260628  |
| GPT-6.1 Terra              | UCloud / Responses                           | now listed by UCloud                                     |

AIHubMix's Responses endpoint returned HTTP 404 for HY4, and UCloud's HY4 gateway start missed its
deadline twice after a connection failure, so HY4 skips UCloud. Mistral Large 4 and Command A+ still
return HTTP 400 on AIHubMix; Large 3 is deprecated, so Large 4 is re-probed next time. Plain DMXAPI
`gpt-6.1-terra` and `claude-haiku-5-5` passed but wait for a resumed tool turn, because related routes
failed tool continuations before. DeepSeek kept V4 Pro serving, but V4.1 Flash 1017 still outranks it.

## October 27 model refresh

`aigw catalog --json` read all eight authenticated surfaces at 11:46 +08:00
(SHA-256 `e4dbc199…`). Each candidate was judged by its vendor's own release
notes, not by its identifier, then qualified per Account and protocol by an
isolated Hermes `read_file` turn and a tool-free resumed recall, both bounded.
The runs used the operator's patched Hermes v0.22.5+1.g57fd07f (the last retry v0.22.5+2.g9f06c16); every
admitted Route then passed once more on the stock v0.22.5 (`bf0203a7`) that CI pins. Raw results are in the canonical checkout's `build/evidence/team-model-refresh-20261027/`.

| Model                    | Admitted Account / protocol                 | Vendor basis                                                 |
| ------------------------ | ------------------------------------------- | ------------------------------------------------------------ |
| GPT-6.1 Terra            | AIHubMix, DMXAPI CDX / Responses            | OpenAI models page; joins the GPT series                     |
| DeepSeek V4.1 Flash 1017 | all three / Responses                       | October 17 change log: retrained, TB4 31.2 → 42.3            |
| Kimi K3.1 Pro            | DMXAPI, UCloud / Responses; AIHubMix / Chat | Moonshot: stronger long-horizon coding, fewer hallucinations |
| Qwen 3.8 Max 0902        | AIHubMix, DMXAPI / Responses                | Model Studio: an upgraded snapshot of qwen3.8-max            |
| MiniMax M3.1 Flash       | all three / Responses                       | model card: builds on and improves M3                        |
| Muse Wonder              | all three / Responses                       | Meta: its most capable models                                |
| Solar Pro 4              | AIHubMix / Chat                             | Upstage flagship; its withdrawn channel serves again         |

Kimi K3.1 Pro timed out twice on DMXAPI before passing, and AIHubMix's Responses
endpoint returned HTTP 404 for it. UCloud lists only the undated Qwen ID, whose
build it does not document, so Qwen leaves UCloud. Doubao Seed 2.1 Pro 260915
(DMXAPI) returned HTTP 429 burst protection three times, and Mistral Large 4
and Command A+ (AIHubMix) returned HTTP 400 three times; their predecessors stay.
Nemotron 3.5 Super and 3 Ultra both passed; NVIDIA keeps Ultra for the highest
reasoning accuracy, so Ultra stays. iFlytek and Microsoft were left out by decision.

## October 16–19 Claude Route observations

On October 19, Claude Desktop 2.42304.0 (Claude Code 2.1.299) ran its host shape
on UCloud with experimental betas off: `ToolSearch` loaded deferred MCP tools
that completed on all three Claude Routes, Code, Chat and Cowork completed tool
calls and Code a compaction, so these Routes now declare `tool_search`.

The October 18 cache-continuity step found that this workstation's October 11–18
Claude client requests on `claude-opus-5-5` read the cache in 92.6% of 52,214 pairs.
The 14,245 answered with a `msg_` ID and `inference_geo: "global"` hit in 79.5%, a
cost limitation (80.1% between two such responses), against 96.3–99.5% for five
other signatures. Five scripted journeys each on UCloud `claude-sonnet-5-5` and
`claude-haiku-5-5`, one signature per journey, hit in 19 of 20 pairs (the miss on
`msg_bdrk_`) and 20 of 20; both are too few to rank signatures. UCloud's guidance
asks for a stable `metadata.user_id`, which Claude Code 2.1.302 already sends.

## October 16 Gemini 4 Argon admission

Google's [changelog](https://ai.google.dev/gemini-api/docs/changelog) made its flagship reasoning model
[`gemini-4-argon`](https://ai.google.dev/gemini-api/docs/models/gemini-4-argon) stable on October 13. AIGW
0.4.2 then listed the exact ID on all eight authenticated surfaces, after one failed AIHubMix read.
Hermes v0.22.2 (local `2cde9522`, modified tree), using existing credential commands, read a private
file via `read_file` and recalled it tool-free in the resumed session on AIHubMix and direct DMXAPI
Responses and UCloud Chat (37.9/15.2, 60.5/11.8, 14.3/16.8 s). An earlier AIHubMix run stalled for
210 s; every run warned `install out of sync`. Argon replaces Gemini 3.8 Flash; other clients stay unqualified.

## October 10 Haiku 5.5 admission

Eight authenticated observations list `claude-haiku-5-5` at AIHubMix/UCloud and
`claude-haiku-5-5-cc` at DMXAPI, with 420/277/528 IDs respectively. This supersedes
only the dated Haiku absence, not the Fable 5.5 or Gemini 4 limits. The October 10
catalog withdraws Fable 5.1 and Astra/Luna 6 under the Claude 5.5+/GPT 6.1+
floors. No qualified Fable, Astra, Terra, or Luna successor was observed.

Claude Code 2.1.296 at `xhigh` passed exact text, `Read` and same-process recall
for all three Routes; the second input omitted the marker. Probes used original
readers, private scratch and no session persistence; user state stayed unchanged.
Opus 5.5/Sol 6.1 recommendations remain; raw results bind `7c64bdc0575d4a5c81c57fcb22b626ae87c6cdaf` under the existing verification owner.

AIHubMix rejected `context_management` with HTTP 400; UCloud passed text but
rejected tool continuation with a duplicate-`tool_result` Bedrock error of
unproved origin. Both then passed in isolated [compatibility mode](../guides/team-rollout.md#client-compatibility)
with `CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1`. Retain failures and this condition;
default betas, other clients/platforms, full-window and release bytes remain unqualified.

## October 5–6 model refresh

Eight sources returned 417/523/275 AIHubMix/DMXAPI/UCloud IDs, unchanged on October 6.
Dated [model overview](https://platform.claude.com/docs/en/models/overview) and
[release notes](https://platform.claude.com/docs/en/release-notes/overview) reads established neither Fable
nor Haiku 5.5, Gemini 4 stayed trusted-tester-only, and [MiniMax M3.1 Flash Preview](https://platform.minimax.io/docs/guides/models-intro)
required M Plan and appeared in no Account. Installed AIGW 0.3.1 passed native Claude/Codex
checks for UCloud Opus 5.5/Sol 6.1 with configuration byte-identical.

The following direct channels completed text inference, an actual Hermes
`read_file` call, a final marker and same-session recall with medium effort:

| Model               | Qualified Account / protocol                               | Selection rationale                                                                                                                                                              |
| ------------------- | ---------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Gemini 3.8 Flash    | AIHubMix and DMXAPI / Responses; UCloud / Chat Completions | Google's [current GA workhorse](https://deepmind.google/models/gemini/flash/) targets coding and agents.                                                                         |
| Step 5 Preview      | AIHubMix / Chat Completions; DMXAPI / Responses            | StepFun's [flagship agent release](https://www.stepfun.com/step-5-preview) replaces the earlier Step 3.7 option.                                                                 |
| HY4 Preview         | DMXAPI / Responses                                         | Tencent's [successor announcement](https://www.tencent.com/tencent-releases-and-open-sources-tencent-hy4-preview/) identifies improvements over HY3 for real productivity tasks. |
| LongCat 2.5 Preview | DMXAPI / Responses, exact wire `LongCat-2.5-Preview`       | Meituan's [September 25 release](https://longcat.chat/platform/docs/change-log) adds multimodal understanding and stronger coding.                                               |

The three Preview labels remain explicit, non-default choices; vendor claims are
not independent benchmarks. UCloud Gemini 3.8 Responses returned `convert_request_failed`
(its Chat Route passed), AIHubMix HY4 exceeded the bounded completion deadline, and
Command A+ returned `no_available_channel`. DeepSeek announced phasing out V4 Pro in favor of V4.1
Flash, and V4.1 Flash still outranks it.

The isolated Hermes was 0.21.5, upstream `af90026a`, local `75e983671a840a1adcf249ab524d3c7847105489`,
with OpenAI SDK 2.24.0; this proves that client's direct journey only. DMXAPI's
operator-selected local Responses Proxy rejected these native inputs with
`unproved provider-portable structure` while the direct channels passed; do not
infer Proxy acceptance from direct-provider success.

On 0.6.1, importing a team file retained explicit selected Routes, credentials and endpoint
overrides, and an unselected older Route was retired only through its import
retirement after checking its client files and recovery consumer. That
retained-state import then passed with 26 Models and 58 Routes and preserved
Account endpoints, client selections and credential commands; installed AIGW 0.3.1 still reported Hermes drift because its
checker compared logical IDs.

## Provider catalog and route evidence

[Provider catalog and route evidence](provider-catalog-route-evidence.md)
records the September 30 to October 9 catalog reads and bounded inference that
qualified the shipped Routes.

## Codex native chooser

Codex can execute a non-OpenAI Responses Route without listing it in its
[native `/model` chooser](https://developers.openai.com/codex/cli/slash-commands).
On 2026-09-27, an isolated Codex CLI 0.157.1 session ran Grok 4.7 but its chooser
listed only bundled GPT models. Separately, the Grok model that AIGW wrote into Codex's files completed
an authenticated tool loop against a controlled endpoint. Select such a model with
[`aigw use codex <provider/model>`](../../README.md#use-it-every-day) and verify them through
Codex; AIGW does not alter an existing Desktop conversation's model.

Codex 0.160 still omits Grok 4.7 from its bundled metadata. Its controlled native
tool loop succeeds but emits a fallback-metadata warning. Public `aigw verify`
therefore reports incomplete native qualification and does not update a successful
checkpoint; AIGW invents no entry to silence Codex. Functional inference, native
metadata, the chooser, and current upstream availability are separate claims.
On 2026-10-14, official Codex 0.162.1 passed real-Provider `aigw verify` through
the signed 0.4.0 candidate on the UCloud GPT-6.1 Sol Route, with native file tools
and same-session recall, but emitted that warning on UCloud DeepSeek V4.1 Flash.

On October 4, 2026, the installed official Codex 0.160.0 bundled catalog contained
11 models. The team manifest then had 37 Responses Routes: nine matched native wire
IDs, three DMXAPI Routes required canonical alias projection, and 25 Routes across
11 non-GPT Models lacked native metadata, 11 on AIHubMix and seven each on DMXAPI
and UCloud. Client acceptance remains Route-specific, including the recorded Sol 6.1
CDX acceptance. The selected GPT-6.1 Sol entry existed in both the native and
preserved user catalogs. This identity audit does not qualify live inference or
authorize replacing the user's catalog. The earlier fourteen-Route observation
described a provider's complete test scope, not the current missing metadata count.

Every Claude Route in the [shipped team manifest](../../manifests/team.toml)
currently declares only an Anthropic interface, whereas Codex's
[custom-provider contract](https://learn.chatgpt.com/docs/config-file/config-reference#configtoml)
supports the Responses wire API. No shipped AIGW Claude Route is therefore
admitted for Codex. A provider-native Responses endpoint or an explicitly
selected external adapter would need real Codex text, tool, streaming, and
replay qualification before such a Route could be offered. AIGW does not
translate inference traffic or configure ordinary ChatGPT conversations.

## Windows native sandbox boundary

The October 4, 2026 original Codex 0.160 Windows journey passed four retained-
predecessor stages and fourteen Route outcomes, but its sandboxed PowerShell
child exited `0xC0000142`. A same-SID observer ran in Session 0 on a service
window station; it could not open `WinSta0`. This is an execution-context
observation, not proof of the actual Codex child's desktop.

The exact upstream [desktop implementation](https://github.com/openai/codex/blob/rust-v0.160.0/codex-rs/windows-sandbox-rs/src/desktop.rs)
creates a private desktop in the caller's current station but specifies
`Winsta0` in the child startup name. The [process implementation](https://github.com/openai/codex/blob/rust-v0.160.0/codex-rs/windows-sandbox-rs/src/process.rs)
explicitly connects an invalid startup desktop to PowerShell's
`STATUS_DLL_INIT_FAILED`. Open [issue #46412](https://github.com/openai/codex/issues/46412)
reports the same Session 0 versus interactive-session split on earlier Codex
versions. Together they support a station-mismatch hypothesis; they do not
establish that every Windows failure has that cause.

Keep the original failed result and [native private-desktop isolation](https://learn.chatgpt.com/docs/windows/windows-sandbox).
Qualification requires the original tool loop in a supported native Windows
context, or a released vendor repair. Disabling the private desktop, widening
ACLs, replacing PowerShell, or substituting WSL would prove a different boundary.
Ordinary source CI does not silently enable real-client acceptance; an explicitly
selected `--clients` release journey must still pass the complete native suite.
