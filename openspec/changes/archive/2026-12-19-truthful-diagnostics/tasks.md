# Tasks

## 1. Classification, redaction and pagination

- [x] 1.1 One HTTP failure classifier reads status, content type and body; a 403 with `insufficient_permissions`
      is a credential refusal, and an endpoint success requires a catalog response. Done:
      `TestProbeSeparatesInsufficientPermissionsFromQuota` and `TestProbeEndpointSuccessRequiresACatalogResponse`
      pass.
- [x] 1.2 Redaction masks by token pattern in one pass; an unterminated quote and a literal secret inside an `sk-`
      token are covered. Done: `internal/domain/redaction_test.go` passes.
- [x] 1.3 Catalog reads follow `has_more` and `last_id`, refuse a cursor that cannot advance and a repeated named
      member; the DMXAPI token query follows the server's `page_size`; the diagnostic account quota reads success
      before data. Done: `TestFetchIDsFollowsTheCatalogCursor`, `TestFetchIDsRefusesACursorThatCannotAdvance`,
      `TestProbeFollowsACappedPageSize` and `internal/balanceprobe/diagnostic/request_test.go` pass.

## 2. Snapshot, readiness and selection

- [x] 2.1 The verified snapshot records exactly the configuration's enabled clients and re-applies the view after
      writing. Done: `TestVerifiedCheckpointClientsMatchTheEnabledClients` and
      `TestVerifiedCheckpointComparesTheViewAgainAfterWriting` pass.
- [x] 2.2 A recommendation's alternative is resolved by its own protocol; a disabled binding does not demand a
      credential while a client is enabled; the withheld auxiliary message names the window and threshold. Done:
      activation, credential-fact and auxiliary tests pass.
- [x] 2.3 Forwarding roots and endpoints refuse invalid authorities and ports and keep the query; model labels
      stay distinct after shortening and fold with `strings.EqualFold`; bulk decode appends models in one pass;
      team merge uses sets. Done: domain, forwarding, endpoint, label, inference, probe, ordering and merge tests
      pass.
- [x] 2.4 Stacked state rows stay within the width after the symbol, and a delimiter-only numbered prompt answer
      is retried. Done: `TestGroupStacksStateRowsWithinTheWidthAfterTheSymbol` and
      `TestTerminalPromptAccessibleSelectRetriesDelimiterOnlyAnswer` pass.

## 3. Specifications and verification

- [x] 3.1 Delta specs modify `product-control-plane`, `cli-readiness`, `model-selection`, `command-output` and
      `auxiliary-models`; `openspec validate truthful-diagnostics --strict` passes.
- [x] 3.2 `mise run check` passes on bc4a42ca8; the full proof runs on the archived head.
