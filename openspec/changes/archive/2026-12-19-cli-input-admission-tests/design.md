## Context

`cli-input-admission` landed on `dev` and on PR #378 as `81865032`. Its `Native Linux acceptance` job runs
`go run ./tools/ci native --platform linux`, which measures statement coverage against
`.config/checks/coverage/policy.toml`: `minimum_statement_percent = 95.0`, `comparison = "greater-than"`. On Linux
the archived head reports 24224 of 25504 statements, 94.98%; the `dev` base `57fc5ef3` reports 24150 of 25420,
95.00%. macOS reports 95.10% on the same head.

Coverage profiles read for the two jobs (`coverage/profile.out` artifacts of runs 50503331250 and 50489820029,
deduplicated by block location) place all 10 new uncovered statements in code that `cli-input-admission` added:
`rollback.go` 78–79 and 82–83, `catalog.go` 43–44, `guided.go` 342–343, `sync.go` 206, `resolve.go` 90, 97–99 and
137–140.

## Goals / Non-Goals

**Goals:**

- Execute every statement that `cli-input-admission` added, so the Linux job clears the 95% floor by the product's
  own code.

**Non-Goals:**

- Lowering or rewriting the coverage policy.
- Covering older uncovered statements.

## Decisions

### Cover the change's own statements instead of the policy floor

- **Rests on:** the coverage readings above. Five statements covered on Linux lift 24224/25504 to at least
  24229/25504 (95.00% displayed, greater than 95.00% true) and leave room for none of the 10 to regress.
- **Considered:** raise the base with unrelated tests; relax the policy; cover the 10 statements.
- **Chosen because:** the 10 statements are the change's own branches, a test for each is small and they sit
  where the behavior is already required.
- **Applies to:** the five test files in the proposal.

### One OpenSpec change for the tests, `skip_specs: true`

- **Rests on:** `ethos lane prewrite` refused the test paths under the archived `cli-input-admission`
  (`openspec_material_path_uncovered`) and named `openspec new change` as the next action.
- **Chosen because:** the accepted behavior is unchanged; the new Change only names what already covers it.

## Risks / Trade-offs

- The new tests sit near a 95% aggregate floor, so a future change that adds uncovered statements can still drop the
  Linux job below it. That is the policy's own behavior, not a defect of this change.
- Contribution across runs is hundreds of statements, so the aggregate moves by small fractions; the listed block
  ranges, not the displayed percentage, are the acceptance here.
