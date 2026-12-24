## 1. Team tool validation

- [x] 1.1 Validate the curation's clients and recommendation client keys in
      `Curation.validate()` and return errors from `admission` and `Derive`. Done when
      a curation with an unknown protocol, an empty or duplicate client identifier, or
      a recommendation for an undeclared client is refused by `ReadCuration` with a
      named error and no panic, and `Derive` returns the same error for a curation
      built directly. Evidence: `tools/team/curation.go` calls `admission(c)` and
      `undeclaredRecommendationClient`; `tools/team/derive.go` returns the error and
      refuses undeclared recommendation clients in `addRecommendations`.
- [x] 1.2 Cover the refusals with tests. Done when `go test ./tools/team` passes with
      cases for each of those malformed declarations. Evidence:
      `TestCurationRefusesMalformedClients` in `tools/team/helpers_test.go`; the tests of
      `tools/team` and `internal/adapter/hermes` passed, 408 tests in all.

## 2. Deterministic refusals and pointers

- [x] 2.1 Check Hermes `Provider.validate()` fields in a fixed order and cover it with
      a test that a provider missing endpoint and credential command reports the
      endpoint first. Done when `go test ./internal/adapter/hermes` passes. Evidence:
      ordered slice in `internal/adapter/hermes/projection.go`; case "missing endpoint
      and credential command names the endpoint" in `document_helpers_test.go`.
- [x] 2.2 Cross-reference the two version comparators in their comments. Done when
      both comments name the other function and its package. Evidence:
      `internal/adapter/extensions.go` `compareVersions` names
      `internal/program/version.go`; `internal/program/version.go` names
      `internal/adapter/extensions.go`.

## 3. Gates

- [ ] 3.1 Run the repository check on the lane head under one host ticket. Done when
      it exits 0 and this task names the head, ticket and coverage.
- [ ] 3.2 Record an independent review of the whole Change and answer its findings.
      Done when the review receipt covers the lane range and its findings are answered.
