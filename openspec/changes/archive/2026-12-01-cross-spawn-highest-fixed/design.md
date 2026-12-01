## Context

The proposal gives the error that this Change corrects. cross-spawn remains a development dependency only: OpenSpec's
command line uses it for `config` (opening an editor), `workset open` and its version check. AIGW ships no
JavaScript.

## Goals / Non-Goals

Goal: the override names the highest fixed stable release that OpenSpec can call, and the record of the earlier
choice is corrected where it is read next. Non-goals: any other supply move; changing OpenSpec.

## Decisions

### D1: 7.1.2

- **Rests on:** the npm registry and the advisory, read 2026-12-01 at 19:5x CST. GHSA-ghv9-86vm-4v8m (updated
  2026-12-01 02:58 UTC) places `>= 7.0.0, < 7.1.0` and `< 6.0.7` in its range, with 7.1.0 the first fixed 7.x
  release. The registry lists 7.1.0 (2026-11-28 18:48 UTC), 7.1.1 (23:09 UTC the same day), 7.1.2 (2026-11-29 03:57
  UTC) and 8.0.0 (2026-11-29 05:12 UTC). cross-spawn's changelog gives 7.1.1 as always quoting commands run through
  cmd.exe and 7.1.2 as running batch files by their resolved path on Windows; both keep the 7.x CommonJS default
  export. 8.0.0 is an ECMAScript module without a default export, which OpenSpec 2.2.0's `require('cross-spawn')`
  cannot call.
- **Considered:** 7.1.0, as now; 7.1.2; 8.0.0.
- **Chosen because:** 7.1.2 is the highest release that is fixed, stable and callable by OpenSpec, as the
  requirement asks. Its two further fixes act only on Windows, which AIGW no longer supports, so nothing that the
  repository runs changes behavior. All three releases are past the npm release age of one day.
- **Applies to:** the override in `package.json` and its lock.

### D2: The earlier record is corrected here, not rewritten

- **Rests on:** an archived Change is history; its design names 7.1.0 as the highest fixed release OpenSpec can
  call, which the registry contradicts.
- **Chosen because:** the correction belongs where the next reader of the override looks, beside the change that
  makes it true. The archived design keeps its text.
- **Applies to:** this design.

## Risks / Trade-offs

- 7.1.2 is newer than any release OpenSpec 2.2.0 was published with; OpenSpec's strict validation and its `config`
  path show that it loads and is callable, as for 7.1.0.
