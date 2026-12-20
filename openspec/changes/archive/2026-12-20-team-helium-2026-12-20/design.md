# Design: Gemini Helium and Recommended Primary Models, 2026-12-20

## Context

Three files make the shipped team file, and only the middle one is written by a person:

| File                              | Writer               | What it holds                                                                                         |
| --------------------------------- | -------------------- | ----------------------------------------------------------------------------------------------------- |
| `manifests/team-observation.toml` | `tools/team observe` | What each provider's authenticated catalog listed, per protocol, at `observed` (2026-12-20T01:18:21Z) |
| `manifests/curation.toml`         | a person             | Which family each curated line holds on each provider, on which protocols, and the recommendations    |
| `manifests/team.toml`             | `tools/team build`   | The derived, shipped file (version 9)                                                                 |

The observation record is unchanged by this Change: `tools/team observe` already wrote the 2026-12-20T01:18:21Z
reading, which lists `gemini-helium` on DMXAPI and AIHubMix and `gemini-helium-ant` on DMXAPI.

## Observation

### Gemini Helium

The owner named Gemini Helium as a curated Google line on 2026-12-20 and confirmed the current Gemini lines are
Carbon, Neon and Helium. [Google's Gemini API release notes](https://aistudio.google.com/docs/changelog), read on
2026-12-20, say on 2026-12-18: "Gemini Helium (`gemini-helium`) generally available (GA)", succeeding
`gemini-4-hydrogen`, with a unified 1M-token context window and a 64K-token per-request default. The observed
catalogs of 2026-12-20T01:18:21Z list it as follows:

| Provider | Listed IDs                           | Protocols listed                           |
| -------- | ------------------------------------ | ------------------------------------------ |
| DMXAPI   | `gemini-helium`, `gemini-helium-ant` | Anthropic Messages, Responses              |
| AIHubMix | `gemini-helium`                      | Anthropic Messages, Responses, Chat        |
| UCloud   | none                                 | none                                       |
| Suhe.AI  | none                                 | none                                       |

The `-ant` suffix is a DMXAPI channel variant of the same family, declared as `ANT` as on the other Gemini lines.

### Gemini lines that leave

- **Gemini 4 Hydrogen.** Google's 2026-12-18 entry says Helium succeeds `gemini-4-hydrogen`, so Helium is the
  newest generally available model of that line. The accepted scenario "A curated line makes a newer model
  generally available" replaces Hydrogen with Helium on the providers that hold the line, DMXAPI and AIHubMix,
  and keeps the line's older model only on a provider that lists no Helium; neither provider lists Hydrogen
  without Helium. Hydrogen leaves the file.
- **Gemini 4 Argon.** Google's release notes of 2026-12-01 and 2026-12-15 mark `gemini-4-argon` deprecated; from
  2026-12-15 it is no longer available to select in Google AI Studio and its requests route to
  `gemini-4-carbon`. The Gemini models page of 2026-12-20 describes Carbon, Neon and Helium and lists Hydrogen
  only in the endpoint table. Argon is no longer a current generally available Google line, so its holds leave:
  DMXAPI's SSVIP channel, UCloud's Chat Completions hold and AIHubMix's Responses hold.

After the change, DMXAPI and AIHubMix hold Carbon, Neon and Helium, and UCloud holds no Gemini family: its
catalog lists the current Gemini lines, but the Carbon and Neon holds were removed on 2026-12-07 because their
models did not qualify on UCloud, and it does not list Helium.

### Auxiliary family

`gemini-helium` follows `gemini-4-hydrogen` as the smallest qualified Gemini family: the release notes describe
Helium as the low-end tier. The team-file reference declares `auxiliary` "on each family of a line that has a
smaller qualified family, and not on the smallest family itself". Carbon and Neon therefore declare
`auxiliary = 'gemini-helium'` in place of `gemini-4-hydrogen`; Helium declares none.

### Recommended primary models

The owner asked on 2026-12-20 that the recommended primary models follow the curated table. The file declared
`gpt-6.3-astra` on DMXAPI, UCloud, AIHubMix and Suhe.AI since the 2026-12-15 and 2026-12-17 refreshes, while
Codex and Hermes recommended the older `gpt-6.2-sol`. Both clients now recommend `gpt-6.3-astra`, with DMXAPI as
primary and UCloud, AIHubMix and Suhe.AI as alternatives in the file's provider order. Codex names DMXAPI's CDX
channel and Suhe.AI's `codex-` CDX channel, as it did for Sol; Hermes names the Responses protocol. Claude Code
and Claude Desktop keep `claude-opus-5-5`, the recommendation the owner's own Claude configuration uses.

## Goals / Non-Goals

**Goals:**

- The curated Gemini lines are Carbon, Neon and Helium, each holding its newest generally available model on
  every provider that lists it and where it qualifies.
- Every client's recommended primary model is the newest curated model of its vendor line that every provider
  serves, with every provider that serves that family recommended in file order.
- The shipped file is derived, not hand-edited.

**Non-Goals:**

- Adding any other vendor line, changing the curation schema, observations, qualification rules or the
  recommendations' client set.
- Changing the daily effort-level guidance of another vendor; the Google row of the rollout guide names
  Gemini 4 Neon, its new daily main line, with the thinking levels Google's model page lists.

## Decisions

### File Helium as a new family that replaces Hydrogen

- **Rests on:** Google's 2026-12-18 release-notes entry, the accepted scenario "A curated line makes a newer
  model generally available", and the repository test
  `TestTeamManifestKeepsOneFamilyPerCuratedLine`, which rejects two families of one line or a curated family that
  names no line.
- **Chosen because:** every successor family in this file is named after its model ID (`gpt-6.3-astra` after
  `gpt-6.2-astra`), the model IDs are `gemini-helium` and `gemini-helium-ant`, and the line test must recognize
  `gemini-helium` as the Helium line so that Hydrogen cannot sit beside it.

### Hold Helium on DMXAPI Responses and AIHubMix Responses

- **Rests on:** the observed protocols above, the holds of the other Gemini lines (DMXAPI on Responses with its
  channel variants declared; AIHubMix on Responses), and `tools/team qualify`, which runs the installed `aigw
  check` against the derived model and records the result.
- **Chosen because:** DMXAPI's Gemini lines are held on Responses, and AIHubMix's newest Gemini lines Carbon and
  Neon are held there on Responses; a Responses hold that fails qualification falls back to AIHubMix's Chat
  Completions, which is the protocol Hydrogen used there. Qualification on 2026-12-20 passed on all three
  routes on the Responses protocol, so AIHubMix keeps the Responses hold.

### Recommend GPT-6.3 Astra to Codex and Hermes

- **Rests on:** the owner's instruction of 2026-12-20, the curated holds of `gpt-6.3-astra` on all four
  providers, and the repository tests `TestTeamManifestRecommendsEveryProviderThatServesTheFamily` and
  `TestTeamManifestRecommendsProvidersInTheFilesOrder`.
- **Chosen because:** all four providers serve the family, so the primary is DMXAPI and the three alternatives
  are UCloud, AIHubMix and Suhe.AI in file order; the rejected alternative of keeping GPT-6.2 Sol leaves the
  recommendation on an older model than the curated table's newest.

## Risks / Trade-offs

- Anyone who applies the file sees Gemini Helium instead of Gemini 4 Hydrogen and loses new selections of Gemini
  4 Argon. Explicit client selections of a replaced or removed model stay, as the accepted scenario requires;
  only new selections from the file change.
- UCloud holds no Gemini family after this change, so a member who holds only a UCloud Token selects no Gemini
  model from the file. Carbon and Neon on UCloud were already unqualified and not held.
- The observation is a point-in-time reading at 2026-12-20T01:18:21Z; a model a provider lists later is the next
  refresh's work.
- The qualification record is local and untracked; the historical entries that have no local record stay
  unqualified in `tools/team verify`, as in the 2026-12-20 refresh.
