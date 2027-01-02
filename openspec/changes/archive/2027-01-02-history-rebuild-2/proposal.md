## Why

Change `history-rebuild`'s record (`id = "history-rebuild"`) was applied on 2027-01-01 and then rolled back. Its
`[transform].hosts` listed twelve names; seven of them are not private addresses under the repository paradigm,
which counts `.local` names only in host position (`//` or `@` before, or `:<port>` after): Go selectors
`label.Local`, `window.Local`, `kept.Local`, `test.local`, `c.local`, `request.Local` and the TOML table name
`marketplaces.local`. The rebuild replaced those identifiers with host markers in eight Go files, so the rebuilt
head did not parse and the full proof failed at `go-static-analysis`. ETHOS's `rebuild_private_address` requires
that nothing reachable from a rebuilt ref names a private address, and the rebuild does not exempt test fixtures:
Change `private-address-fixtures` landed first and writes the four test files' fixture addresses from parts.

A rollback is final for its record id (`rebuild_undone`), so the rewrite needs a new record with a new id.

## What Changes

- Add `openspec/changes/history-rebuild-2/rebuild.toml` with `id = "history-rebuild-2"`, the same ref set and
  dispositions as the first record, and the same transform without the seven identifier-shaped host entries.
  The record's host list holds seven entries, including two private-address hosts that this Change's own text
  names, and the `dev` and `main` refs declare the GitHub peer `ef62bfd28…`. `base` is the pre-rewrite
  `private-address-fixtures` commit `cffad1bec97c83d613a91289d29304427801dc36`; its rewritten twin in the
  rebuilt history is `ac7428066c1327c1bd42ec4d8ebe96890bb2222e`.
- Apply that record with `ethos lane repair-signature --rebuild`, rewriting the same original refs into a new
  history.

**BREAKING**: none.

Out of scope: editing or removing the first record, its attempt, result and rollback attestations and its side
repository, which stay as provenance; the CHANGELOG fold for the retired maintenance tags (Change
`changelog-maintenance-fold`); GitHub publication, which re-creates the project after the rewrite.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: the record authorizes a one-time rewrite and changes no
behavior of the product.

## Impact

One new record file under `openspec/changes/history-rebuild-2/`; the refs it authorizes are the same as
`history-rebuild`'s record.
