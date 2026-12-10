# Proposal

## Why

Three of AIGW's derived values have more than one owner, and each can disagree with itself silently. A client's
auxiliary model is picked by the order of the model arrays, which DR-0012 declares to be display order, so reordering
models for a person's reading changes which model does background work. The decision whether a client needs rewriting
compares a whole `Runtime` by reflection, so adding a field to that type silently widens the comparison, and an empty
map beside a nil one can differ. A provider's ID is a field that decoding leaves empty and three call sites fill by
hand on copies.

## What Changes

- **Auxiliary model choice becomes deterministic**: of the auxiliary family's models on the provider and protocol, the
  one whose model ID equals its family ID wins; otherwise the first in configuration order. The rule, the report text
  and the team-file guidance state it.
- **Client rewrite decisions name their inputs**: `Runtime.Equal` compares an explicit set of fields, and the family
  variants map is never nil, so two resolutions that agree always compare equal and a new field cannot join the
  comparison by accident.
- `Provider.ID` gains one writer, `Config.AppendProvider`; the three ad-hoc copies are removed.
- The three per-protocol behaviours (endpoint lookup, catalog request validation, authentication header) read one
  table instead of three switches.
- No command, flag, output field or configuration schema changes. No breaking change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `auxiliary-models`: which model of the auxiliary family a client takes, when several models of that family are
  listed.
- `client-adapters`: when a client's files are rewritten, stated so that an unchanged selection rewrites nothing.

## Impact

`internal/domain` (auxiliary resolution, runtime comparison, provider construction, protocol table) and the tests
that pin them. `docs/guides/team-file.md` states the selection rule. No adapter, CLI, schema or release asset changes;
no migration is required, and an existing configuration resolves as it does today unless it lists the auxiliary
family under two IDs, where it now takes the family's own ID rather than whichever was declared first.
