## 1. Declaration

- [x] 1.1 Pin `2026.12.7-debian` by index digest as `miseImage` and the macOS
      host's Homebrew Mise digest as `miseMacosArm64ExecutableSHA256` in
      `.config/ci/pipeline.cue`, and write both pipelines with
      `go run ./tools/ci project`. Done when `go run ./tools/ci project --check`
      reports no drift and no generated pipeline names 2026.12.5 or `639553db`.
      The project check exits 0, `git grep` finds neither in `.github`,
      `.gitlab-ci.yml` or `.config/ci`, and the projection tests pass.
- [x] 1.2 Record the macOS preflight's new text digest in
      `.config/ci/retained-steps.toml` (D3). Done when the entry equals the
      SHA-256 of the generated step text, by the computation that reproduces the
      old entry `034f69bf…` from `dev`'s `.gitlab-ci.yml`.
      All six jobs' step text hashes to `9013b14f…`, which the entry names.
- [x] 1.3 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry is in the lane head.

## 2. Verification

- [x] 2.1 Run `go run ./tools/ci check-release-age .` and
      `mise run dependencies:check`. Done when both exit 0.
      Both exit 0 on the tree of the first commit.
- [ ] 2.2 Run `mise run check` on the lane head under one host ticket. Done
      when it exits 0 and this task names the head and the counts.
- [ ] 2.3 Read one independent review of the whole Change by a reviewer that
      has not seen it, and answer each finding in code or in `design.md`.
