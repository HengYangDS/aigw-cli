# Design: Audit Fixes

## Context

The 2026-12-25 whole-repository audit reported four findings: the team tool
panicking on a malformed client declaration or undeclared recommendation client, Hermes
reporting a missing field in map order, the Codex catalog probe ignoring a caller's
context, and two version comparators without a pointer to each other. This Change fixes
the first two and the comment pointer (the fourth finding); the Codex probe's context
needs a context-bearing planning interface and stays out.

## Goals / Non-Goals

**Goals:**

- `tools/team` refuses a malformed `clients` declaration or an undeclared recommendation
  client with a named error and no panic, from both `ReadCuration` and `Derive`.
- Hermes provider validation reports a missing field in a fixed order.
- Each version comparator points at the other.

**Non-Goals:**

- No product behavior changes; no configuration schema or team file changes.
- The Codex catalog probe context is not threaded into planning in this Change.

## Decisions

### Team tool client validation

`Curation.validate()` now checks the declared clients and the recommendation client
keys, the rules that previously panicked or waited for export validation. It builds the
admission through `admission(c)`, which returns an error instead of panicking: an empty
or repeated client identifier, an empty protocol list, or an unknown protocol name is
refused with the client's identifier and the reason. A recommendation key must name a
declared client. `validate` returns the admission it built. `Derive` begins with
`curation.validate()`, so a declaration built by hand gets the same checks as one read
from the file, and uses the admission it returns without building it again.

### Hermes validation order

`Provider.validate()` checks provider ID, endpoint, then credential command as three
plain checks in that order, so a provider missing both names the same field on every
run. The expression reads as plainly as the map it replaces.

### Version comparator pointer

`internal/adapter/extensions.go` compares editor extension directory versions whose
parts may carry non-SemVer text; `internal/program/version.go` compares release tags
through `Masterminds/semver`. Neither rule changes. Each comment names the other so a
later edit to one comparison rule finds the other.

### Out of scope: Codex catalog probe context

`withCatalogProbe` bounds every probe at 30 seconds from `context.Background()`. A
caller's context would need to reach `Plan`, which takes no context today and is
implemented by every adapter; `ReconcileConfigs` has more than two hundred call sites.
The probe child runs in its own process group, so a terminal interrupt does not reach
it, and the 30-second bound is the only limit. This stays for a separate Change that
gives planning a context.

## Risks / Trade-offs

- Making `ReadCuration` refuse a client with an empty protocol list is stricter: a
  declaration that previously derived a team file is now refused when building.
  The same check refuses an undeclared recommendation client earlier than export
  validation did, with a curation-level message. The committed
  `manifests/curation.toml` satisfies both checks.
