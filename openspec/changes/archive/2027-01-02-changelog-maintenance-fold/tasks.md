## 1. Fold

- [x] 1.1 Fold the `0.3.3`, `0.3.4` and `0.3.5` sections into `0.4.1` by category, newest section first.
      Done when `CHANGELOG.md` has no `0.3.3`, `0.3.4` or `0.3.5` heading, the ten items appear in `0.4.1`'s
      `Added` and `Fixed` categories, and `go run ./tools/release validate-changelog` passes. (Met 2027-01-02:
      `CHANGELOG.md` has no `0.3.3`, `0.3.4` or `0.3.5` heading; the ten items sit in `0.4.1`'s `Added` and
      `Fixed` categories; `go run ./tools/release validate-changelog` exits 0; `ethos lane format --check`
      passes.)

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head. (Met 2027-01-02: the check gate set passed in the full proof at lane head `3124d8bf4`.)
- [x] 2.2 The full proof on the lane head passes. (Met 2027-01-02: full proof pass at lane head `3124d8bf4`.)
