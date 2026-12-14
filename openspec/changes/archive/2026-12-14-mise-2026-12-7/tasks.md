## 1. Declaration

- [x] 1.1 Pin `2026.12.7-debian` by index digest as `miseImage` and the macOS
      host's Homebrew Mise digest as `miseMacosArm64ExecutableSHA256` in
      `.config/ci/pipeline.cue`, and write both pipelines with
      `go run ./tools/ci project`. Done when `go run ./tools/ci project --check`
      reports no drift and no generated file names the old release, image digest
      `4f57f4d4` or macOS digest `639553db`.
      The project check exits 0 on `07441bec5`, `git grep` finds none of the
      three in `.github`, `.gitlab-ci.yml` or `.config/ci`, and the projection
      tests pass.
- [x] 1.2 Record the macOS preflight's new text digest in
      `.config/ci/retained-steps.toml` (D3). Done when the entry equals the
      SHA-256 of the generated step text, by the computation that reproduces the
      old entry `034f69bf…` from `dev`'s `.gitlab-ci.yml`.
      All six jobs' step text hashes to `9013b14f…`, which the entry names.
- [x] 1.3 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry is in the lane head.

## 2. Verification

- [x] 2.1 Read Mise 2026.12.7's publication time against the 24-hour release
      age, and run `go run ./tools/ci check-release-age .`, which checks the
      repository's age settings, and `mise run dependencies:check`. Done when the
      release is older than 24 hours and both exit 0.
      Published 2026-12-12 19:45 CST; both exit 0 on `07441bec5`.
- [x] 2.2 Run `mise run check` on the lane head under one host ticket, once
      the lane is on a `dev` that carries `bind-ethos-beta-15` (D5). Done when it
      exits 0 and this task names the head and the counts.
      On `07441bec5`, based on `601a8d94a`, 65 packages passed and only the
      `http:ethos` version probe failed, as D5 explains. Refreshed onto
      `3769c616` (beta.15), `5ed52e33`: 66 packages pass, none fail, statement
      coverage 95.45%, and `dependencies:check` exits 0.
- [x] 2.3 Read one independent review of the whole Change by a reviewer that
      has not seen it, and answer each finding in code or in `design.md`.
      One read of `07441bec5` found one medium finding, the host binary's origin,
      and seven low ones; the next head answers them in D1, D2, D4, the Risks,
      the Migration Plan, the proposal, this task list and the CHANGELOG entry.
