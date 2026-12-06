## Why

`aigw provider balance`'s help example names `ucloud`, a provider without a balance probe: run as written, the command
reports `no_probe` for one of its two providers. That report is intended and is not a failure, but it shows a reader
the one answer that carries no balance, in the example of the command that exists to report balances. A provider has
a probe when its configuration declares a `balance` entry; the shipped team file (`manifests/team.toml`) declares one
for `dmxapi` and `aihubmix` only.

## What Changes

- The `Example` of `aigw provider balance` names the two providers that have probes:
  `aigw provider balance dmxapi aihubmix --json` replaces `aigw provider balance dmxapi ucloud --json`.

Out of scope: any behavior of `provider balance`, its probes, its output or its tests; the examples of every other
command, which name a provider id as the house style does and do not depend on a probe being present.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no behavior of the product, so it declares `skip_specs: true`. The requirement and
scenarios that state what `provider balance` reports are unchanged in `openspec/specs/product-control-plane/spec.md`.

## Impact

`internal/cli/provider/balance.go`, one string. Nothing reads the example programmatically; `aigw provider balance
--help` shows it.
