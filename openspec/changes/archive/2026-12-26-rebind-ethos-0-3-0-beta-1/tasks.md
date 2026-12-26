## 1. Pin and shared rule

- [x] 1.1 Move
      (2026-12-26: `mise lock` wrote `lockfile_version = 3` with 21 tools; the ETHOS entry names 0.3.0-beta.1 for linux-arm64, linux-x64 and macos-arm64 with checksums `729af4f6…`, `a8ae0f5e…` and `9ac841d7…`, equal to the release's `SHA256SUMS`; `mise lock --check --json` reports 63 targets with no problem; `mise install --locked` completed 22 of 22 tools, installing 6.) `"github:HengYangDS/ethos"` in `.config/mise/config.toml` from 0.2.0 to
      0.3.0-beta.1 and regenerate `.config/mise/mise.lock` with native `mise lock`; done when the
      lock holds 0.3.0-beta.1 for linux-arm64, linux-x64 and macos-arm64 with checksums equal to
      the release's `SHA256SUMS` and `mise lock --check --json` reports no problem.
- [x] 1.2 Move
      (2026-12-26: `config.toml` names node 26.15.1, uv 0.14.0, cue 0.18.1, gh 2.108.0, goreleaser 2.20.7, syft 1.58.0, editorconfig-checker 4.1.0 and osv-scanner 2.8.1; `pipeline.cue` names `jdx/mise-action@c722c743…` v5.7.0 and `go run ./tools/ci project` regenerated `verify.yml` and `release.yml`; `mise lock --check --json` passes.) the third-party tools to their latest stable releases admitted by the 24-hour age
      and the CI action pin to its latest release; done when `mise lock --check --json` passes and
      `go run ./tools/ci project --check` reports no drift.
- [x] 1.3 Update
      (2026-12-26: `package.json` and `package-lock.json` name `@fission-ai/openspec` 2.4.2 and `js-yaml` 5.6.1; `go get -u ./...` moved eight required modules (bubbletea v2.4.1, bitset v1.30.2, ultraviolet, x/ansi v0.12.2, x/crypto v0.62.0, go-colorful v1.5.0, go-runewidth v0.0.34, terminfo v1.3.2) and `go get github.com/stretchr/objx@v0.9.0` moved objx; `go mod tidy` left `go.mod` and `go.sum` clean; `mise run check` ran `npm ci` and the Go build with no gap.) the npm dev dependencies and Go modules; done when `package-lock.json` and
      `go.mod` name the new versions and `npm ci` and `go mod verify` succeed.
- [x] 1.4 Apply
      (2026-12-26: `ethos lane repair-paradigm --apply` reported `pass repaired`: the shared derived-measures rule was inserted after the two existing design rules in `openspec/config.yaml`; `ethos status --json` under 0.3.0-beta.1 reports `pass` with no required gap.) `ethos lane repair-paradigm --apply` so `openspec/config.yaml` carries the new
      shared design rule on derived measures and protected outcomes; done when the paradigm
      report has no required gap and `openspec/config.yaml` carries the rule in its design rules.
- [x] 1.5 Rebind
      (2026-12-26: `ethos hook install --root <lane> --runtime <0.3.0-beta.1 runtime> --reason …` selected digest `afc4dcbfc88c333a…` and wrote the successor receipt `0.2.0.json` under `.git/ethos/receipts/runtime-selection/`; `CURRENT` names `afc4dcbf…` and keeps `2e61104b…` (0.2.0) as ROLLBACK; `ethos --version` reads `ethos 0.3.0-beta.1 (0.3.0b1; c007b0881fd4; OpenSpec 2.3.0)`.) the repository runtime to 0.3.0-beta.1 with `ethos hook install` and record the
      rollback digest; done when `ethos status --json` reports 0.3.0-beta.1 with no required gap.
- [x] 1.6 Record
      (2026-12-26: `[Unreleased]` `Changed` has a bullet naming the ETHOS pin 0.3.0-beta.1, the eight tool moves, `jdx/mise-action` v5.7.0, the npm dev dependencies, the Go modules and the derived-measures rule; `ethos lane format --check --json` passes.) the move under `Unreleased` in `CHANGELOG.md`; done when
      `ethos lane format --check --json` passes.

## 2. Verification

- [x] 2.1 Check
      (2026-12-26 on commit `a134eed9b`: `mise run check` passed under host-admission ticket `01798261777406015000-63348`, admitted 13:41:09, released 13:53:24, exit 0; statement coverage 95.13% (24505/25760, required > 95.12%); `ethos prove --readiness --execute` passed with no required gap.) the repository on 0.3.0-beta.1; done when `mise run check` passes and
      `ethos prove --readiness --execute` passes.
