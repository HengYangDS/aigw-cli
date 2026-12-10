## 1. Declaration

- [x] 1.1 Pin `hermes.commit` `2e0157dd930767521e3f9ed1a7f61a7b59a0576d` // v1.0.0 and `hermes.installer`
      `834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39`. Completion: `go run ./tools/ci project --check`
      reports no drift and the generated projections name the new commit.
- [x] 1.2 Update `CHANGELOG.md`. Completion: the added line names the release and the evidence that admits it.

## 2. Acceptance

- [x] 2.1 `mise run native` passes on the lane head: the Go analysis gate and the `native_resource_acceptance`
      suite with race detection. Completion: rc0 with no FAIL in the run's JUnit.
- [x] 2.2 `mise run check` passes on the lane head. Completion: rc0 on `f48ce38d8` at 2026-12-10T13:17:31Z,
      statement coverage 95.44% (22967/24064), required > 95.00%.
