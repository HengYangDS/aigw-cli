## 1. Pin

- [x] 1.1 Write the pin that `ethos lane repair-paradigm --pin`, run from
      beta.15, plans (D1, D2). Done when the configuration's diff equals the
      plan's pin diff byte for byte, `ethos lane prewrite --patch` admits that
      diff, and no page's front matter changed.
      `fd7595a22`: the config diff equals the plan's `edits[0]` byte for byte,
      `prewrite --patch` admitted it (`prewrite-pin-patch.json`), and the page
      part stays unapplied.
- [x] 1.2 Lock the pin with `mise lock github:HengYangDS/ethos`. Done when each
      platform entry's checksum equals the GitHub asset digest, each records
      `provenance = "github-attestations"`, the `http:ethos` entry is gone, no
      other entry moved, and `mise exec -- ethos --version` reads
      `0.2.0-beta.15`.
      `fd7595a22`: checksums `a3d4ab95…`, `265bceef…` and `e6a50000…` equal the
      asset digests; the stale entry was removed by hand, because a tool-scoped
      lock keeps it, and `mise lock --dry-run` then reports nothing to prune.

## 2. Readers of the key

- [x] 2.1 Name `github:HengYangDS/ethos` in `.config/ci/pipeline.cue` and write
      both pipelines with `go run ./tools/ci project`. Done when
      `go run ./tools/ci project --check` passes and neither pipeline names
      `http:ethos`.
      `fd7595a22`; the project check passed again after 2.3.
- [x] 2.2 Name the new key in `tools/ci/toolchain_test.go`'s probe table and in
      `tools/ci/format_test.go`. Done when
      `TestMiseToolExecutablesMatchDeclaredVersions` and
      `TestFormatGateRunsETHOSFormatOwnership` pass.
      Both pass on `fd7595a22`, and again after 2.3's guard.
- [x] 2.3 Set `MISE_LOCKED_VERIFY_PROVENANCE: "false"` for GitLab jobs in
      `.config/ci/pipeline.cue` (D3), add the Renovate rule that leaves the ETHOS
      pin to ETHOS (D4), and make `requireMiseTool` fail on an undeclared name.
      Done when `go run ./tools/ci project --check` and
      `mise run dependencies:check` pass, and the format gate's test fails with a
      misspelt key in a scratch copy.
      Both checks exit 0; with `http:ethos` in a scratch copy the test fails
      with `http:ethos is not a declared Mise tool`.
- [x] 2.4 State ETHOS's exemption from the release age in
      `docs/governance/dependency-maintenance.md` (D4), and record the Change in
      `CHANGELOG.md` under `[Unreleased]`. Done when both are in the lane head.
      Both are in the head that answers the review.

## 3. Verification

- [ ] 3.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts.
- [x] 3.2 Read one independent review of the whole Change by a reviewer that has
      not seen it, and answer each finding in code or in `design.md`.
      One reviewer read `601a8d94a..fd7595a22` and reported seven medium and
      seven low findings. Each is answered in `design.md` D1-D5, the spec delta,
      the policy page, the CHANGELOG entry or tasks 1.1 and 2.3.
- [ ] 3.3 Read the proposal's hosted runs on GitHub and GitLab. Done when both
      pass, or a failure is answered in `design.md` before the Change lands.
