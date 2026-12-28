# Design: Rebind ETHOS 0.3.0-beta.3

## Context

`.config/mise/config.toml` pins `github:HengYangDS/ethos` at 0.3.0-beta.2. `.config/mise/mise.lock`
locks the ETHOS archive for the declared platforms with provenance.

## Goals / Non-Goals

**Goals:**

- The pin names 0.3.0-beta.3 and the lock holds its archive.
- The repository runtime is rebound to 0.3.0-beta.3 with its rollback digest recorded.

**Non-Goals:**

- Upgrading any third-party tool or dependency.

## Decisions

### 1. One Change for the pin and the runtime rebind

R-68 moves the pin at once. The pin is one line in the mise configuration plus the lockfile that
native `mise lock` regenerates.

### 2. The runtime rebinds through the product's activation route

`ethos hook install --runtime <0.3.0-beta.3 runtime path> --reason …` selects the 0.3.0-beta.3 runtime and
records the rollback digest.

## Risks / Trade-offs

- A new release can change behaviour the suite relies on -> the Change lands only after
  `mise run check`, readiness and the full proof pass on the lane head.
