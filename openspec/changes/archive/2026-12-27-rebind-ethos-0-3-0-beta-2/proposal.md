## Why

ETHOS 0.3.0-beta.2 was published on 2026-12-27 at 06:30:48 UTC as a pre-release, tagged
`v0.3.0-beta.2` (annotated tag `98945d50`, peeling to `86314cde3`), with the release declaration
`ethos-0.3.0-beta.2.mise.toml`. The owner's rule R-68 asks every governed repository to move its
pin to each new ETHOS release at once. This repository pins ETHOS 0.3.0-beta.1.

## What Changes

- Move `"github:HengYangDS/ethos"` in `.config/mise/config.toml` from 0.3.0-beta.1 to
  0.3.0-beta.2 and regenerate `.config/mise/mise.lock` with native `mise lock` for the three
  declared platforms.
- Preview the repository paradigm under 0.3.0-beta.2; no required gap was found, so the design
  rules are unchanged.
- Rebind the repository runtime to 0.3.0-beta.2 through `ethos hook install`.
- Record the move under `Unreleased` in `CHANGELOG.md`.

**BREAKING**: none. No command, output or profile section changes.

Out of scope: any behaviour change in `cmd/` or `internal/`; the publication to the forge and the
Lane's retirement, which follow landing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: the Change moves the pin, it changes no
behaviour of the product.

## Impact

`.config/mise/config.toml`, `.config/mise/mise.lock`, `CHANGELOG.md`, the Change documents
under `openspec/changes/rebind-ethos-0-3-0-beta-2/`, and the host's runtime binding.
