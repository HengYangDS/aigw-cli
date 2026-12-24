# Design: Team Refresh, 2026-12-24

## Context

`manifests/team-observation.toml` records the four declared providers' catalogs as read at
2026-12-23T05:45:13Z. `manifests/curation.toml` declares the curated lines and holds, and
`tools/team build` derives `manifests/team.toml` from the two. The refresh follows
`docs/reference/team-file.md`: observe, judge every new or withdrawn entry, edit the curation when a
curated line moves, build `--strict`, qualify moved routes, verify `--strict`, and record the dated
section.

## Goals / Non-Goals

**Goals:**

- The observation record carries a December 24 reading of all four providers.
- Every added or removed identifier is judged, and the curation and shipped team file reflect the
  judgement.

**Non-Goals:**

- Changing the product, its tests or its specifications.
- Adding or removing curated lines beyond what the December 24 observation and vendor release notes
  support.

## Observation

On 2026-12-24, `go run ./tools/team observe --aigw /opt/homebrew/bin/aigw` read all four declared
providers at 2026-12-24T06:43:45Z and wrote `manifests/team-observation.toml`. The installed aigw
0.19.0 is used because it can read the Keychain items it stored. "Listed" counts the unique model IDs
that provider's protocols list together.

| Provider | Listed | Added                                                            | Removed                         |
| -------- | ------ | ---------------------------------------------------------------- | ------------------------------- |
| dmxapi   | 598    | `doubao-seedance-2-6-261215`, `doubao-seedance-2-6-flash-261215` | `DMXAPI-cls-5-5`                |
| ucloud   | 317    | `gpt-live-1.2`                                                   | `gemini-helium`                 |
| aihubmix | 624    | `nemotron-3-ultra-550b-a55b-free`, `toolcall-free`               | none                            |
| suheai   | 131    | none                                                             | `deepseek-v4.1-flash-1214-pcp8` |

### Lines that moved

None. `tools/team build --strict --check` reports no disagreement and `manifests/team.toml` stays
byte-identical.

### Models that stay out

- **`nemotron-3-ultra-550b-a55b-free` on AIHubMix.** The free NVIDIA Nemotron 3 Ultra listing
  returned on all three protocols after the December 23 refresh dropped the family when the catalog
  stopped listing it. Restoring the family to the curation and qualifying it with the installed
  AIGW 0.19.0 in a temporary home that linked the Keychains directory and applied the rebuilt team
  file failed: `aigw check hermes --model aihubmix/nemotron-3-ultra-550b-a55b-free --depth client`
  recorded `endpoint_mismatch`, HTTP 404, "the endpoint has no such path for this protocol" on the
  Chat endpoint. A catalog listing alone does not qualify a model, so the family stays out and the
  curation is unchanged.
- **`toolcall-free` on AIHubMix.** A free serving tier with no curated family.
- **`gpt-live-1.2` on UCloud.** OpenAI's GPT-Live 1.2, a full-duplex real-time voice model (vendor
  coverage read 2026-12-24), not a text-agent model; voice models stay out.
- **Seedance on DMXAPI.** `doubao-seedance-2-6-261215` and `doubao-seedance-2-6-flash-261215` are
  ByteDance Seedance video listings; video models stay out.
- **Removed IDs.** `DMXAPI-cls-5-5` and `deepseek-v4.1-flash-1214-pcp8` were uncurated, and
  UCloud's `gemini-helium` was never held.

## Decisions

1. **The refresh follows `docs/reference/team-file.md`.** Observe, judge, edit the curation only
   when a curated line moves, build `--strict --check`, qualify, verify `--strict`, and record the
   dated section.

## Risks / Trade-offs

- A catalog listing is not a live model or native-client availability guarantee; only unchanged
  curated lines need no new qualification.

## Migration Plan

1. Land this Change on `dev`.
2. The shipped team file ships in the next release from `main`; the owner's configuration already
   applies the December 23 team file, and this refresh changes it only when a curated line moves.

## Open Questions

None.

## Verification

- `go run ./tools/team build --strict --check` and `go run ./tools/team verify` in the lane.
- `mise run check` on the lane head under one host ticket.
