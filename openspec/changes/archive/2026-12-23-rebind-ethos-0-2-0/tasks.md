# Tasks: Move the ETHOS Pin to 0.2.0

## 1. Pin, lock and runtime

- [x] 1.1 Move the `github:HengYangDS/ethos` pin in `.config/mise/config.toml` to `0.2.0` and regenerate
      `.config/mise/mise.lock` with native `mise lock`; the three platform checksums match the release.
      Evidence: `mise lock` reported 63 targets checked and pruned the stale beta.18 entry; lock diff moves
      version, specifiers, three checksums, URLs and API URLs to `v0.2.0`; the checksums equal the digests
      of the three release assets read from the GitHub release.
- [x] 1.2 Select the installed 0.2.0 runtime for this host's repository family with `ethos hook install --runtime`,
      and resolve the new lock with `mise install --locked`.
      Evidence: `ethos/runtime/CURRENT` in the Git common directory names `2e61104b…`, and `ethos --version`, which
      reports the selected runtime, prints `ethos 0.2.0 (0.2.0; 4521849e0182; OpenSpec 2.3.0)`. 0.2.0 was already in
      the host's Mise store, so `mise install --locked` reported 22 of 22 tools installed and downloaded nothing.
- [x] 1.3 Read the 0.2.0 paradigm scan for this repository and record whether `.ethos/profile.toml` needs a
      `[screen]` declaration.
      Evidence: `ethos lane repair-paradigm --json` under 0.2.0 returned `pass report_only` with 42 findings
      and no `screen-output` or `structured-logging` entry; no `[screen]` modules declared.

## 2. Record and verification

- [x] 2.1 Update the `[Unreleased]` `CHANGELOG.md` bullet to name ETHOS 0.2.0 instead of 0.2.0-beta.18.
      Evidence: `CHANGELOG.md` `[Unreleased]` bullet names 0.2.0.
- [x] 2.2 Obtain the independent review of the pin commit and answer its findings.
      Evidence: the review of `68c30d9f3..9f231d036` approved with four wording findings: the unqualified rollback,
      a host fact in `CHANGELOG.md`, the runtime evidence of 1.2, and the stale release named by `history-rebuild`.
      All four are answered, the last in a commit of that Change. A second read asked for task 2.3 back, and the
      third approved `68c30d9f3..be90995a0`.
- [x] 2.3 Run `mise run check`, which includes every package's tests, in a host-admission ticket on the head that
      holds the reviewed text, and record its head and result.
      Evidence: passed on `be90995a0` under ticket `check-ethos020-3` (admitted 2026-12-23T09:28:02Z, released
      09:39:34Z, exit 0); statement coverage 95.14% (24457/25707, required > 95.12%); `dependencies:check` passed.
