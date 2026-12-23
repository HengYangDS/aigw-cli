# Design: December 23 Team Refresh and UCloud Claude 5.6

## Context

On 2026-12-23 the four curated providers' catalogs were read at 2026-12-23T05:45:13Z with the installed
AIGW 0.19.0. Compared with the 2026-12-22 reading, UCloud added `claude-opus-5-6` and `claude-sonnet-5-6`
and removed `gemini-4-carbon`, `gemini-4-neon` and `LingDT-3.0-flash`; DMXAPI added `DMXAPI-cls-5-5`,
`eleven_v4`, `eleven_v4_turbo`, `gemini-3.8-flash-lite-tts`, `gemini-3.8-flash-tts` and `gemini-4-argon`
and removed two older IDs; AIHubMix removed twelve older OpenAI, preview, audio and free listings,
including the free Nemotron 3 Ultra; Suhe.AI was unchanged.

## Goals / Non-Goals

**Goals:** refresh the shipped team file from the 2026-12-23 observation; drop the Nemotron 3 Ultra
family; qualify UCloud's new Claude 5.6 routes at client depth on Claude Code; record the evidence.

**Non-Goals:** admitting UCloud's Claude 5.6 routes before Claude Desktop tool search is qualified on
them; admitting DMXAPI's Gemini 4 Argon or TTS listings; changing the released program.

## Decisions

1. **Nemotron 3 Ultra leaves.** Its only hold was AIHubMix's free channel, and the refreshed observation
   no longer lists the model.
2. **UCloud's Claude 5.6 routes stay out for now.** Both passed `tools/team qualify --client claude` at
   client depth on Anthropic Messages (2026-12-23T05:50:29Z and 05:50:42Z), but the adapter admission
   contract declares `tool_search` on a model only after a native Claude Desktop session on it. Holding
   them without `tool_search` would turn Desktop host tool search off for every UCloud Claude model
   (Fable 5.2, Opus 5.5, Sonnet 5.5, Haiku 5.5), the reason the November 12 record kept Fable 5.2 out
   until its Desktop session passed. The Claude Opus 5.5 and Sonnet 5.5 families and the
   `ucloud/claude-opus-5-5` alternative therefore stay unchanged.
3. **New DMXAPI listings stay out.** `gemini-4-argon` was deprecated by Google according to the December
   20 evidence; the Eleven and Gemini TTS IDs and `DMXAPI-cls-5-5` belong to no curated family.
4. **Tests follow the retired family.** The shipped-team test drops the Nemotron family from its expected
   set; no other shipped route changed.

## Risks / Trade-offs

- UCloud's Claude Opus 5.6 and Sonnet 5.6 are listed but not in the shipped file until a native Claude
  Desktop session qualifies `tool_search` on them; Claude Code users on UCloud stay on 5.5 meanwhile.
- Removing Nemotron 3 Ultra removes that free route from the shipped file; explicit selections stay.
