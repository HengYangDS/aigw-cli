## Why

The repository takes every declared input at the latest stable release that its 24-hour release age admits. A
Renovate 45.19.1 dry run with the repository's own policy at `dev da42ae85c` on 2026-12-11 at 07:29 CST
(2026-12-10 23:29Z) found nine updates past the age and five held by it. The 2026-12-10 retrospective also assigned
this round a test that pins which projection carries the native-client pins, because a sentence about the generated
GitLab pipeline had been written without reading it.

## What Changes

- golangci-lint 2.15.0 to 2.16.0 and glab 1.136.0 to 1.138.0 in `.config/mise/config.toml`, with
  `.config/mise/mise.lock` re-locked for the three platforms it declares.
- `golang.org/x/crypto` v0.60.0 to v0.61.0, `golang.org/x/term` v0.48.0 to v0.49.0 and `golang.org/x/tools` v0.53.0
  to v0.54.0 in `go.mod` and `go.sum`.
- `js-yaml` 5.5.1 to 5.6.0 and the `tar` override 8.1.5 to 8.1.6 in `package.json`, with `package-lock.json`
  re-locked under the npm release age.
- Claude Code 2.1.337 to 2.1.341 in `nativeClients` of `.config/ci/pipeline.cue`, with the GitHub verification
  workflow regenerated from it.
- A projection test that the native-client pins appear only in the GitHub verification workflow's two supply steps,
  and in no other projection.
- One guard in `tools/ci/native_clients.go` split into two statements, because golangci-lint 2.16.0's corrected G602
  reads an index the old form did test (design.md).
- Held, with the reason in the design: the Mise image 2026.12.6, the Renovate image, gh 2.107.0, GoReleaser 2.20.6,
  uv 0.13.14, Codex 0.176.0 and `tar` 8.1.7.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, and the new test asserts behavior the
projections already have, so this Change declares `skip_specs: true`.

## Impact

`.config/mise/config.toml`, `.config/mise/mise.lock`, `go.mod`, `go.sum`, `package.json`, `package-lock.json`,
`.config/ci/pipeline.cue`, `.github/workflows/verify.yml` and `tools/ci/projection/native_clients_test.go`.

- **Authority boundary:** each pin stays with its one declared owner; the CUE authority declares the native clients
  and each peer's pipeline is a projection of it.
- **Non-goals:** a change of any supply rule; the held releases; a release of AIGW; the CI macOS guest's shared
  Homebrew Mise; the supply of openai-responses-proxy, which its own session owns.
- No product behavior changes, so no changelog entry (design.md).
