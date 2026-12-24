# Audit Fixes: Team Tool Validation and Deterministic Refusals

## Why

A whole-repository audit found four defects. This change fixes three small ones: the
team file tool panics on a malformed `clients` declaration or an undeclared
recommendation client instead of returning a named refusal; Hermes provider validation
reports a missing field in map iteration order; and two version comparators carry no
pointer to each other. The fourth, the Codex catalog probe ignoring its caller's
context, is out of scope as `design.md` records.

## What Changes

- `tools/team` validates the declared clients (identifier, uniqueness, protocol
  names) and that every recommendation names a declared client, and returns errors
  from `admission` instead of panicking.
- Hermes provider validation reports its missing fields in a fixed order.
- The extension version comparator and the SemVer-based release comparator each name
  the other in a comment, so a change to one comparison rule finds the other.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change changes no product behavior; `.openspec.yaml` declares
`skip_specs: true`.

## Impact

`tools/team/curation.go`, `tools/team/derive.go`, `internal/adapter/hermes/projection.go`,
`internal/adapter/extensions.go`, `internal/program/version.go`, and their tests.
