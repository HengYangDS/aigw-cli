# Projection Equality and YAML Round-Trip

## Why

AIGW decides whether a configuration change reaches a client, and what a
rollback restores, by comparing the client's resolved runtime before and after.
Codex's adapter compares that runtime by listing fields by hand, and the list
omits the retry budgets, the context window, the auxiliary model and the family
variants. A configuration that changes only one of those values for Codex
therefore looks unchanged: a rollback that restores another retry budget
reconciles no Codex file, and inventory and status comparisons can report the
client aligned while its file still holds the old value.

Codex's target path and Hermes's YAML document each keep a second, lossy model
of the file. Codex appends its record suffixes to the configured path, so a
symlinked configuration looks beside the link for its catalog and record while
reconciliation writes beside the resolved file; changing the configured spelling
of a symlink to its resolved path drops the legacy record that still lives
beside the link. Hermes reads a YAML mapping by its literal keys only and
checks anchors only on the section nodes: keys inherited through a merge key are
invisible to ownership, a merge key in the root can make an added section shadow
the inherited one, a user pin that happens to equal the auxiliary route is
claimed as AIGW's, and replacing an anchored value leaves an alias that no
longer reads. Verification and fallback paths in both adapters and in
synchronization carry smaller defects of the same kinds.

## What Changes

- Codex's projection-changed decision compares the whole resolved runtime with
  the domain's equality, beside the listing predicate, so any route value that
  the projection writes triggers reconciliation and reaches a rollback.
- One Codex target-path helper resolves a configured path for the owned catalog
  and its record: the private copy reads the catalog beside the resolved file
  and the record through the record-path rule; merging two spellings of one
  file keeps an existing legacy record beside the link until it is migrated;
  migration is planned and reported as an update.
- Hermes reads and writes YAML through one node model: merge keys are detected
  and inherited managed sections are refused by name; anchors and aliases
  outside managed values round-trip unchanged; an encoded document is decoded
  again before it is returned, so a change that would orphan an alias is
  refused with a named reason; scalar aliases resolve for the threshold
  readers; auxiliary slots resolve the route the user pinned, and a slot that
  yields to the user is never claimed or overwritten; selection-only drift is
  checked without mutating the parsed document.
- Smaller defects in the same three areas are fixed at their owners: Codex
  catalog-reference resolution and ownership-comment consistency, provider
  comment spans, dotted scheduler assignments, CRLF selection removal,
  adoption per-target baselines and unreadable records, live-verification
  diagnostics and notices, producer diagnostics, and copy/verification path
  handling; Hermes withdrawn-plan order check, verification reply comparison,
  gateway sleep bound, relative temporary directory and launch-timeout PID
  handling; synchronization's pending record limited to retained targets,
  protocol resolution from the stored binding, waiting clients' withdrawals and
  the restored-configuration report after a partial snapshot rollback.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-adapters`: client convergence compares the whole resolved runtime so
  every value the projection writes is a change; a configuration edit reaches
  reconciliation and rollback.
- `projection-format`: Codex provider comments between owned assignments and
  dotted scheduler assignments survive projection and withdrawal; a relative
  catalog reference resolves against the configuration's folder; a Hermes
  document with anchors, aliases and merge keys either round-trips or is
  refused with a named reason.
- `auxiliary-models`: a user pin equal to the auxiliary route, a slot inherited
  through a merge key, and a slot whose digest no longer matches the record all
  stay the user's; a scalar alias names the compression threshold.
- `client-chosen-model`: a pending record on a client that drops a file covers
  only the retained files; adoption reconstructs the recorded runtime of the
  file it validates and refuses an unreadable record; a symlinked Codex target
  keeps and migrates its legacy record.
- `model-selection`: a rollback of a retry-budget change reconciles the client;
  a waiting client's dropped file is restored without a program.

## Impact

- `internal/adapter/codex`: `adapter.go` (`ProjectionChanged`,
  `ValidateTarget`), `targets.go`, `reconcile.go`, `catalog.go`, `config.go`,
  `adoption.go`, `live_verification.go`, `modelcatalog/document.go`,
  `producer.go`, `provider.go`, `scheduler.go`, `selection.go`, `extensions.go`,
  `unrecorded.go`.
- `internal/adapter/hermes`: `document.go`, `auxiliary.go`, `auxiliary_plan.go`,
  `selection.go`, `adapter.go`, `adapter_verification.go`,
  `auxiliary_verification.go`, `verification_home.go`, `verification_runtime.go`,
  `gateway.go`.
- `internal/adapter/owned_settings.go`, `internal/adapter/record.go`,
  `internal/adapter/registry.go`: the yield-to-user ownership rule, the record
  scope for withdrawn files, and the waiting-program client list.
- `internal/app/synchronization`: `record.go`, `preview.go`, `selection.go`,
  `transaction.go`.
- Out of scope: the credential store's Token transaction; Claude Code and
  Claude Desktop adapters (their ownership and withdrawal findings belong to
  the separate `adapter-ownership-receipts` change); program lifecycle changes.
