# Design

## Context

The review of 2026-12-17 found that the Claude Code and Claude Desktop adapters accept ownership records and
verification outputs that are weaker than what their consumers rely on (g4a findings 0-11 and g4c findings 0-6,
minus the findings already fixed by `withdrawal-and-uninstall-integrity` and `report-committed-write-failure`).
The settings and profile owners already hold the digest and the original snapshot; the defects are in validation,
comparison and classification at those owners, plus two adapter-wide checks (contract and discovery).

### Survey

`tool-survey "validate origin snapshots, compare verification model, classify client diagnostics per record"` ran
on 2026-12-18 in this lane and found no installed Skill, CLI or library covering origin-snapshot validation,
verification model comparison or per-record diagnostic classification. The fixes land at the existing owners:
`internal/adapter/claude`, `internal/adapter/claudedesktop`, `internal/adapter/verification`,
`internal/adapter/discovery` and `internal/adapter/contract`.

## Goals / Non-Goals

**Goals:**

- An ownership record that lacks any original field is unreadable, and a withdrawal changes no file.
- Claude Code's client-depth check compares the model the session reports with the selected model on both routes.
- Diagnostics are classified record by record, keyed on the declared owned key.
- Claude Desktop keeps the presence and order of profile entries and compares every property of a model entry.
- Inspection, contract checks and discovery behave as their callers rely on.

**Non-Goals:**

- Changing the format of Claude Code's settings state: its reader is strict, so validation is added without a new
  field.
- Adding a cross-process lock or reworking the ownership protocol.

## Decisions

### Origin snapshots are validated at their decoder

Semantic owners: `internal/adapter/claude/settings.go` (`decodeSettingsState`) and
`internal/adapter/claudedesktop/identity.go` (`decodeOwnedState`).

Both decoders parse into a raw view first so that a missing key differs from an explicit `false` or null. Claude
Code requires `original` as an object with `file_existed`, `api_key_helper`, `model` and `environment`, the
environment mapping holding every key in `managedEnvironmentKeys`, and each optional value (`present`, and `value`
when present) shaped as written. Claude Desktop requires `original` with `standard_exists`, `third_party_exists`,
`metadata_exists`, `standard_mode`, `third_party_mode` and `applied_id`. A new optional field `entries_exists` on
Claude Desktop's `original` is accepted absent for existing records; the previous release decodes this record with
`json.Unmarshal` without `DisallowUnknownFields`, so it keeps reading records that carry the new field (see the
`client-adapters` requirement about previous-release records). Claude Code's settings state rejects unknown fields,
so it gains no field. Both decoders also reject a trailing JSON value.

### The reported model is compared on both Claude Code routes

Semantic owner: `internal/adapter/claude/live_verification.go`.

`declaration` takes the expected model string, the selected upstream model on the primary route and the auxiliary
model on the `haiku` alias, so the metadata-warning classification names the model the route should reach. After a
result that does not fail the session, the primary route rejects a nonempty reported model that differs from the
selected one; the auxiliary route keeps its exact comparison. A session that reports no model passes.

### Diagnostics are classified per record

Semantic owner: `internal/adapter/verification/verify.go` and `owned.go`.

`diagnosticRecords` returns the marked lines when any exist, or the whole output as one record. `Diagnostic` checks
every record for an owned key first, so an owned warning fails even after another model's metadata warning. It then
checks each record for the model-metadata warning: the record itself must carry both phrases and name the declared
model, which the failure message names. `matchKey` returns the declared key for a descendant, so messages name the key the adapter declares.
`clientLines` classifies each line before deciding whether to keep it and skips redaction once the line's group is
full, keeping at most the report bound across all three groups and deduplicating across them.

### Claude Desktop keeps entry presence and order and compares every property

Semantic owner: `internal/adapter/claudedesktop/configuration.go` and `profile.go`.

`originalState` adds `entries_exists`, recorded on a new record from the presence of `entries` in `_meta.json`.
`removeProfileEntries` writes `"entries": []` when no entry remains and the array existed originally, and deletes
the key otherwise. `addProfileEntry` leaves the entries untouched when the only owned entry already equals the
desired entry, so a profile the user appended after it stays after it. `selectionChanges` requires one entry with
AIGW's ID whose name matches, and `readManagedProfile` decodes each inference model as a raw key map, accepting only
string-valued `name`, `labelOverride` and `behavesAs` and marking anything else as changed.

### Inspection, verification isolation and restore drift

Semantic owner: `internal/adapter/claude/inspection.go`, `owned_keys.go`, `adapter_verify.go`.

A present `model` that is not a JSON string makes the settings unreadable instead of reporting an empty native
model. `synchronizationRefusal` takes the selected runtime, reads the owned-settings record and runs
`planOwnedSettings` on a clone of the document, so status reports an unreadable record or an outside edit exactly as
synchronization will. `unsynchronizedOwnedSetting` treats a restored setting whose current value differs from the
recorded original as drift. `Verify` passes the previous model (`""` when no model is selected) to
`isolateProjection`, which no longer resolves a zero runtime.

### Contract, discovery and report bound

Semantic owners: `internal/adapter/contract/contract.go`, `internal/adapter/discovery`, and
`internal/adapter/verification/verify.go`.

The contract verifies the fixture after inspection and after each verification, and that planning a converged
projection changes nothing. Discovery checks execute access with `unix.Access(..., unix.X_OK)` behind a Unix build
tag so the calling process's credentials decide, keeping the regular-file check; other platforms keep the permission-bit check.
`clientLines` keeps the existing output shape and bound with one pass.

## Risks / Trade-offs

- Stricter record validation refuses records that an earlier release wrote before it filled every original field.
  AIGW has always written `original` with every field when it creates a record (`captureOriginalSettings` and
  `prepareState` fill them on the new-record path), so only a hand-edited or truncated record is refused, and it is
  refused before any file changes.
- Adding `entries_exists` to Claude Desktop's original snapshot is read by the previous release as an unknown field
  because that release decodes the record with plain `json.Unmarshal`; a record written after this change keeps
  working after a rollback.
- The model comparison on Claude Code's primary route uses exact equality with the selected upstream model; a
  session that reports the model in another spelling fails with the reported and selected names. AICGW's own
  projection writes the upstream model unchanged, so a passing check does not need normalization.
