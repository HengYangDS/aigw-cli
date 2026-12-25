## 1. One Store interface

- [x] 1.1 Extend `secret.Store` with `Observe`, `List`, `Unused`, `ReadOnly`, `View`
      and `EnvironmentVariables`, implement them through `scopedView` and every
      backend, and remove the free functions. Evidence: methods in
      `internal/secret/store.go` and `scoped.go`; the free functions are gone.
- [x] 1.2 Move the preview stand-in into `secret.PresumedTokens` and use it in
      `synchronization`. Evidence: `internal/secret/presumed.go`;
      `internal/app/synchronization/preview.go` calls `secret.PresumedTokens`.
- [x] 1.3 Update callers and test doubles to the interface. Evidence: tests of
      `internal/app`, `internal/adapter`, `internal/cli` and `internal/secret`
      passed, 32 packages ok.

## 2. Verification

- [x] 2.1 Run tests for the secret package and every affected package, then the
      repository check on the lane head under one host ticket. Evidence: ticket
      `check-storecheck3` on code head `e53b6f5e2`, rc=0, statement coverage
      95.13% (24505/25760), required > 95.12%; log
      `build/ethos/claude-210a1fe7/check-storecheck3.log`.
- [x] 2.2 Record an independent review of the Change and answer its findings.
      Evidence: `build/ethos/claude-210a1fe7/review-secret1.txt` covers
      `d95ece7a9..e53b6f5e2`; reviewer verdict accept with one design wording
      finding and four nits, answered in `e53b6f5e2`.
