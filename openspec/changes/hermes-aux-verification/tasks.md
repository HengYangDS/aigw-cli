## 1. Specification

- [x] 1.1 Write the `client-verification` delta that requires Hermes verification to prove the auxiliary slots that
      AIGW writes. Done when `openspec validate hermes-aux-verification --strict` passes and the lane's archive
      rehearsal reports the merged specification within the size limit.

## 2. The auxiliary probe

- [x] 2.1 Add the embedded probe program and the per-slot probe to `internal/adapter/hermes`, run after the chat probe
      for each slot in the plan's `Written` status with the route that the verification configuration gives it, and
      judge each report in the order of design D4. Done when the package's tests cover a passing slot, a fallback, a
      route elsewhere, an exception, a missing marker, a native warning, a missing report, a timed-out request, a
      user's slot and a selection without an auxiliary model, each failure naming its slot without the planted
      secret, and `go test ./internal/adapter/hermes/...` passes.
- [x] 2.2 Name the proved slots in Hermes's verification scope. Done when a check of a selection with written slots
      prints them, one without prints the scope as before, and `go test ./internal/adapter/... ./cmd/aigw/...`
      passes.
- [x] 2.3 Record the change under Unreleased in `CHANGELOG.md`, since it reaches users of
      `aigw check hermes --depth client`. Done when the entry is there and `./tools/release validate-changelog`
      passes.

## 3. Native client acceptance

- [x] 3.1 Make the fixture provider answer a request that asks for `AIGW_AUX_OK` with it, and add a step to
      `TestNativeClientJourney` that runs `aigw check hermes --depth client` with the team file's auxiliary model
      against the installed Hermes. Done when `TestNativeClientAnswersTheAuxiliaryMarker` passes on every protocol
      under `-tags client_acceptance`, `go vet -tags client_acceptance ./tools/release/` passes, and the step's
      subject is measured against the installed Hermes v0.23.5 as design D6 records; the step's own run belongs to
      the hosted real-client acceptance.

## 4. Local gates and review

- [x] 4.1 Run the lane's commit gates and `mise run check` on the lane head. Done when both pass. Passed at
      05adbc336: gates ok, check=0 with 95.73% statement coverage (2026-12-04 09:27:15).
- [x] 4.2 A fresh review of the whole change by a reviewer who has not seen it. Done when its findings are answered in
      code or in this Change. Reviewed 657723ad8; findings 1–2 closed by b2eec6e2c and 05adbc336, findings 3–6
      answered by d20b6eced and design D4.
- [x] 4.3 Check the operator's Hermes at the `client` depth with the lane's build. Done when it reports the client
      depth with a scope that names the slots that AIGW writes there, or its failure names a slot and the cause is
      recorded in this Change. Passed 2026-12-04 with the signed lane build: exit 0 in 61 s, scope names
      auxiliary.approval and auxiliary.compression; auxiliary.title_generation stays the operator's own value.
