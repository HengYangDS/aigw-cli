## 1. Pin

- [x] 1.1 Move `nativeClients.codex` to 0.175.0 in the CUE authority and regenerate the pipelines. Done when `tools/ci project --check` reports no drift and both projections name 0.175.0: both pipelines name 0.175.0 and `project --check` agreed.
- [x] 1.2 Check AIGW's `-c` overrides against Codex 0.175.0's frozen key list and run a real client check. Done when the four keys are on the list and `aigw check codex --depth client` passes: all four are on `legacy_fields.rs`, and the check passed at 11:35 with `codex-cli 0.175.0`.

## 2. Verification

- [ ] 2.1 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass.
