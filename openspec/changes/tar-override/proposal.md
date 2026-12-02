## Why

GHSA-25mm-r35j-6hgm (high, published 2026-12-01 19:27 UTC) places npm `tar` `>= 7.5.22, < 8.0.0` in its vulnerable
range and names 8.0.0 as the first fixed release. The development lock resolves `tar` 7.5.24 through
`@fission-ai/openspec` 2.2.0, which pins `skills` 1.8.1 exactly; `skills` 1.8.1 requires `tar ^7.5.22`, a range in
which every release is vulnerable. OpenSpec 2.2.0 and `skills` 1.9.1 are the latest releases and neither moves to a
fixed `tar`, so no ordinary update clears the advisory. ETHOS's dependency gate refuses a proof while the lock holds
it.

## What Changes

- The package manifest overrides `tar` inside `@fission-ai/openspec`'s dependencies with 8.0.4, beside the existing
  cross-spawn override.
- The lock changes only for that override: `tar` moves to 8.0.4, and the five dependencies of `tar` 7, which 8.0.4
  does not have and nothing else requires, leave it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change applies the accepted requirement "A vulnerable exact transitive pin is overridden" and changes no
rule, so it declares `skip_specs: true`.

## Impact

`package.json` and `package-lock.json`.

- **Authority boundary:** the override stays scoped to `@fission-ai/openspec`; no other dependency moves. AIGW ships
  no JavaScript; `tar` is a development dependency only.
- **Non-goals:** any other supply move; changing OpenSpec or `skills`. The override leaves when an OpenSpec release
  requires a fixed `tar` itself.
