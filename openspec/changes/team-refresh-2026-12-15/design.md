# Design: Team File Refresh, 2026-12-15

## Context

Three files make the shipped team file, and only the middle one is written by
a person:

| File                              | Writer                | What it holds                                                                                                 |
| --------------------------------- | --------------------- | ------------------------------------------------------------------------------------------------------------- |
| `manifests/team-observation.toml` | `tools/team observe`  | What each provider's authenticated catalogue listed, per protocol, at `observed` (2026-12-07T05:04:03Z)       |
| `manifests/curation.toml`         | a person              | Which family each curated line holds on each provider, on which protocols, and the per-client recommendations |
| `manifests/team.toml`             | `tools/team build`    | The derived, shipped file (version 9, 110 model entries)                                                      |

## Observation

Read on 2026-12-15 at 02:30:46Z with `tools/team observe --aigw
/opt/homebrew/bin/aigw`: the dev binary cannot read the Keychain items the
installed release stored ("Another program stored provider dmxapi's Token"),
so the observation runs the installed release's `model search`, which reads
the same provider catalogues through the same credential contract. Counts:
dmxapi 578 listed, 10 added, 2 removed; ucloud 305 listed, 9 added, 2 removed;
aihubmix 632 listed, 6 added, 35 removed; suheai 123 listed, none added or
removed.

Two additions move a curated line, and both are the publisher's own stated
general release:

- **GPT-6.3 Astra.** OpenAI's model release notes of 2026-12-11 say "We're
  introducing GPT-6.3 Astra in the OpenAI API for demanding work such as
  coding, analysis, and research", which is the same evidence the Change
  `team-gpt-6-2` of 2026-11-18 used for GPT-6.2 Astra. The catalogues list it
  on dmxapi (plain, CDX, SSVIP), ucloud and aihubmix, and not on suheai, so
  the line moves on those three and GPT-6.2 Astra stays on suheai until that
  catalogue lists its successor, per "A provider lists a newer model later
  than another".
- **DeepSeek V4.1 Flash 1214.** DeepSeek's API changelog of 2026-12-14 says the
  model "has been updated to the latest version DeepSeek-V4.1-Flash-1214" and
  is "now live across Web, App & API": a new build of the declared family, not
  a new family. The catalogues list it on ucloud and aihubmix and still list
  1017 on dmxapi, so each provider keeps the build it lists.

Every other addition stays out, each for a stated reason: `gemini-3.1-pro-preview`
is a preview; `gemini-nano-banana-3` (image), `gemini-3.8-live` (live),
`doubao-seed-audio-1-5-261128` (audio), `happywan`/`happywan-prime` (video) and
`hy-3d-3.6` (3D) are not text lines the file curates; `glm-5.3-free`,
`glm-latest-free` and `muse-ember-1.1-free` are free channels of models the
file already holds at a higher version or does not hold as a line; and
`ling-3.2-air` is a sibling of the declared `ling-3.2-flash` rather than its
successor, since InclusionAI publishes both as 3.2 releases with no statement
that one replaces the other. No curated hold disappeared from any catalogue:
the removals are uncurated entries such as `qwen3-32b` and `DeepSeek-V3.1-Think`.

## Goals / Non-Goals

**Goals.** Re-read the four providers' catalogues, then move a line only where
the vendor's release notes state a newer model is generally available and the
provider lists it and it qualifies.

**Non-Goals.** No change to a provider's endpoint, Token or balance source. No
new curated line unless the owner names one. No change to the product's code.

## Decisions

The observation is a fact about a catalogue at a time, not a decision. A model
that appears in it does not enter the team file until the vendor's own release
notes say it is generally available, which is what the accepted scenario "A
newer model is not generally available or not qualified" asks. I read those
notes before touching `curation.toml`, and where a catalogue lists a model the
vendor has not made generally available, the line stays.

A provider whose Token is missing or refused cannot be observed. Its record
keeps the previous observation rather than an empty list, and the design names
the provider: an empty catalogue would read as "the provider lists nothing",
which is a different fact from "we did not look".

`tools/team build --check` proves the shipped file is exactly the derivation of
the record and the declaration; `tools/team verify` reports models the file
holds that the record no longer lists or that have not qualified.

## Verification

`go run ./tools/team build --check` before and after the build; `go run
./tools/team verify`; the repository's own `mise run check`, whose tests fail
while one provider holds two families of one curated line.

## Risks / Trade-offs

- Removing a family from a provider is visible to anyone who applies the file.
  The accepted scenario "The owner names a curated vendor's families" allows a
  line the owner no longer names to leave; a line that merely lost a model on
  one provider keeps its family there until the newer one qualifies, per "A
  provider lists a newer model later than another".
- `tools/team observe` calls every declared provider. A refusal is recorded,
  not retried: an authentication failure is not made to look like a catalogue.

## Migration

None. Applying the new file keeps explicit client selections; only the file's
own lines change.
