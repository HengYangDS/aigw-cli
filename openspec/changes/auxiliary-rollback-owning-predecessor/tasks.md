## 1. Rollback to an owning release

- [x] 1.1 Replace "The previous release keeps every auxiliary setting as written" with "The previous release returns
      the auxiliary settings after a rollback" in the `auxiliary-models` delta. Done when OpenSpec's strict
      validation of the Change passes.
- [x] 1.2 Make the published-predecessor journey require, after the previous release's synchronization and again
      after the newer program's, that neither client holds AIGW's auxiliary model, and make the Hermes test that
      cites the replaced requirement cite the one that governs the record's form. Done when the release tests and
      the Hermes package's tests pass and `go vet -tags client_acceptance ./tools/release/` passes.
