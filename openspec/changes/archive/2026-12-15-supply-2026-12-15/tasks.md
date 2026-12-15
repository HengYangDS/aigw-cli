- [x] 1.1 Pin `glab` 1.139.0 in `.config/mise/config.toml`, then relock with
      `mise lock`. Done when the config names 1.139.0, the lock carries it with
      its checksum, and `mise install --locked` succeeds. The edit is made only
      after 2026-12-15T03:02:15Z, its publisher's age.
      Evidence: config and lock updated, `mise install --locked` passed on commit b85987cf0.
- [x] 1.2 Move `prettier` to 3.10.3 in `package.json` and `package-lock.json`.
      Done when both files name 3.10.3 and `npm ci` succeeds. The edit is made
      only after 2026-12-15T03:00:08Z, its publisher's age.
- [x] 1.3 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry names the two moved rows and the two held ones with their classes.
- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts.
      Evidence: head b85987cf0, 95.45% (22995/24090), check s15 passed 2026-12-15T03:27:48Z.
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered.
      Evidence: review of range bed2a8a40..b85987cf0 completed 2026-12-15; sole finding
      (24 `checksum_source` lines not documented) answered in design.md Decisions and CHANGELOG.
