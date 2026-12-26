## Why

ETHOS 0.3.0-beta.1 was published on 2026-12-26 at 00:12:51 UTC as a pre-release, tagged
`v0.3.0-beta.1` (annotated tag `c2788643`, peeling to `c007b0881`), with the release declaration
`ethos-0.3.0-beta.1.mise.toml`. The owner's rule R-68 asks every governed repository to move its
pin to each new ETHOS release at once. The same release carries the shared rule of Change
`measures-serve-their-outcome` (the design rule on derived measures and protected outcomes), and
the owner's C-48 asks the fleet's third-party supply to move to its latest stable release. This
repository pins ETHOS 0.2.0 and eight older tool releases, an older `jdx/mise-action` pin in its
CI model, older npm dev dependencies and older Go modules.

## What Changes

- Move `"github:HengYangDS/ethos"` in `.config/mise/config.toml` from 0.2.0 to 0.3.0-beta.1 and
  regenerate `.config/mise/mise.lock` with native `mise lock` for the three declared platforms.
- Move the third-party tools to their latest stable releases admitted by the 24-hour release age:
  node 26.15.0 -> 26.15.1, uv 0.13.15 -> 0.14.0, cue 0.18.0 -> 0.18.1, gh 2.107.0 -> 2.108.0,
  `github:goreleaser/goreleaser` 2.20.6 -> 2.20.7, `github:anchore/syft` 1.57.2 -> 1.58.0,
  `github:editorconfig-checker/editorconfig-checker` 4.0.2 -> 4.1.0 and `github:google/osv-scanner`
  2.7.1 -> 2.8.1.
- Move `jdx/mise-action` in `.config/ci/pipeline.cue` from v5.6.0 to v5.7.0 and regenerate
  `.github/workflows/verify.yml` and `release.yml` with `go run ./tools/ci project`.
- Update the npm dev dependencies in `package.json` and `package-lock.json`:
  `@fission-ai/openspec` 2.4.1 -> 2.4.2 and `js-yaml` 5.6.0 -> 5.6.1; move the Go modules named by
  `go get -u ./...` and `github.com/stretchr/objx` to their latest admitted releases.
- Apply the paradigm repair (`ethos lane repair-paradigm --apply`) so `openspec/config.yaml`'s
  design rules begin with the new shared design rule on derived measures and protected outcomes.
- Rebind the repository runtime to 0.3.0-beta.1 through `ethos hook install`.
- Record the move under `Unreleased` in `CHANGELOG.md`.

**BREAKING**: none. No command, output or profile section changes.

Out of scope: any behaviour change in `cmd/` or `internal/`; the publication to the forge and the
Lane's retirement, which follow landing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: the Change moves pins and supply, it changes
no behaviour of the product.

## Impact

`.config/mise/config.toml`, `.config/mise/mise.lock`, `.config/ci/pipeline.cue`,
`.github/workflows/verify.yml`, `.github/workflows/release.yml`, `package.json`,
`package-lock.json`, `go.mod`, `go.sum`, `openspec/config.yaml`, `CHANGELOG.md`, and the host's
runtime binding.
