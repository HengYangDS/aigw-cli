## 1. Record

- [ ] 1.1 Write `openspec/changes/history-rebuild-2/rebuild.toml` with `id = "history-rebuild-2"`, `base` at the landed `private-address-fixtures` commit, the first record's ref set and dispositions, and a transform whose hosts are only private addresses.
- [ ] 1.2 `ethos lane repair-signature --rebuild openspec/changes/history-rebuild-2/rebuild.toml --key-stdin --json` reports readiness pass with no gap at the accepted head.

## 2. Verification

- [ ] 2.1 `mise run check` passes on the lane head.
- [ ] 2.2 The full proof on the lane head passes.

## 3. Apply

- [ ] 3.1 `ethos lane repair-signature --rebuild … --apply --authorize --expect-head <head> --backup <bundle> --key-stdin --json` reports `rebuilt`, and the rebuilt head's full proof passes.
