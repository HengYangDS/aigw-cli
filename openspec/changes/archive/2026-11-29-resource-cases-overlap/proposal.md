## Why

The proof's behaviour gate is bound by `tools/release`, about 220 s of its 241 s. Measured alone under the gate's flags
on 2026-11-29 (race detector, coverage, `native_resource_acceptance`), the package took 207.3 s with 37.6 s of CPU, and
one test took 129.9 s of it: `TestNativeVerificationResources` runs ten cases one after another, and the `deadline`
case of each client waits for AIGW's real 60 s client-check deadline. The cases cannot run in parallel inside one
process, because each journey changes the process's working directory.

## What Changes

- `TestNativeVerificationResources` builds the candidate once and starts its own test program once per client, at the
  same time; each child runs that client's five cases in its own process, with the built candidate, and the parent
  fails with the child's output when a child fails. The two 60 s deadline cases then overlap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The cases, their checks and the real deadline they wait for are unchanged; only where they run changes. This
Change declares `skip_specs: true`.

## Impact

`tools/release/verification_resources_test.go`.

- **Authority boundary:** the product and its deadline are untouched; the journey harness keeps changing the working
  directory of the process that runs it.
- **Non-goals:** journeys that pass a working directory to every command instead (about twenty process starts across
  the harness), the other slow packages of the gate, and the selection matrix.
