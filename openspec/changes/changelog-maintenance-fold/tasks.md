## 1. Fold

- [x] 1.1 Fold the `0.3.3`, `0.3.4` and `0.3.5` sections into `0.4.1` by category, newest section first
      (2027-01-01: `CHANGELOG.md` has no `0.3.3`, `0.3.4` or `0.3.5` heading; the ten items sit in `0.4.1`'s
      `Added` and `Fixed` categories; `go run ./tools/release validate-changelog` exits 0; `ethos lane format
--check` passes.) done when `CHANGELOG.md` has no `0.3.3`, `0.3.4` or `0.3.5` heading, the ten items appear
      in `0.4.1`'s `Added` and `Fixed` categories, and `go run ./tools/release validate-changelog` passes.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head.
- [ ] 2.2 The full proof on the lane head passes.
