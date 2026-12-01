## Why

Change `cross-spawn-override` (archived 2026-12-01) overrides `@fission-ai/openspec`'s cross-spawn pin with 7.1.0
and records that release as the highest fixed release that OpenSpec can call. That record is wrong: cross-spawn
7.1.1 (2026-11-28 23:09 UTC) and 7.1.2 (2026-11-29 03:57 UTC) were published before the Change was written, are
fixed, and keep the CommonJS default export that OpenSpec calls. The accepted requirement "A vulnerable exact
transitive pin is overridden" asks for the highest fixed stable release, so the override is one step short of it.

## What Changes

- The package manifest overrides `@fission-ai/openspec`'s cross-spawn pin with 7.1.2.
- The lock changes only for that override.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The Change applies the accepted requirement and changes no rule, so it declares `skip_specs: true`.

## Impact

`package.json` and `package-lock.json`.

- **Authority boundary:** the override stays scoped to `@fission-ai/openspec`; no other dependency moves.
- **Non-goals:** any other supply move; the override still leaves when an OpenSpec release requires a fixed
  cross-spawn itself.
