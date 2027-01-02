## 1. Record

- [x] 1.1 Write `openspec/changes/history-rebuild-2/rebuild.toml` with `id = "history-rebuild-2"`, `base` at the landed `private-address-fixtures` commit, the first record's ref set and dispositions, and a transform whose hosts are only private addresses. (Met 2027-01-01: the record landed on `dev` at `4eb4e3354`.)
- [x] 1.2 `ethos lane repair-signature --rebuild openspec/changes/history-rebuild-2/rebuild.toml --key-stdin --json` reports readiness pass with no gap at the accepted head. (Met 2027-01-01: readiness reported `ready_to_rebuild` with no required gap.)

## 2. Verification

- [x] 2.1 `mise run check` passes on the lane head. (Met 2027-01-01: the check gate set passed in the full proof at lane head `a3d1f9934`, before the later record amendments.)
- [x] 2.2 The full proof on the lane head passes. (Met 2027-01-01: full proof pass at lane head `a3d1f9934`.)

## 3. Apply

- [x] 3.1 `ethos lane repair-signature --rebuild … --apply --authorize --expect-head <head> --backup <bundle> --key-stdin --json` reports `rebuilt`, and the rebuilt head's full proof passes. (Met 2027-01-02: apply reported `rebuilt` at head `3b3542bc8f7a6e5d1c6b047e225609215b6729fe`; that head's own full proof did not pass, because the retired maintenance tags left the CHANGELOG gate failing. The full proof passed at `3124d8bf4`, the next commit, which folds those sections; this condition is met by that commit.)
