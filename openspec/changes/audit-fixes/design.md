# Design: Audit Fixes

## Context

The 2026-12-25 whole-repository audit reported four findings. This Change fixes the
two that can be corrected inside the current interfaces and records the fourth as a
comment; the third needs a context-bearing planning interface and stays out.

## Goals / Non-Goals

**Goals:**

- A malformed `clients` declaration or an undeclared recommendation client is refused
  by `tools/team` with a named error and no panic.
- Hermes provider validation reports a missing field in a fixed order.
- Each version comparator points at the other.

**Non-Goals:**

- No product behavior changes; no configuration schema or team file changes.
- The Codex catalog probe context is not threaded into planning in this Change.

## Decisions

### Team tool client validation

`Curation.validate()` owns every check on `manifests/curation.toml`. It now also
builds the admission through `admission(c)`, which returns an error instead of
panicking: an empty or repeated client identifier, an empty protocol list, or an
unknown protocol name is refused with the client's identifier and the reason. A
recommendation key must name a declared client. `Derive` returns the error of
`admission` before it builds the configuration.

### Hermes validation order

`Provider.validate()` checks its three required fields through a slice in the order
provider ID, endpoint, credential command, so a provider missing both names the same
field on every run.

### Version comparator pointer

`internal/adapter/extensions.go` compares editor extension directory versions whose
parts may carry non-SemVer text; `internal/program/version.go` compares release tags
through `Masterminds/semver`. Neither rule changes. Each comment names the other so a
later edit to one comparison rule finds the other.

### Out of scope: Codex catalog probe context

`withCatalogProbe` bounds every probe at 30 seconds from `context.Background()`. A
caller's context would need to reach `Plan`, which takes no context today and is
implemented by every adapter; `ReconcileConfigs` has more than two hundred call
sites. The probe is already bounded and a terminal interrupt reaches the child in the
same process group, so this stays for a separate Change that gives planning a
context.

## Risks / Trade-offs

- Making `ReadCuration` refuse a client with an empty protocol list is stricter: a
  declaration that previously derived a team file is now refused when building.
  The same check refuses an undeclared recommendation client earlier than export
  validation did, with a curation-level message. The committed
  `manifests/curation.toml` satisfies both checks.
