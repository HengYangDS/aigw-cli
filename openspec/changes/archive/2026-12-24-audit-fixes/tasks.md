## 1. Team tool validation

- [x] 1.1 Validate the curation's clients and recommendation client keys in
      `Curation.validate()` and return errors from `admission` and `Derive`. Done when
      a curation with an unknown protocol, an empty or duplicate client identifier, or
      a recommendation for an undeclared client is refused by `ReadCuration` with a
      named error and no panic, and `Derive` returns the same error for a curation
      built directly. Evidence: `tools/team/curation.go` calls `admission(c)` and
      `undeclaredRecommendationClient`; `tools/team/derive.go` calls
      `curation.validate()` first and returns the admission error.
- [x] 1.2 Cover the refusals with tests. Done when `go test ./tools/team` passes with
      cases for each of those malformed declarations. Evidence:
      `TestCurationRefusesMalformedClients` in `tools/team/helpers_test.go`; the tests of
      `tools/team` and `internal/adapter/hermes` passed.

## 2. Deterministic refusals and pointers

- [x] 2.1 Check Hermes `Provider.validate()` fields in a fixed order and cover it with
      a test that a provider missing endpoint and credential command reports the
      endpoint first. Done when `go test ./internal/adapter/hermes` passes. Evidence:
      three ordered checks in `internal/adapter/hermes/projection.go`; case "missing endpoint
      and credential command names the endpoint" in `document_helpers_test.go`.
- [x] 2.2 Cross-reference the two version comparators in their comments. Done when
      both comments name the other function and its package. Evidence:
      `internal/adapter/extensions.go` `compareVersions` names
      `internal/program/version.go`; `internal/program/version.go` names
      `internal/adapter/extensions.go`.

## 3. Gates

- [x] 3.1 Run the repository check on the lane head under one host ticket. Done when
      it exits 0 and this task names the head, ticket and coverage. Evidence: head
      `8c8adf0cc`, ticket `check-audit5`, `mise run check` rc=0, statement coverage
      95.15% (24479/25728), required > 95.12%; log
      `build/ethos/claude-210a1fe7/check-audit5.log`.
- [x] 3.2 Record an independent review of the whole Change and answer its findings.
      Done when the review receipt covers the lane range and its findings are answered.
      Evidence: `build/ethos/claude-210a1fe7/review-audit1.txt` covers
      `ff08c9592..6fb700e1f`; reviewer verdict accept with four nits and one design
      wording finding, all answered in `8c8adf0cc` and `6fb700e1f`.
