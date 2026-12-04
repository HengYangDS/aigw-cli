## Context

The line rule of `shipped-team-file` keeps, per provider, one family for each Anthropic, OpenAI and Google product line
(its newest generally available model, with every channel variant that qualifies) and one general family for each
other vendor (its most capable generally available model), among the models the provider lists and that qualify there.
A vendor keeps its current family until its successor qualifies. The evidence of this refresh is in the canonical
checkout's `build/evidence/team-refresh-20261204/`: the providers' catalogs of December 4 (compared with
`team-refresh-20261127/search-all-1129.json`) and the runs of the three Hermes turns on the stock Hermes v0.23.5 that
CI pins (`a428f5344f77`), each with a control of DMXAPI's GLM-5.3.

## Goals / Non-Goals

**Goals:** every line and vendor that the file holds, on every provider whose catalog of 2026-12-04 lists it, as the
rule gives them that day, each new entry with three passing Hermes turns, and the general models of vendors that the
file does not hold, listed since November 29, assessed by the same rule.

**Non-Goals:** the recommendations (unchanged); a program change; a second run of a cell that failed with the
provider's own answer.

## Decisions

### GLM-5.4, MiniMax M4 and Step 5 replace their predecessors where they pass

- **Rests on:** the vendors' own pages, read as raw text on December 4 (copies in the evidence's `vendor-pages/`):
  [Z.ai's GLM-5.4 page](https://docs.z.ai/guides/llm/glm-5.4) gives a Model API with the code `glm-5.4` and no longer
  holds the API back for a security assessment, as it did on November 27, when GLM-5.3 stayed for that reason;
  [MiniMax's model list](https://platform.minimax.io/docs/guides/models-intro) names `MiniMax-M4` first among its
  language models; [StepFun's Step 5 page](https://platform.stepfun.com/docs/zh/guides/models/step-5) gives `step-5`
  apart from Step 5 Preview. The release dates come from news reports ([IT之家](https://www.ithome.com/1/035/646.htm),
  [Crypto Briefing](https://cryptobriefing.com/minimax-rolls-out-m4-model/),
  [Dataconomy](https://dataconomy.com/2026/12/01/stepfun-launches-step-5-with-36-lower-per-task-costs/)). Each passed
  the three turns on every provider that lists it: GLM-5.4 on DMXAPI and AIHubMix over Responses and on UCloud over
  Chat Completions, M4 on all three over Responses, Step 5 on DMXAPI and AIHubMix over Responses. The same pages give
  the windows: GLM-5.4 "Context Length 1M", M4 "a 1M token context window" and Step 5 "1M tokens".
- **Considered:** keep a predecessor on a provider beside its successor; test GLM-5.4 on UCloud over Responses.
- **Chosen because:** the rule replaces a predecessor on each provider where its successor qualifies. Each successor
  runs on the protocol on which its predecessor qualified on that provider, so UCloud's GLM stays on Chat Completions.
  None of the three windows is below 1,000,000, so none is declared, and Step 3.7 Flash's 256,000 leaves with it.
- **Applies to:** the GLM, MiniMax and StepFun entries on DMXAPI, UCloud and AIHubMix, and the families `glm-5.4`,
  `minimax-m4` and `step-5`, which replace `glm-5.3`, `minimax-m3.1-flash` and `step-3.7-flash`. Suhe.AI lists
  neither GLM-5.4 nor M4 and keeps GLM-5.2 and MiniMax M2.5.

### New listings of held Gemini lines enter where they pass

- **Rests on:** UCloud lists Gemini 4 Carbon again; it had stopped listing it on November 23. On November 12 it had
  entered there over Chat Completions; this refresh ran it over Responses, the protocol of UCloud's Gemini 4 Neon, and
  did not run Chat Completions. DMXAPI lists SSVIP and ANT channels of Gemini 4 Hydrogen and Gemini 4 Neon. Each
  passed the three turns over Responses; the SSVIP Neon's first turn took 202 seconds.
- **Considered:** leave the channels out until DMXAPI documents its suffixes.
- **Chosen because:** a curated line takes every qualifying channel variant, as the Carbon SSVIP and ANT channels did;
  the exact ID keeps each channel apart in every client, and the label names it.
- **Applies to:** UCloud's `gemini-4-carbon` and DMXAPI's `gemini-4-hydrogen-ssvip`, `gemini-4-hydrogen-ant`,
  `gemini-4-neon-ssvip` and `gemini-4-neon-ant`.

### Amazon and RadixArk enter as vendors with one general family each

- **Rests on:** the rule holds one general family for each other vendor, its most capable generally available model,
  among those a provider lists and that qualify there. [Amazon Bedrock's model
  card](https://docs.aws.amazon.com/bedrock/latest/userguide/model-card-amazon-ergo-1-0.html) gives Ergo 1.0 a launch
  date of December 1, the lifecycle "Active", the model ID `amazon.ergo-1.0` and a context window of "1M tokens", read
  as raw page text. RadixArk released DaisyRose-27B, its first model, with open weights under Apache 2.0, post-trained
  from Qwen3.8-27B; [its model card](https://huggingface.co/RadixArk/DaisyRose-27B) gives "Context length | 262,144
  tokens" and its `config.json` sets `max_position_embeddings` to 262144, both read as raw text. Ergo 1.0 passed the three turns on AIHubMix and UCloud, and
  DaisyRose-27B on AIHubMix, all over Responses, in a second run with the same control.
- **Considered:** leave vendors that the file does not hold to a later refresh; name the Amazon family `ergo-1.0`, as
  AIHubMix lists it.
- **Chosen because:** the rule does not limit the vendors to those the file already holds, as the refresh of November 27
  showed when it ran Agnes and Thinking Machines. A family named `ergo-1.0` makes UCloud's `amazon.ergo-1.0` a variant
  whose derived label ends in "amazon", which the label test refuses; the vendor's own ID gives both providers the plain
  label. DaisyRose-27B belongs to RadixArk, not to Alibaba, whose Qwen4-Max the file holds. Its window is below
  1,000,000, so it is declared as the vendor's integer.
- **Applies to:** AIHubMix's `ergo-1.0` and `daisyrose-27b`, UCloud's `amazon.ergo-1.0`, and the families
  `amazon.ergo-1.0` ("Amazon Ergo 1.0") and `daisyrose-27b` ("RadixArk DaisyRose 27B").

### The other new listings stay out

- **Rests on:** of the 32 IDs listed since November 29, the 14 candidates above (one failed) and three listings of
  two vendors that the file does not hold were run. The rest:
  - Not a general text model: DMXAPI's MAI-Image 2.7 and its Flash, Doubao Seed Audio 1.5 and Seed TTS 3.0; UCloud's
    two ElevenLabs realtime voices; Suhe.AI's Gemini 2.5 Flash Image.
  - Below a model that the file holds for its vendor: AIHubMix's Qwen4 35B A3B (Qwen4-Max) and Mistral Nemo (Mistral
    Large 3); DMXAPI's `gpt-5.6-luna-cdx` (the GPT-6 lines); UCloud's `deepseek-v4.1-flash-sg`, a regional channel of a
    model whose dated successor the file holds.
  - A preview: DMXAPI's Xing 4.1 Preview.
  - A vendor left out by decision: DMXAPI's Spark X2.6 (iFlytek, as recorded on October 27).
  - No developer named: AIHubMix's two free Flint listings.
- **Considered:** run every new listing.
- **Chosen because:** none of these could enter under the rule whatever its cell showed.
- **Applies to:** the qualification record, which names each.

## Risks / Trade-offs

- **One run per cell.** `glm-5.4-guan` answered HTTP 400 that the model always thinks and takes only low, high or
  max reasoning, in a cell that runs Hermes with `--reasoning medium`; the request that Hermes sent is not recorded.
  It may pass at another effort. It stays out because it did not qualify, not because of what a client would send.
- **Dates from news reports.** The release dates are not from the vendors' pages; availability rests on those pages
  and on the passing cells, not on the dates.
