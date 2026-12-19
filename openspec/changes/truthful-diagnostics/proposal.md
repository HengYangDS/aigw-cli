# Truthful Diagnostics, Verification and Redaction

## Why

Diagnostics, redaction and verification report more or less than they observed. HTTP failures are classified by
status alone, so a 403 with `insufficient_permissions` is reported as exhausted quota and a 2xx HTML page is
reported as a healthy endpoint. Redaction replaces secrets in one order, so an unterminated quoted secret leaks and
a literal replacement breaks the prefixed-key pattern. Catalog and token pagination parse the server's page size
or cursor and ignore it, so a two-page catalog or a capped `page_size` loses models and Tokens. A verified snapshot
records whatever client scope a caller passes, not the enabled clients of its embedded configuration, and a
post-write comparison skips the view that the check applies. A disabled client binding can still demand a
credential, a recommendation's alternative is resolved by the primary's protocol, a numeric choice prompt retries
an answer that splits into no words, stacked state rows lose their symbol at narrow widths, and model labels and
endpoints accept inputs that read as another host or collide after shortening.

## What Changes

- One classifier for HTTP failures reads status, content type and body: a 403 is credential refusal unless the body
  names quota, balance, credit or exhaustion; an endpoint success requires a model catalog JSON response; the
  endpoint probe reads a bounded prefix and tolerates a large truncated catalog.
- Redaction masks every secret by token pattern over the whole text in one pass and does not depend on
  replacement order.
- Catalog reads follow `has_more` and `last_id` across pages within a bounded lifetime and total size, and refuse a
  cursor that cannot advance or a repeated named member. The DMXAPI token query follows the server's `page_size`
  until the last page. The diagnostic account quota reads success before data and treats a missing quota as a
  malformed answer.
- A verified snapshot records exactly the configuration's enabled clients and re-applies the caller's view after
  writing before accepting its own postimage.
- Status, check and next-action logic resolve a recommendation's alternative by its own protocol and skip
  credential demand from a disabled client binding while another client is enabled; the withheld auxiliary
  message names the window and the slot's threshold.
- Forwarding roots and endpoints refuse an authority without a host, an out-of-range or non-numeric port, a
  non-ASCII hostname and a bracketed host that is not IPv6. Request builders keep the endpoint's query.
- Model short names that collide keep their full label, duplicate model labels fold by `strings.EqualFold`, bulk
  configuration decoding appends models in one pass, and team merge uses membership sets.
- The terminal stacks state rows within the width after the symbol, and a numbered prompt retries an answer that
  contains no words.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-control-plane`: diagnostic failure classification, redaction by token pattern, catalog and token
  pagination, quota answer shape, and endpoint admission.
- `cli-readiness`: the verified snapshot's enabled-client scope and post-write comparison, endpoint success
  requiring a catalog response, and the credential failure for `insufficient_permissions`.
- `model-selection`: catalog pagination during the add check, distinct shortened model labels, and an
  alternative recommendation resolved by its own protocol.
- `command-output`: stacked state rows within the terminal width, and a delimiter-only numbered selection answer
  that is retried.
- `auxiliary-models`: the withheld compression message names the auxiliary window and the slot's threshold.

## Impact

Users see earlier, truthful refusals and diagnostics: an HTML login page at an endpoint is not healthy, a
permission refusal is not quota, a multi-page catalog lists every model, and a capped token page still finds a
token on the next page. Existing configuration files that hold invalid endpoint authorities are refused at
validation. No command, flag, configuration format or client file shape changes.

## Authority and Non-Goals

The owner's standing instruction of 2026-12-19 to continue the repository review plan (`plan.md`, item T6)
authorizes the change. Non-goals: changing the catalog API shape of any provider, changing diagnostic output
schema, or reworking pagination for providers that expose no cursor.
