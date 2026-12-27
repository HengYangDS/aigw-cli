## Context

`.config/mise/config.toml` pins `github:HengYangDS/ethos` at 0.3.0-beta.1 and
`.config/mise/mise.lock` locks the repository's tools for linux-arm64, linux-x64 and macos-arm64
with provenance. `openspec/config.yaml` carries the design rules the paradigm declares.

## Goals / Non-Goals

**Goals:**

- The pin names 0.3.0-beta.2 with a sounding lock.
- The repository paradigm reports no required gap under 0.3.0-beta.2, and the runtime is rebound
  to 0.3.0-beta.2.

**Non-Goals:**

- Moving third-party tools, the CI action, npm packages or Go modules, which the previous rebind
  moved on 2026-12-26.
- Changing any command, output or profile section.

## Decisions

### 1. One Change for the pin, the paradigm repair and the runtime rebind

R-68 moves the pin at once; the paradigm requirements 0.3.0-beta.2 states are adopted in the same
Change so the repository sees one landing.

### 2. The paradigm is previewed through repair-paradigm

`ethos lane repair-paradigm` reports the repository's paradigm under the target release; a repair
applies only when the report names a required gap. Under 0.3.0-beta.2 the report has no required
gap, so `openspec/config.yaml` is unchanged.

### 3. The runtime rebinds through the product's activation route

`ethos hook install --runtime` selects the 0.3.0-beta.2 runtime and records the rollback digest.

## Risks / Trade-offs

- A new paradigm requirement can change a gate the suite or CI relies on -> the Change lands only
  after `mise run check` and readiness pass on the lane head, and the full proof that landing
  requires passes. If a paradigm gap
  needs a supply or configuration move outside this Change, the pin move lands first and the rest
  is split into its own Change.
