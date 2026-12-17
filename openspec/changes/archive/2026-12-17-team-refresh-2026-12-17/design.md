# Design: Team File Refresh, 2026-12-17

## Context

Three files make the shipped team file, and only the middle one is written by
a person:

| File                              | Writer               | What it holds                                                                                                 |
| --------------------------------- | -------------------- | ------------------------------------------------------------------------------------------------------------- |
| `manifests/team-observation.toml` | `tools/team observe` | What each provider's authenticated catalog listed, per protocol, at `observed` (2026-12-17T07:03:56Z)         |
| `manifests/curation.toml`         | a person             | Which family each curated line holds on each provider, on which protocols, and the per-client recommendations |
| `manifests/team.toml`             | `tools/team build`   | The derived, shipped file (version 9, 109 model entries)                                                      |

## Observation

`go run ./tools/team observe --aigw /opt/homebrew/bin/aigw` read the four
declared providers at 2026-12-17T07:03:56Z and wrote
`manifests/team-observation.toml`. The installed release is used because the
dev binary cannot read the Keychain items it stored, as in the 2026-12-15
refresh.

| Provider | Listed | Added                                                                                                                                                                                               | Removed                                                                                        |
| -------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| dmxapi   | 582    | `DMXAPI-cls-5-5`, `deepseek-v4.1-flash-1214`, `gpt-6-sol-ssvip`, `magi-2`, `v7`                                                                                                                     | `gemini-4-argon`                                                                               |
| ucloud   | 312    | `fin-company-information-search`, `fin-comprehensive-search`, `fin-financial-database-query`, `fin-full-text-retrieval`, `fin-industry-data-search`, `fin-social-media-search`, `gemini-decision-2` | none                                                                                           |
| aihubmix | 630    | `doubao-seed-2-2-turbo`, `muse-ember-1.1`                                                                                                                                                           | `coding-kimi-k3-free`, `k2.6-code-preview-free`, `kimi-for-coding-free`, `muse-ember-1.1-free` |
| suheai   | 126    | `codex-gpt-6.3-astra`, `gemini-nano-banana-2.1`, `gemini-nano-banana-3`, `gpt-6.3-astra`                                                                                                            | `gemini-2.5-flash-image`                                                                       |

No other curated hold matches an added or removed identifier, so the
derivation changes only the entries judged below.

### Lines that moved

- **GPT-6.3 Astra on Suhe.AI.** OpenAI's release notes of 2026-12-11, the
  note the 2026-12-15 refresh read for GPT-6.3 Astra, state the general
  release; what changed is that Suhe.AI's catalog now lists `gpt-6.3-astra`
  and the `codex-gpt-6.3-astra` channel on the Responses protocol. It is the
  successor to GPT-6.2 Astra, which this provider held until the catalog
  listed the newer model. The hold moves to `gpt-6.3-astra` on the Responses
  protocol with `channels = { 'codex' = 'CDX' }` for its codex channel, as
  Suhe.AI declares its other GPT holds; DMXAPI, UCloud and AIHubMix hold the
  same family under their own channel maps. The `gpt-6.2-astra` family loses
  its last hold and leaves the file.
- **DeepSeek V4.1 Flash 1214 on DMXAPI.** DeepSeek's API changelog of
  2026-12-14, cited by the 2026-12-15 refresh, says the model was updated to
  DeepSeek-V4.1-Flash-1214. DMXAPI's catalog now lists that build beside
  1017; the 1214 build is already held on UCloud and AIHubMix, so DMXAPI's
  hold moves from `deepseek-v4.1-flash-1017` to `deepseek-v4.1-flash-1214`
  on Responses and the 1017 family leaves the file. Suhe.AI keeps its
  undated `deepseek-v4.1-flash` hold.
- **Gemini 4 Argon on DMXAPI.** DMXAPI no longer lists the plain
  `gemini-4-argon`; its `gemini-4-argon-ssvip` channel remains. The
  declaration is unchanged; the derivation drops the plain entry and keeps
  the SSVIP channel.

### Models that stay out

- `doubao-seed-2-2-turbo` (AIHubMix): ByteDance's Seed 2.2 Turbo tier,
  announced 2026-12-16, is priced at half the Pro tier (¥3 / ¥15 per million
  input / output tokens against Seed 2.1 Pro's ¥6 / ¥30). The curated Doubao
  line holds the most capable generally available model, Seed 2.1 Pro
  260915, on DMXAPI and UCloud; no provider holds a Turbo-tier family, and
  the owner has named no new line.
- `muse-ember-1.1` (AIHubMix): a small efficiency-tier Muse model below the
  curated `muse-spark-1.3`.
- `magi-2` and `v7` (DMXAPI): Sand AI MAGI-2 and PixVerse V7, both
  video-generation models.
- `gemini-nano-banana-2.1` and `gemini-nano-banana-3` (Suhe.AI): image
  models.
- `gemini-decision-2` (UCloud): Google's decision model, which returns
  probability scores rather than generated text.
- `fin-*` (UCloud): six financial search and retrieval tools, not chat lines.
- `DMXAPI-cls-5-5` (DMXAPI): a DMXAPI-only identifier with no vendor
  counterpart, like the uncurated `DMXAPI-cls-5`; no curated line holds it.
- `gpt-6-sol-ssvip` (DMXAPI): a channel of the superseded GPT-6 Sol line;
  the curated line holds GPT-6.2 Sol.
- The removed `coding-kimi-k3-free`, `k2.6-code-preview-free`,
  `kimi-for-coding-free`, `muse-ember-1.1-free` and `gemini-2.5-flash-image`
  were uncurated free or image entries.

## Goals / Non-Goals

**Goals.** Re-read the four providers' catalogs, then move a line only where
the vendor's release notes state a newer model is generally available and the
provider lists it and it qualifies.

**Non-Goals.** No change to a provider's endpoint, Token or balance source. No
new curated line unless the owner names one. No change to the product's code.

## Decisions

The observation is a fact about a catalog at a time, not a decision. A model
that appears in it does not enter the team file until the vendor's own release
notes say it is generally available, which is what the accepted scenario "A
newer model is not generally available or not qualified" asks. I read those
notes before touching `curation.toml`, and where a catalog lists a model the
vendor has not made generally available, the line stays.

A provider whose Token is missing or refused cannot be observed. Its record
keeps the previous observation rather than an empty list, and the design names
the provider: an empty catalog would read as "the provider lists nothing",
which is a different fact from "we did not look".

`tools/team build --check` proves the shipped file is exactly the derivation of
the record and the declaration; `tools/team verify` reports models the file
holds that the record no longer lists or that have not qualified.

## Verification

`go run ./tools/team build --check` before and after the build; `go run
./tools/team verify`; the repository's own `mise run check`, whose tests fail
while one provider holds two families of one curated line. The moved refs are
qualified with `tools/team qualify`: the check resolves the model from the
installed configuration, so it runs the installed `aigw` with `HOME` pointing
at a temporary home whose copy of the configuration carries the new team file.

## Risks / Trade-offs

- Removing a family from a provider is visible to anyone who applies the file.
  The accepted scenario "The owner names a curated vendor's families" allows a
  line the owner no longer names to leave; a line that merely lost a model on
  one provider keeps its family there until the newer one qualifies, per "A
  provider lists a newer model later than another".
- `tools/team observe` calls every declared provider. A refusal is recorded,
  not retried: an authentication failure is not made to look like a catalog.

## Migration

None. Applying the new file keeps explicit client selections; only the file's
own lines change.
