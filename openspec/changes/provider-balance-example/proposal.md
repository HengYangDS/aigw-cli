## Why

`aigw provider balance`'s help example names `ucloud`, a provider with no balance probe: run as written, the command
reports `no_probe` for one of its two providers, so the example teaches a reader to expect an answer that provider
cannot give. Only `dmxapi` and `aihubmix` have probes, and `aihubmix` needs a system access token the owner has not
supplied yet.

## What Changes

- The `Example` of `aigw provider balance` names one provider that has a working probe: `aigw provider balance
dmxapi --json` replaces `aigw provider balance dmxapi ucloud --json`.

Out of scope: any behavior of `provider balance`, its probes, its output or its tests; every other command's example
(the other examples name a provider id at all, which is the house style, and their commands do not depend on a probe
being present).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`. The requirement and
scenarios that state what `provider balance` reports are unchanged in `openspec/specs/product-control-plane/spec.md`.

## Impact

`internal/cli/provider/balance.go`, one string. Nothing reads the example programmatically; `aigw provider balance
--help` shows it.
