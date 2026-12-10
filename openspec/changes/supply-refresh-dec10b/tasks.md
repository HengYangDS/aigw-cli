## 1. Pin

- [x] 1.1 Move `nativeClients.codex` to 0.175.0 in the CUE authority and regenerate the pipelines. Done when `tools/ci project --check` reports no drift and every projection that names the pin names 0.175.0: the regenerated GitHub `verify.yml` names `--codex 0.175.0` in both native jobs and `project --check` agreed. The GitLab pipeline names no client pin: its native jobs run `ci native --platform … --from-env` and provision clients only when `AIGW_NATIVE_CLIENTS=true` selects `--clients`, so this Change left `.gitlab-ci.yml` unchanged.
- [x] 1.2 Check AIGW's `-c` overrides against Codex 0.175.0's frozen key list and run a real client check. Done when the four keys are on the list and `aigw check codex --depth client` passes: all four are on `legacy_fields.rs`, and the check passed at 11:35 with `codex-cli 0.175.0`.

## 2. Verification

- [x] 2.1 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass: check rt rc0 at 12:04:04 on `98013b28`, statement coverage 95.44% against the 95.00% floor, and its dependency-policy step `dependencies:check=0`.
