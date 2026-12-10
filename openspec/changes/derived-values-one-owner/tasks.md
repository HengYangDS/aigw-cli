# Tasks

## 1. Change documents

- [x] 1.1 Read the merged specifications this Change modifies (`auxiliary-models`, `client-adapters`) and confirm each
      retained scenario is restated in the delta or is untouched; `openspec validate derived-values-one-owner --strict`
      passes.
- [x] 1.2 Confirm the delta's new scenarios fail against `2f930ece0`'s behavior: the variant-first case resolves the
      variant today.

## 2. Auxiliary model choice

- [x] 2.1 Add a domain test that resolves a selection whose auxiliary family lists a variant before the family's own
      ID, and asserts the family's own ID; a second test asserts the first variant where the provider lists none.
      Completion: both tests fail on the current code and pass after 2.2.
- [x] 2.2 Choose the auxiliary model by exact family ID first, then configuration order; the resolution reads
      `FamilyModels` once. Completion: 2.1's tests pass, and the existing auxiliary tests still pass.
- [x] 2.3 Name the rule where a person reads it: the `auxiliary-models` report text and
      `docs/guides/team-file.md`'s `[[families]]` entry. Completion: both say which model wins when a family lists
      several, and `mise run check`'s prose gate passes on them.

## 3. Runtime comparison

- [x] 3.1 Add a parity test: two runtimes equal field by field compare equal, and each field changed alone compares
      unequal. Completion: the test enumerates every `Runtime` field and fails if one is added without a decision.
- [x] 3.2 Replace `Runtime.Equal`'s reflection with an explicit comparison of the route fields, and make
      `familyVariants` return an empty map. Completion: 3.1 passes, and Hermes's and Claude Desktop's
      `ProjectionChanged` tests pass unchanged.

## 4. Provider identity

- [x] 4.1 Add a store test: a decoded configuration's provider read from the map carries its key as `ID`.
      Completion: the test fails before 4.2.
- [x] 4.2 Set `provider.ID = id` in `Config.AppendProvider` and remove the three call-site copies. Completion: 4.1
      passes and no non-test caller writes `provider.ID`.

## 5. Protocol table

- [x] 5.1 Add a test that every protocol in `knownProtocols` resolves an endpoint, is accepted by the catalog
      request check and authenticates with its documented header, read from one table; a fourth unknown protocol is
      refused. Completion: the test passes against the current three switches.
- [x] 5.2 Replace the three switches with one per-protocol table. Completion: 5.1 passes, no switch over
      `EndpointProtocol` remains in the package for these three behaviours, and adding a protocol to the table is the
      only edit for them.

## 6. Close the Change

- [x] 6.1 `mise run check` passes on the exact head, coverage above the policy floor. Completion: rc0 on
      `ed52a6d0f` at 2026-12-10T09:28:06Z, statement coverage 95.44% (22979/24076), required > 95.00%.
- [x] 6.2 `docs/guides/team-file.md`, the `auxiliary-models` delta and the report text agree on the rule.
- [x] 6.3 The Change's design records why the build declarations (release platform matrix, mise platforms, native
      client layouts, Go version) are a separate Change, so the next round starts from that decision.
