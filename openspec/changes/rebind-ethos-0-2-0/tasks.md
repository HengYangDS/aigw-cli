# Tasks: Move the ETHOS Pin to 0.2.0

## 1. Pin, lock and runtime

- [x] 1.1 Move the `github:HengYangDS/ethos` pin in `.config/mise/config.toml` to `0.2.0` and regenerate
      `.config/mise/mise.lock` with native `mise lock`; the three platform checksums match the release.
      Evidence: `mise lock` reported 63 targets checked and pruned the stale beta.18 entry; lock diff moves
      version, specifiers, three checksums, URLs and API URLs to `v0.2.0`; the checksums equal the digests
      of the three release assets read from the GitHub release.
- [x] 1.2 Run `ethos hook install --runtime <installed 0.2.0 runtime>` for the lane and confirm
      `ethos --version` reports 0.2.0.
      Evidence: `mise exec --locked -- ethos --version` prints `ethos 0.2.0 (0.2.0; 4521849e0182; OpenSpec 2.3.0)`.
- [x] 1.3 Read the 0.2.0 paradigm scan for this repository and record whether `.ethos/profile.toml` needs a
      `[screen]` declaration.
      Evidence: `ethos lane repair-paradigm --json` under 0.2.0 returned `pass report_only` with 42 findings
      and no `screen-output` or `structured-logging` entry; no `[screen]` modules declared.

## 2. Record and verification

- [x] 2.1 Update the `[Unreleased]` `CHANGELOG.md` bullet to name ETHOS 0.2.0 instead of 0.2.0-beta.18.
      Evidence: `CHANGELOG.md` `[Unreleased]` bullet names 0.2.0.
- [ ] 2.2 Run `mise run check` in a host-admission ticket on the Change head and record its result.
- [ ] 2.3 Obtain the independent review of the Change range and record its verdict.
