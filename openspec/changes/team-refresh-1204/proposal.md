## Why

The owner asked on 2026-12-04 whether the shipped team file should be updated as well, and to ship it in 0.15.1. The
providers' catalogs of that day were compared with those of November 29 for every line and vendor that the file holds,
on every provider: every model in the file is still listed. Three vendors made a more capable general model generally
available since then: Z.ai opened the GLM-5.4 API on December 2, MiniMax released M4 on December 3 and StepFun released
Step 5 on December 1. Two vendors that the file does not hold released general models that the providers now list:
Amazon's Ergo 1.0 (December 1) and RadixArk's DaisyRose-27B. Each candidate went through the three Hermes turns on the
stock Hermes that CI pins, with a control of DMXAPI's GLM-5.3.

## What Changes

- GLM-5.4 replaces GLM-5.3 on DMXAPI and AIHubMix, on Responses, and on UCloud, on Chat Completions: the protocols on
  which GLM-5.3 qualified there.
- MiniMax M4 replaces MiniMax M3.1 Flash on DMXAPI (`MiniMax-M4`), UCloud and AIHubMix (`minimax-m4`), on Responses.
- Step 5 replaces Step 3.7 Flash on DMXAPI and enters on AIHubMix, on Responses. StepFun gives it a window of 1M, so
  the 256,000 that Step 3.7 Flash declared leaves with it.
- Gemini 4 Carbon enters on UCloud, on Responses.
- DMXAPI's SSVIP and ANT channels of Gemini 4 Hydrogen and Gemini 4 Neon enter, on Responses, labelled as the Carbon
  channels are.
- Amazon enters with Ergo 1.0 on AIHubMix (`ergo-1.0`) and UCloud (`amazon.ergo-1.0`), and RadixArk with
  DaisyRose-27B on AIHubMix, all on Responses. The Amazon family takes the vendor's own ID, `amazon.ergo-1.0`.
  DaisyRose-27B declares RadixArk's window of 262,144; Ergo 1.0 has 1M and declares none.
- Not entering: DMXAPI's `glm-5.4-guan`, which answered HTTP 400 that the model always thinks and takes only low, high
  or max reasoning; the other new listings, which are not a vendor's most capable generally available general model or
  belong to a vendor left out by decision (design.md lists each).
- Suhe.AI keeps GLM-5.2 and MiniMax M2.5: it lists neither successor.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shipped-team-file`: the scenario for a provider's channel-specific model ID names DMXAPI's ANT channel beside CC,
  SSVIP and CDX. The file has held one ANT entry since November 27 and holds three with this refresh.

## Impact

`manifests/team.toml`, the tests that name its families and the replaced models, the accepted `shipped-team-file`
specification, the qualification record and `CHANGELOG.md`. The program does not change; `aigw setup --from manifests/team.toml` takes the new models and keeps
explicit client selections of a replaced one.

- **Not run:** the recommendations name none of these families and are unchanged, so no client check is needed for
  them.
