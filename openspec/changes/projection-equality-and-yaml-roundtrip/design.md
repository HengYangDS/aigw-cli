# Design

## Context

The review of 2026-12-17 (`ponytail` and `open-code-review`) found three
lossy second models in the projection path:

- `codex.ProjectionChanged` compares the resolved runtime by listing fields by
  hand and omits the retry budgets, context window, auxiliary model and family
  variants. A configuration change or a rollback that alters only such a value
  is invisible to `sync`, previews, status and rollback.
- Codex keeps a second model of its target path: the configured spelling is
  used directly for the record suffixes, so a symbolic link reads its catalog
  and record beside the link while reconciliation writes beside the resolved
  file, and merging two spellings of one file drops a legacy record.
- Hermes reads and writes YAML by literal keys of a mutable node tree:
  anchors, aliases and merge keys are invisible to ownership and can be lost
  or orphaned on re-encode; selection drift is probed by mutating the tree.

Synchronization adds three defects of the same family: a pending record on a
client that drops a file reads the dropped file's record, a waiting client's
dropped file is never scheduled for withdrawal, and a partial snapshot
restore reports the main configuration as un-restored.

## Goals / Non-Goals

**Goals:**

- Every value a client projection writes is part of the change decision and
  reaches rollback; `ProjectionChanged` and the reconciliation plan agree on
  the domain's equality.
- One resolved-target helper decides where a Codex target's catalog and record
  live; a legacy record beside a link is kept until migrated and the migration
  is an update.
- A Hermes document edits in place in one node model, preserves anchors,
  aliases and merge keys outside owned values, and refuses with a named reason
  a merge key or anchor that an edit would break or shadow.
- A slot the user set, including one equal to the desired route or inherited
  through a merge key, stays the user's and is never claimed or overwritten.
- A pending record and a withdrawal cover only the files a transition keeps
  and drops; a waiting client drops files like a stopped one; a restored main
  configuration is reported as restored when only its backup or checkpoint
  failed.
- The remaining medium and low findings in the two adapters and in
  synchronization are fixed at their owners.

**Non-Goals:**

- A cross-process lock on client files, the credential store's transaction,
  and the Claude Code and Claude Desktop adapters (the separate
  `adapter-ownership-receipts` change).
- In-place preservation of a YAML anchor that sits on a managed value: such a
  value is refused rather than rewritten, because rewriting it would change
  every alias that reads it.
- Adding fields to Hermes's or Codex's published ownership records.

## Decisions

### Codex change detection is whole-runtime equality

Semantic owner: `internal/adapter/codex/adapter.go` (`ProjectionChanged`).
It keeps the binding checks (enabled, credential command, targets) and adds
`!beforeRuntime.Equal(afterRuntime)`, retaining `listingReaches` because the
listed model set is projection input that is not a runtime field. Both
runtimes' `ContextWindow` is zeroed before `Equal`, because a declared window
reaches Codex only through the listing predicate: where AIGW writes no table
that describes the model, no window reaches it. `Equal` is the domain's own
equality, so a new runtime field joins both the projection and its comparison
without a second list. Its `RetryPolicy` comparison now compares each budget's
value rather than `RetryPolicy` structs with `==`, whose `*uint64` fields
compared pointer addresses and would have made two equal cloned policies
unequal. Rollback of a retry-budget change now reconciles Codex, and a client
whose runtime and listing are unchanged still writes nothing.

### One resolved target path for Codex

Semantic owner: `internal/adapter/codex/targets.go`.
`normalizeCodexTargets`, `codexTargetUnion` and `CopyProjection` (private copy
for verification) resolve a target's record and catalog through
`codexRecordPath` and `codexCatalogPath(canonicalSource)`: the record beside
the resolved file, or the legacy record beside the link when only that one
exists, and `codexRecordConflict` when two distinct records exist beside the
two spellings; two spellings of one existing file are one record
(`platform.SameFile`). `mergeCodexRecordPath` applies the same rule when the
union combines two targets that name one file. `codexArtifactsForDesiredState`
plans writing the legacy record at the resolved location and removing the
legacy record, and a converged plan with pending artifacts is reported as an
update rather than already converged.
`codexArtifactsForDesiredState` now returns an error for an unreadable or
unexpected legacy record instead of silently skipping the migration.
`ValidateTarget` refuses an executable path given where a configuration target
belongs.

### Hermes edits one node tree and refuses what it cannot preserve

Semantic owner: `internal/adapter/hermes/document.go`.

- `field` keeps returning a literal mapping value; a new inherited-key reader
  resolves `<<` merge keys (single mapping or sequence of mappings; an explicit
  key wins over a merged one, and in a sequence an earlier entry wins over a
  later one, per YAML merge semantics) for the keys AIGW reads as its own:
  `model`, `providers`, and each auxiliary section/block.
- A merge key or anchor on a node AIGW must rewrite is refused with a message
  naming the key: `model`, `providers` and the `model.*` fields before
  projection; an owned `providers.<id>` entry or its managed fields (`name`,
  `base_url`, `transport`, `key_cmd`, `models`, `discover_models`) when
  supplied through or shared with a merge key or anchor; and, for live
  verification, the policy section and `memory.provider`. Anchors and aliases
  on unrelated keys round-trip through the node tree unchanged. `encode`
  decodes its own output through `parseDocument` before returning it, so an
  edit that would orphan an alias fails with a named refusal instead of
  writing a broken file.
- `decodedScalar` follows an alias to the scalar it names and threshold lookup
  reads a merge-inherited `compression` section; neither is refused.
- Auxiliary slots read their route through the same inherited lookup; a slot
  whose section or block is anchored, an alias, supplied through a merge key or
  holding a merge key is reported as shared and left as the user's. A slot
  with no record entry whose current value already
  equals the desired route is left as it is: only a value AIGW recorded as
  written (digest match) is AIGW's. This is one change in
  `adapter.DecideOwnedSetting` (YieldToUser policy), which `auxiliary_plan.go`
  consumes; its ReplaceForeign behavior is unchanged.
- `onlySelectionDiffers` builds a temporary mapping `{model, providers}` and
  calls `managedBytes` without mutating the parsed root, keeping comments and
  avoiding repeated encodes.
- A withdrawal transition runs the same `refuseReorderedModels` check as a
  projection transition.

### Pending record, waiting clients and the restored-configuration report

Semantic owners: `internal/app/synchronization/record.go` and
`internal/adapter/registry.go`.

- `recordsAlone` and the adapter's `RecordOnly` path restrict the `followed`
  configuration's targets to those retained in `after`, compared with
  `platform.SameFile`; a dropped file's record is never read to decide the
  retained files' record, and a client with no retained target is skipped.
- `Registry` exposes the clients whose files wait for their program
  (`planning` already returns them). Synchronization treats a waiting client
  that drops a file like a stopped one: the client joins `Withdrawn` and is
  planned withdraw-only; a waiting client that drops nothing leaves the
  projection's `Clients`.
- `PrepareSelection` takes the stored binding before resolving the default
  protocol, so the protocol resolved is the stored selection's.
- After a failed `RestoreSnapshot`, `applyProjection` reads the current
  snapshot and reports `restored` from whether the main configuration equals
  its preimage; a failed backup or checkpoint restoration is still reported in
  the error but does not make a restored configuration read as incomplete.

### Smaller defects at their owners

Each stays in the file that owns the decision: Codex catalog reference
resolution (relative paths resolved against the config folder) and one
`managedLine` predicate for removal; provider range spans per assignment
(comments between owned assignments stay outside the spans); scheduler reads
by full TOML decode and dotted root assignments written as dotted assignments,
and comment-only tables never removed; CRLF removal as a unit; retained-gap
copy in `withoutCodexExtensions`; duplicate provider table counted by parsed
table paths; adoption reconstructs the recorded runtime from the target's own
observation, refuses an unreadable record, and treats a file as awaiting its
record only when the choice observed across all targets is the selected model
and that file still projects its own recorded runtime; catalog reuse declines
when a zero window would drop a recorded override; `tableStop` reports a probe
setup failure (`tableSetupFix`) rather than a program repair;
`producerRepair` reuses a recorded table before stopping; live verification
classifies diagnostics line by line and keeps native item notices from a
failed turn as well as a successful one; the nameless family alias is skipped.
Hermes: exact `AIGW_OK` reply comparison; owned diagnostic keeps its remedy;
gateway sleep bounded by the deadline; verification home uses an absolute
temporary directory; a running launch with no PID is not treated as exited;
checkout path kept as reported and install-record read errors returned.
`g4b#25` (Hermes `Apply` error path looping `platform.Restore`) was already
fixed by `write-transaction-integrity` (`platform.FailedWrite(err,
receipt.Restore())`) and needs no change here.

## Dispositions

Findings from `ocr` runs `g4b` (codex, hermes, owned settings, synchronization)
and `g3a` (synchronization) are each answered in the code above or by a test
added with the fix; the review task in `tasks.md` records the reviewers and
the commits that answer their findings.

## Risks / Trade-offs

- Hermes YAML round-trip through `yaml/v4` must preserve anchors, aliases and
  merge keys; a test encodes and decodes a document with all three before the
  in-place edit path is trusted.
- Restricting record targets by `SameFile` keeps a file spelled differently as
  retained; `DroppedFiles` uses the same predicate.
- Reporting the main configuration restored when its backup failed changes
  `keptTokens`: a Token is then kept only if `before` names its provider, as
  for any restored configuration.

## Migration Plan

No on-disk format changes: Codex's record keeps its shape and Hermes's record
keeps version 2. A legacy record beside a symbolic link is migrated to the
resolved path by the next update that would write the record; until then it is
read in place.
