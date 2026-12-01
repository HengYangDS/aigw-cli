## Why

GitHub advisory GHSA-ghv9-86vm-4v8m (CVE-2026-137199, critical, published 2026-12-01 02:58 UTC) places
cross-spawn 7.0.0 up to 7.1.0, and releases before 6.0.7, in its range: on Windows, spawning a batch file can run
injected commands. The repository's lock resolves cross-spawn 7.0.6, which the development dependency
`@fission-ai/openspec` 2.2.0, its latest release, pins exactly, so a relock cannot move it. ETHOS's dependency
acceptance refuses a full proof of a tree whose lock holds an unapproved finding, so every lane is blocked until
the lock moves.

## What Changes

- The package manifest overrides `@fission-ai/openspec`'s cross-spawn pin with 7.1.0, the advisory's first fixed
  release, as the supply-chain requirement for a vulnerable exact transitive pin prescribes.
- The lock changes only for that override.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change applies the accepted requirement "A vulnerable exact transitive pin is overridden" and changes
no rule, so it declares `skip_specs: true`.

## Impact

`package.json` and `package-lock.json`.

- **Authority boundary:** the override is scoped to `@fission-ai/openspec`; no other dependency moves.
- **Non-goals:** any other supply move; the override leaves when an OpenSpec release requires a fixed
  cross-spawn itself.
