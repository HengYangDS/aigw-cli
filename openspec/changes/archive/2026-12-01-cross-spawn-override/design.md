## Context

The proposal gives the advisory and the pin. cross-spawn is a development dependency only: OpenSpec's command
line uses it for `config` (opening an editor), `workset open` and its version check. AIGW ships no JavaScript.

## Goals / Non-Goals

Goal: no lock of the repository resolves a cross-spawn release in the advisory's range, and OpenSpec's command
line keeps working. Non-goals: any other supply move; changing OpenSpec.

## Decisions

### D1: 7.1.0, not 8.0.0

Facts (npm registry and the published sources, read 2026-12-01 16:5x CST): cross-spawn 7.1.0 was published
2026-11-28 18:48 UTC and is the first fixed 7.x release. 8.0.0, published 2026-11-29 05:12 UTC, is an ECMAScript
module with only the named exports `spawn` and `spawnSync`, needs Node 22.13 or later, and drops the `which`
dependency. OpenSpec 2.2.0 loads cross-spawn with `require('cross-spawn')` and calls the result as a function,
which an ECMAScript module without a default export does not provide.

Decision: override with 7.1.0. The requirement asks for the highest fixed stable release; 8.0.0 is higher but is
not a release that the pinning dependency can call, so taking it would break the commands that use it rather than
fix them. Both releases are past the repository's npm release age of one day, so no exception applies.

## Risks / Trade-offs

- 7.1.0 is a newer release than OpenSpec 2.2.0 was published with; the strict validation and the `config` path
  of task 1.2 show that it loads and is callable.
- When OpenSpec adopts a fixed cross-spawn itself, the override goes with that refresh, as the requirement's
  second scenario says.
