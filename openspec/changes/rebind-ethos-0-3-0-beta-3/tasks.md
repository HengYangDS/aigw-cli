# Tasks

## 1. Pin and runtime

- [x] 1.1 Move `"github:HengYangDS/ethos"` in `.config/mise/config.toml` from 0.3.0-beta.2 to
      0.3.0-beta.3 and regenerate `.config/mise/mise.lock` with native `mise lock`; done when the
      lock holds 0.3.0-beta.3 with the checksum equal to the release's `SHA256SUMS` and
      `mise lock --check --json` reports no problem. (2026-12-28: `mise lock` wrote the
      0.3.0-beta.3 entry with checksum `1f5bf194…`, equal to the release's `SHA256SUMS`;
      `mise lock --check --json` reported no problem.)
- [x] 1.2 Rebind the repository runtime to 0.3.0-beta.3 with `ethos hook install` and record the
      rollback digest; done when `ethos status --json` reports 0.3.0-beta.3 with no required gap.
      (2026-12-28: `ethos hook install --runtime <0.3.0-beta.3 runtime path> --reason …` selected
      digest `043c1035…` (source commit `0c8543b5`) and wrote the successor receipt; the runtime
      `CURRENT` reads `043c1035…`.)
- [x] 1.3 Record the move under `Unreleased` in `CHANGELOG.md`; done when the repository's format
      check passes. (2026-12-28: the `Unreleased` `Changed` entry names the pin and the runtime
      rebind; `mise run check` passed.)

## 2. Verification

- [x] 2.1 Check the repository on 0.3.0-beta.3; done when `mise run check` passes and
      `ethos prove --readiness --execute` passes. (2026-12-28 on commit `c072daf6d`: `mise run check`
      passed and readiness passed with no gap.)

Workflow follow-up, not tasks: archive, one full proof of the archive head, landing on `dev`,
and the Lane's retirement.
