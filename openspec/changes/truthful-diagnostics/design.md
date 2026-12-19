# Design

## Context

Item T6 of the 2026-12-17 repository review plan covers diagnostics, verification and redaction: the HTTP failure
classifier in `internal/app/diagnostics`, the redactor in `internal/domain/redaction.go`, catalog and balance
pagination, the verified snapshot in `internal/store/checkpoint.go`, and the smaller domain, terminal, activation
and auxiliary findings named in the plan.

### Survey

`tool-survey "truthful diagnostics redaction classification pagination"` ran in this lane. It listed `gh` (a forge
CLI, unrelated), the `triage` market skill (issue triage, unrelated) and no installed tool directory that covers
HTTP failure classification, secret redaction, catalog pagination or snapshot admission in this repository. Every
change lands at an existing owner named below.

## Goals / Non-Goals

**Goals:**

- Classification, redaction, pagination and snapshot verification state only what was observed.
- Every acceptance case named by the plan has a test that fails without the change.
- Validation refuses inputs that only look like valid authorities.

**Non-Goals:**

- Changing provider catalog APIs, diagnostic JSON schema, or command flags.
- Re-fixing items that T3, T4 or T5 already addressed (`synchronization/selection.go`, `transaction.go`,
  `synchronization/preview.go`, `verification/owned.go`, `verify.go`, `contract.go`, `discovery.go`,
  `program/preview.go`, `update.go`, `artifact/signature.go`).

## Decisions

### One classifier reads status, content type and body

Semantic owner: `internal/app/diagnostics/probe.go`. The probe reads at most 64 KiB plus one byte; `truncated`
marks a larger body. A 403 is a hard quota failure only when the message names quota, balance, credit or
exhaustion, so `insufficient_permissions` stays `TokenRestricted`. An endpoint-scope 200 is healthy only when the
content type is not HTML and the body has a catalog shape: a JSON object whose `data` member is an array. A
truncated body is checked by tokenizing the JSON prefix through the `data` key. Tests:
`TestProbeSeparatesInsufficientPermissionsFromQuota`, `TestProbeEndpointSuccessRequiresACatalogResponse`.

### Redaction masks by token pattern in one pass

Semantic owner: `internal/domain/redaction.go`. The redactor finds secret tokens and prefixed keys over the whole
text in one pass, so the result does not depend on replacement order; an unterminated quoted secret is masked to
the end of the text, and a literal secret inside an `sk-` token is masked as part of that token. Tests in
`redaction_test.go` cover both acceptance cases.

### Pagination follows the cursor and the server's page size

Semantic owners: `internal/app/catalog.go` (`fetchIDs`, `parseCatalogPage`) and
`internal/balanceprobe/dmxapi/probe.go` (`fetchTokens`). `fetchIDs` loops on `has_more` and `last_id` with a 15
second deadline, a 4 MiB total budget and at most 1000 pages, deduplicates IDs and reports the first page URL as
the source. A page that repeats `has_more` or names a cursor that cannot advance is refused. `fetchTokens` treats
the server's `page_size` as the page length and stops only when a page holds fewer items. The diagnostic account
quota reads `success` before `data`, so a refused answer is a refusal and a missing quota is a malformed answer.

### Verified snapshot scope equals enabled clients

Semantic owner: `internal/store/checkpoint.go`. `SaveVerifiedCheckpoint` and `decodeVerifiedCheckpoint` compare
the recorded clients with `cfg.EnabledClientIDs()` as sets. After writing, the store decodes the written file,
re-applies the caller's view and accepts the postimage only when the configuration still equals the intended one;
otherwise it compensates and asks for `aigw check --depth client` again.

### Smaller truthful fixes

- `internal/domain/forwarding.go`: authority grammar is checked before lowercasing; bracketed hosts must parse as
  IPv6; ports must be numeric and in range; the host must be non-empty. Request builders in `inference.go` and
  `probe.go` keep the endpoint query.
- `internal/domain/model.go`: short model names that collide keep the full label; label equality folds with
  `strings.EqualFold`. `internal/domain/ordering.go` adds `AppendModels` for bulk decode; `team_merge.go` uses
  membership sets.
- `internal/app/activation/activation.go` resolves an alternative recommendation by its own protocol;
  `internal/app/status.go` skips credential demand from a disabled binding while a client is enabled.
- `internal/terminal/render.go` stacks a state row within the width after its symbol; `prompt.go` retries a
  numbered answer that splits into no words.

### Deferred

The low-severity `newDocument` provider grouping cost (`ordering.go:74`) is left as it stands; it is not part of
the plan's T6 items and changes no observable behavior.

## Risks / Trade-offs

- A provider endpoint that answers 200 with a non-catalog body is now reported `Unexpected` rather than healthy.
  This is intended and matches the plan's acceptance case.
- The snapshot's enabled-client equality refuses a snapshot written for another scope. Existing tests that passed
  every admitted client now pass the configuration's enabled clients.
