## Why

`team-file-generation` made `manifests/team.toml` a generated file. Its specification requires the declaration to name
"each window override with its source", the projection to carry a model's window, and verification to report a model
whose projected window differs from the one its qualification recorded. The implementation carries none of it: the
declaration has no window, `tools/team build` emits no `context_window`, and the file it produces declares no window
at all.

The consequence reached the pre-tag acceptance of 0.18.0. 0.17.0's file declares nine windows over seven families; the
generated file declares none, and the native client journey stops at once: `manifests/team.toml declares no context
window for a model of dmxapi that Hermes lists`. Every model then falls back to the 1,000,000-token default, above
what those vendors document and different from what 0.17.0 shipped.

## What Changes

- `manifests/curation.toml` names each family's declared window and its source, for the seven families whose vendor
  documents a window below the default: Ernie 5.1 128,000; MiniMax M2.5 204,800; Cohere Command A 256,000; Mistral
  Large 3 256,000; Solar Pro 4 512,000; Grok 4.7 500,000; DaisyRose-27B 262,144.
- `tools/team` refuses a declared window at or above the default, a window without a source, and a source without a
  window.
- `tools/team build` emits `context_window` from the declaration, so the rebuilt `manifests/team.toml` declares the
  same nine windows that 0.17.0 shipped.
- The `[0.18.0]` changelog entry states that the generated file keeps the declared windows.

Out of scope: any released version's file, the qualification records, and the windows of families whose vendor
documents the default or more.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `team-file-generation` and `shipped-team-file` already require this, so the Change makes the implementation
conform and declares `skip_specs: true`.

## Impact

`manifests/curation.toml`, `manifests/team.toml`, `tools/team` (the declaration's type, its validation and the
derivation), its tests, and one sentence of `CHANGELOG.md`. No product code.
