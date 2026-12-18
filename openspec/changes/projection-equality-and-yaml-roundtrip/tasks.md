# Tasks

## 1. Codex projection equality and target path

- [x] 1.1 `codex.ProjectionChanged` compares the whole resolved runtime with
  `domain.Runtime.Equal` beside the listing predicate. Done: a configuration
  change and its rollback that alters only Codex's retry budget each report
  Codex changed and reconcile its provider table, and an equal runtime with
  equal listings reports no change.
- [x] 1.2 One resolved-target rule serves `CopyProjection` for the catalog
  beside the resolved file and the record path; a symlinked Codex config's
  private copy reads the catalog beside the resolved file. Done: a test with a
  symlinked config and a catalog beside the resolved file copies it.
- [x] 1.3 Merging two spellings of one Codex file keeps an existing legacy
  record beside the link; the plan migrates it beside the resolved file and
  reports an update; an unreadable or unexpected legacy record is an error.
  Done: tests cover the migration, the converged-with-pending update action and
  a legacy path that cannot be read.
- [x] 1.4 `ValidateTarget` refuses an executable path given as a Codex
  configuration target. Done: test passes the discovered executable path and
  gets the refusal.

## 2. Hermes YAML document model and ownership

- [x] 2.1 Hermes reads merge-inherited keys for the values AIGW owns, refuses
  a merge key or anchor on a node it must rewrite with a reason naming it, and
  preserves anchors, aliases and merge keys on unrelated keys through encode.
  Done: a document with `&anchor`, `*alias` and `<<` round-trips unchanged, a
  merge key supplying a managed section is refused by name, and an edit that
  would orphan an alias is refused before writing.
- [x] 2.2 Scalar aliases resolve for the compression threshold and the
  compression section may be inherited through a merge key. Done: a threshold
  written as an alias decides `auxiliary.compression` as its scalar does.
- [x] 2.3 `DecideOwnedSetting` keeps an unrecorded slot that equals the desired
  route as the user's under YieldToUser, and the auxiliary reader treats a
  merge-inherited or anchored slot as shared. Done: tests find the slot
  unchanged and unrecorded, and left as the user's.
- [x] 2.4 `onlySelectionDiffers` probes a temporary mapping without mutating
  the parsed root, and a withdrawal transition runs `refuseReorderedModels`.
  Done: tests keep the root comments and refuse a withdrawal whose written
  models are reordered.

## 3. Synchronization

- [x] 3.1 A pending record on a client that drops a file covers only the
  retained files, in `recordsAlone` and in the adapter's record-only plan and
  apply. Done: a client with a retained file and a dropped file whose record is
  unreadable still records the retained file's choice.
- [x] 3.2 A waiting client whose transition drops a file is withdrawn like a
  stopped one and leaves the projected clients. Done: a test drops Hermes's file
  while its program is absent and finds the dropped file restored.
- [x] 3.3 `PrepareSelection` resolves the default protocol from the stored
  binding. Done: a selection without a protocol uses the stored selection's
  protocol after the file followed another one.
- [x] 3.4 A partial snapshot rollback reports the main configuration restored
  when it is. Done: a failed backup restore leaves `ConfigurationRestored` true
  and a failed configuration restore leaves it false.

## 4. Smaller defects

- [x] 4.1 Codex: relative catalog reference resolved against the config
  folder; managed-line removal uses `managedLine`; provider ranges span
  assignments with comments between them kept; scheduler reads by TOML decode
  and writes dotted root assignments without removing a comment-only table;
  CRLF removal as a unit; retained gaps copied once; duplicate provider table
  counted by parsed path; nameless model alias skipped. Done: one test per case
  passes.
- [x] 4.2 Codex adoption: the recorded runtime is reconstructed from the
  target's own observation and an unreadable record is reported rather than
  treated as no record. Done: tests cover two files with different recorded
  models and an unreadable record.
- [x] 4.3 Codex catalog reuse declines when a zero window would drop a
  recorded window override; `tableStop` names a probe setup failure; producer
  repair reuses a recorded table before stopping; live verification classifies
  diagnostics per line and merges item-error notices before response checks.
  Done: one test per case passes.
- [x] 4.4 Hermes: exact `AIGW_OK` comparison; owned auxiliary diagnostic keeps
  its remedy; gateway wait bounded by the deadline; absolute temporary
  directory; a running launch with no PID is not treated as exited; checkout
  path kept as reported and install-record read errors returned. Done: one test
  per case passes.

## 5. Spec

- [x] 5.1 The `client-adapters`, `projection-format`, `auxiliary-models`,
  `client-chosen-model` and `model-selection` deltas state the changed
  behavior with their scenarios. Done: `openspec validate --strict` passes and
  each simulation-merged main specification stays within the 500-line size
  limit.

## 6. Gates

- [x] 6.1 The lane's format check, fast gates and `mise run check` pass at the
  change's head. Done: `check` at ae6fdd31e, statement coverage 95.26%
  (23777/24961), above the 95.00% floor; the commit after it changes this
  Change's own tasks alone.

## 7. Review

- [x] 7.1 An independent reviewer reads the whole range before the archive and
  its findings are answered in code or in `design.md`. Done: `ocr` session
  695735bd-8e63-42ba-8e91-45afd3dd82e5 (23 findings across 37 items)
  answered in 231f0947f and cb2041fbf; fresh agent review
  a336c4801e1f1cc83 answered in cb2041fbf, with the design statements
  corrected there; lint fixes in f3af448f2, Markdown list spacing in
  1ac8886c8, and coverage tests in ae6fdd31e.
