## Context

The proposal gives the advisory and the chain that brings `tar` in. `skills` imports `tar` as a module namespace and
calls it once, in the function that unpacks a downloaded skill archive (`tar.x` with `file`, `cwd`, `filter`,
`strict`, `preservePaths: false` and `noChmod`). OpenSpec loads `skills` when it starts, because its configuration
module imports `getSupportedAgents` from it, and calls the archive path only when it installs skills, which no
command of this repository runs. The advisory's fault is in synchronous stream extraction; the call that `skills`
makes is asynchronous and reads a file, so the repository's use is not exposed. The lock still resolves a release
inside the range, and the requirement and ETHOS's dependency gate judge the resolved release, not the call.

## Goals / Non-Goals

Goal: no lock of the repository resolves a `tar` release in the advisory's range, and OpenSpec's command line keeps
working. Non-goals: any other supply move; changing OpenSpec or `skills`.

## Decisions

### D1: 8.0.4

- **Rests on:** the npm registry, the advisory and the published sources, read 2026-12-02 at 06:3x and 09:2x CST.
  The registry lists 8.0.0 to 8.0.4 (2026-11-28 16:33 to 2026-11-30 17:37 UTC); OSV lists no advisory for 8.0.4.
  `tar` 8.0's changelog names a new API (promises instead of streams and callbacks, no `sync` option, Node 22 or
  later). With 8.0.4 installed on the repository's Node 26.13.1, `skills`' exact call unpacked a gzip archive: the
  namespace exports `x` as a function, every entry passed to the filter is a `tar.ReadEntry` whose `type` and
  `size` are set, and the file was written.
- **Considered:** 8.0.4; 7.5.21, the last release before the range, which keeps the 7.x API but lies below the
  `^7.5.22` that `skills` declares and is not a fixed release.
- **Chosen because:** the requirement asks for the highest fixed stable release, and 8.0.4 is fixed, stable and
  callable by the one call that `skills` makes. It is past the npm release age of one day, so no exception applies.
- **Applies to:** the override in `package.json` and its lock.

## Risks / Trade-offs

- 8.0.4 is a major release above the range that `skills` declares. The archive path that would show an
  incompatibility is not run by any command here; the check above covers its call, and OpenSpec's strict
  validation and archive rehearsal show that OpenSpec loads with it.
- When OpenSpec adopts a release of `skills` that requires a fixed `tar`, the override goes with that refresh, as the
  requirement's second scenario says.
