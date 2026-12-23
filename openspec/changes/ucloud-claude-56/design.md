# Design: UCloud Claude 5.6 and the December 23 Team Refresh

## Context

On 2026-12-23 the four curated providers' catalogs were read at 2026-12-23T05:45:13Z with the installed
AIGW 0.19.0. Compared with the 2026-12-22 reading, UCloud added `claude-opus-5-6` and `claude-sonnet-5-6`
and removed `gemini-4-carbon`, `gemini-4-neon` and `LingDT-3.0-flash`; DMXAPI added `DMXAPI-cls-5-5`,
`eleven_v4`, `eleven_v4_turbo`, `gemini-3.8-flash-lite-tts`, `gemini-3.8-flash-tts` and `gemini-4-argon`
and removed two older IDs; AIHubMix removed twelve older preview, audio and free listings; Suhe.AI was
unchanged.

## Goals / Non-Goals

**Goals:** refresh the shipped team file from the 2026-12-23 catalog observation; hold Claude Opus 5.6 and Claude Sonnet 5.6 on UCloud and move the Claude recommendation's UCloud alternative to 5.6; drop the retired Nemotron family; qualify the two new routes at client depth.

**Non-Goals:** admitting DMXAPI's Gemini 4 Argon or TTS listings; probing the new routes on clients other than Claude Code; changing the released program.

## Decisions

1. **Claude 5.6 replaces 5.5 on UCloud by the per-provider rule.** The owner's rule of 2026-11-18 keeps a
   line's older model only on a provider that lists no successor. UCloud now lists both 5.6 models, so its
   holds move to `claude-opus-5-6` and `claude-sonnet-5-6` on Anthropic Messages with `tool_search`. The
   Claude Opus 5.5 and Claude Sonnet 5.5 families had UCloud as their only holder and leave the curation.
2. **The UCloud recommendation alternative moves to 5.6.** Claude and Claude Desktop keep
   `dmxapi/claude-opus-5-6` as primary; the UCloud alternative becomes `ucloud/claude-opus-5-6` so a UCloud
   Token still configures Claude on the newest Opus.
3. **The Nemotron 3 Ultra family leaves.** Its only hold was AIHubMix's free channel, and the refreshed
   observation no longer lists the model.
4. **New DMXAPI listings stay out.** `gemini-4-argon` was deprecated by Google according to the December 20
   evidence and is not admitted; the Eleven and Gemini TTS IDs and `DMXAPI-cls-5-5` belong to no curated
   family. AIHubMix's removed preview, audio and free entries belong to no curated family either.
5. **Qualification uses a temporary home.** The installed AIGW 0.19.0 reads the Keychain Tokens and applies
   the rebuilt team file in a temporary home that links `Library/Keychains`; `tools/team qualify` then
   probes each new route at client depth.
6. **Tests follow the retired models.** Shipped-team tests in `internal/store` and the desktop tool-search
   test now assert the 5.6 UCloud routes and no Nemotron family; acceptance fixtures that selected the
   retired UCloud 5.5 routes move to the 5.6 routes.

## Risks / Trade-offs

- Removing the 5.5 families removes those routes from the shipped file; explicit selections stay on the
  local configuration, and a UCloud Token now configures Claude on 5.6.
- Qualification proves the two new UCloud routes on Claude Code at client depth; other clients are not
  probed in this refresh.
