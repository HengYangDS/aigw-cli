- [x] 1.1 Pin `ghcr.io/renovatebot/renovate` 45.32.2 with its manifest digest
      in `.config/mise/config.toml`, and put that image in the local store.
      Done when the config names the version and digest, the store holds it,
      and `mise run dependencies:check` exits 0. Done: digest
      `sha256:4947fcc4…`, `docker pull` at 13:32Z, and both dependency gates
      exit 0 against it.
- [x] 1.2 Move `nativeClients.codex` to 0.177.4 and `nativeClients.claude` to
      2.1.346 in `.config/ci/pipeline.cue`, then regenerate the peer workflows
      from that graph. Done when the graph names the versions, the generated
      workflows carry them, and the dependency gate exits 0. Done:
      `.github/workflows/verify.yml` is the only projection that changed.
- [x] 1.3 Move `nativeClients.hermes` to v1.0.3: commit
      `0d1146454c1f98757ec420f14ab480c29dc8367e` and the tag comment, with the
      installer digest unchanged. Done when the graph names the commit and the
      digest equals `scripts/install.sh` at that tag. Done: both tags hash to
      `834210f0…aa39`.
- [x] 1.4 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry names the four rows and the held newer Renovate release. Done.
- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts. Done on
      `afad862b`: exit 0, 95.45% (22995/24090 statements), `dependencies:check`
      0, queued 2026-12-14T13:37:03Z and released 13:43:55Z. Re-run on the
      a later head `b0d472f48` after the task records: exit 0, the same counts,
      queued 14:13:58Z and released 14:20:10Z.
- [x] 2.2 Run `mise run native` on the lane's committed tree under one host ticket. Done
      when it exits 0 and this task names the head and the platform it measured.
      Done on `48602fa5` under darwin: exit 0, 62 test packages reported ok,
      statement coverage 95.45% (22995/24090), queued 2026-12-14T13:54:04Z and
      released 13:57:08Z. The product journey runs against client fixtures, so
      this run did not call the clients installed on this host; the pinned
      clients are measured by GitHub's `--clients` native jobs, which task 2.4
      reads. The first run on the same head reported the same record; this
      rerun captured the child's exit status.
- [x] 2.3 Read one independent review of the whole Change over its committed
      range. Done when a receipt covers the range and its findings are answered.
      Done: an independent reviewer read the change in three passes over
      `68a9b0caa..0f9e6cc75` and passed it; its findings, including the
      GitLab-installation and Renovate-job claims, are answered in the
      documents. The receipt is `review-r1b.txt`.
- [ ] 2.4 Publish the Change and read the hosted native jobs. Done when
      GitHub's native jobs run with `native_clients=true` and a non-empty
      `baseline_tag`, report green and record Codex 0.177.4 and Claude Code
      2.1.346; GitLab's native job reports its own result, which the client
      pins do not govern.
