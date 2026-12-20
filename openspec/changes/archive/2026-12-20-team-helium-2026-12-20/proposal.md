# Gemini Helium and Recommended Primary Models, 2026-12-20

## Why

On 2026-12-20 the owner answered two questions put after the 2026-12-20 team refresh: bring Gemini Helium into
the shipped team file as a curated Google line, and make the recommended primary models follow the curated
table. The owner also confirmed the current Gemini lines are Carbon, Neon and Helium.

Google's Gemini API release notes make `gemini-helium` generally available on 2026-12-18, succeeding
`gemini-4-hydrogen`, and mark `gemini-4-argon` deprecated from 2026-12-15, after which it is no longer selectable
in Google AI Studio and its requests route to `gemini-4-carbon`. The acceptance requirement "The shipped team
file keeps one general family per other vendor" asks each Google line to hold its newest generally available
model, and its scenario "A curated line makes a newer model generally available" replaces a line's model with
the successor instead of keeping both. The scenario "The owner names a curated vendor's families" holds one
family for each line the owner names and lets a line the owner no longer names leave the file.

The shipped file recommends GPT-6.2 Sol to Codex and Hermes while the newer curated GPT-6.3 Astra is held on all
four providers; the owner asked the recommendations to follow the curated table.

## What Changes

- Add the `gemini-helium` family to `manifests/curation.toml`, holding DMXAPI (`responses`, with the `ant` channel
  as `ANT`) and AIHubMix (`responses`), the providers whose catalogs list it.
- Remove the `gemini-4-hydrogen` family, whose successor is Helium, and the `gemini-4-argon` family, which is no
  longer a generally available line.
- Change the declared `auxiliary` of `gemini-4-carbon` and `gemini-4-neon` from `gemini-4-hydrogen` to
  `gemini-helium`, the smallest qualified Gemini family.
- Change the `codex` and `hermes` recommendations from `gpt-6.2-sol` to `gpt-6.3-astra`, with DMXAPI as primary
  and UCloud, AIHubMix and Suhe.AI as alternatives in the file's provider order; Claude Code and Claude Desktop
  keep `claude-opus-5-5`.
- Derive `manifests/team.toml` with `tools/team build --strict`, qualify every added model, and record the
  outcome in `CHANGELOG.md` and the qualification evidence.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change applies the accepted requirements "The shipped team file keeps one general family per other
vendor" and "The shipped team file is reviewed and directly usable" and their scenarios "The owner names a
curated vendor's families", "A curated line makes a newer model generally available" and "Every provider that
serves a recommended family is recommended", and changes none of them, so this Change declares `skip_specs: true`.

## Impact

The shipped team file's content changes for anyone who applies it: the Gemini 4 Argon and Gemini 4 Hydrogen
families leave, Gemini Helium enters, and new selections from the file pick GPT-6.3 Astra for Codex and Hermes.
Explicit client selections stay. The released program's behavior does not change: `manifests/team.toml` is data
the product reads, not code it executes.

- **Authority boundary:** the curation declaration is the reviewed human judgement; the observation record holds
  what each provider's catalog listed at 2026-12-20T01:18:21Z; `tools/team build` derives the shipped file from
  the two alone; qualification reads the installed `aigw` release through its own stored Tokens.
- **Non-goals:** any change to the curation format, the observation tool, the qualification rules, the
  recommendations' client set, or the effort-level guidance for daily work beyond the Google row, whose model
  left the file.
