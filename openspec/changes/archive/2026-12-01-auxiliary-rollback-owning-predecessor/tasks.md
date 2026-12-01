## 1. Rollback to an owning release

- [x] 1.1 Rename "The previous release keeps every auxiliary setting as written" to "The previous release returns
      the auxiliary settings after a rollback" and restate it in the `auxiliary-models` delta. Done when OpenSpec's
      strict validation of the Change passes and the rehearsed archive validates.
- [x] 1.2 Make the published-predecessor journey require both clients' auxiliary settings as they were before the
      candidate wrote them, with no record entry of Claude Code's variable, after the previous release's
      synchronization and after the candidate's; correct the Hermes test comment that described the old behavior.
      Done when the release and Hermes tests compile and pass and `go vet -tags client_acceptance ./tools/release/`
      passes. The journey's rollback step itself runs in the 0.14.1 release lane (design D3).
