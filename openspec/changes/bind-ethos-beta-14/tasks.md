## 1. Declaration

- [x] 1.1 Declare `[tools."http:ethos"]` at `0.2.0-beta.14` in
      `.config/mise/config.toml`, with the three platform rows, the release's
      checksums and `bin_path = "ethos/bin"`. Done when `mise exec -- ethos
--version` in this worktree reads `0.2.0-beta.14`.
- [x] 1.2 Lock it with native `mise lock http:ethos`. Done when the lock names the
      same version and three platforms with the declared digests, `mise lock
--check` exits 0, and the lock diff holds no other tool entry.
- [x] 1.3 Record the declaration in `CHANGELOG.md` under `[Unreleased]`.

## 2. Verification and delivery

- [x] 2.1 `mise run check` passes on the lane head. It ran at 0f01a0d84 under a host
      ticket queued 09:55:18 CST: 66 packages ok, no failure, statement coverage
      95.44% (22958/24054) above the 95.00% floor, 5m15s from queue to the log's
      last write.
- [ ] 2.2 Archive this Change, commit, and prove the archived head once with the full
      proof. Done when it reports `proven`.
- [ ] 2.3 Land on `dev` and publish to GitHub and GitLab. Done when both Forges read
      the landed head and their verification runs succeed.
