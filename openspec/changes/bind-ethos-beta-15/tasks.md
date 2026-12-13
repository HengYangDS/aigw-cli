## 1. Pin

- [ ] 1.1 Write the pin that `ethos lane repair-paradigm --pin`, run from
      beta.15, plans (D1, D2). Done when the configuration's diff equals the
      plan's pin diff byte for byte, `ethos lane prewrite --patch` admits that
      diff, and no page under `docs/` changed.
- [ ] 1.2 Lock the pin with `mise lock github:HengYangDS/ethos`. Done when each
      platform entry's checksum equals the GitHub asset digest, each records
      `provenance = "github-attestations"`, the `http:ethos` entry is gone, no
      other entry moved, and `mise exec -- ethos --version` reads
      `0.2.0-beta.15`.

## 2. Readers of the key

- [ ] 2.1 Name `github:HengYangDS/ethos` in `.config/ci/pipeline.cue` and write
      both pipelines with `go run ./tools/ci project`. Done when
      `go run ./tools/ci project --check` passes and neither pipeline names
      `http:ethos`.
- [ ] 2.2 Name the new key in `tools/ci/toolchain_test.go`'s probe table and in
      `tools/ci/format_test.go`. Done when
      `TestMiseToolExecutablesMatchDeclaredVersions` and
      `TestFormatGateRunsETHOSFormatOwnership` pass.
- [ ] 2.3 State ETHOS's exemption from the release age in
      `docs/governance/dependency-maintenance.md` (D4), and record the Change in
      `CHANGELOG.md` under `[Unreleased]`. Done when both are in the lane head.

## 3. Verification

- [ ] 3.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts.
- [ ] 3.2 Read one independent review of the whole Change by a reviewer that has
      not seen it, and answer each finding in code or in `design.md`.
- [ ] 3.3 Read the proposal's hosted runs on GitHub and GitLab. Done when both
      pass, or a failure is answered in `design.md` before the Change lands.
