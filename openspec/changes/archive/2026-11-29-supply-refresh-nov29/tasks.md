## 1. Supply

- [x] 1.1 Advance Hermes to v0.23.5 in the CUE authority's `nativeClients` and regenerate the projections. Done when
      `tools/ci project --check` reports no drift.
- [x] 1.2 Read the native client pins in the supply projection test from the CUE authority. Done when the test passes
      and names no version, commit or digest.
- [x] 1.3 Refresh the npm lock under the release age. Done when registry signatures verify and every Change validates
      strictly.
