## 1. Pin

- [x] 1.1 Write the pin that `ethos lane repair-paradigm --pin`, run from
      beta.15, plans (D1, D2). Done when the configuration's diff equals the
      plan's pin diff byte for byte, `ethos lane prewrite --patch` admits that
      diff, and no page's front matter changed.
      `fd7595a22`: the config diff equals the plan's `edits[0]` byte for byte,
      `prewrite --patch` admitted it (`prewrite-pin-patch.json`), and the page
      part stays unapplied.
- [x] 1.2 Lock with `mise lock`, the writer's follow-up (D2, D3). Done when each
      ETHOS platform entry's checksum equals the GitHub asset digest and records
      `provenance = "github-attestations"`, the `http:ethos` entry is gone, the
      lock equals what `mise lock` writes from `dev`'s lock under this
      configuration, `mise lock --platform` leaves it unchanged for each lockfile
      platform, and `mise exec -- ethos --version` reads `0.2.0-beta.15`.
      Checksums `a3d4ab95…`, `265bceef…` and `e6a50000…` equal the asset
      digests (`fd7595a22`). The head that answers the second review relocks in
      full: the diff adds 24 `checksum_source` marks and nothing else, equals a
      full lock from `601a8d94a`'s lock, and each platform's relock leaves it
      unchanged.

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

- [x] 3.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts.
      `668959459`: 66 packages pass, none fail, statement coverage 95.45%, and
      `dependencies:check` exits 0.
- [x] 3.2 Read one independent review of the whole Change by a reviewer that has
      not seen it, and answer each finding in code or in `design.md`.
      One reviewer read `601a8d94a..fd7595a22` and reported seven medium and
      seven low findings. Each is answered in `design.md` D1-D5, the spec delta,
      the policy page, the CHANGELOG entry or tasks 1.1 and 2.3. A second read
      of `5708464c7` closed ten, narrowed four and found two more: the resolve
      task's relock and the macOS guest's Mise. The next head answers them in
      D2, D3, D5, Risks, the spec delta, the proposal, the CHANGELOG entry and
      task 1.2. A third read of `b2724bec9` closed both new findings, the
      developer install and the job count, left the ETHOS question and the
      scenario's receipt case partly closed, and found a wrong count, an
      incomplete token list, a missing qualification and consequence of the
      mark, and an imprecise "GitHub API". `e4f4e8206` answers them; a fourth
      read closed all but the SLSA case, a restatement in this task and the
      scenario's route, which the next head answers.
- [x] 3.3 Read the proposal's hosted runs on GitHub and GitLab. Done when both
      pass, or a failure is answered in `design.md` before the Change lands.
      GitHub PR 354 on `668959459`: five checks pass and two are skipped by
      their conditions. GitLab runs none for this head; Risks says why and
      which pipeline runs it first.
