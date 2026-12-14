# Supply Refresh, 2026-12-14

## Why

The owner's instruction of 2026-12-14 widens the supply policy for every
ETHOS-governed repository: every third-party pin moves to its latest stable
release at the declared release age. Eight aigw-cli inputs are behind and old
enough to move without a further admission: three Mise tools, three Go modules,
the repository's npm OpenSpec, and the `tar` override that OpenSpec's exact pin
needs. Each candidate is the latest stable release of its source and older than
the 24-hour age; the times and ages are in the design's context table.

Four more pins are behind and past the age, but they are the classes
`docs/governance/dependency-maintenance.md` keeps off the automatic path:
native client proposals, images and pre-1.0 versions keep deliberate
admission. This Change names the Renovate image 45.19.1, Codex 0.175.0, Claude
Code 2.1.341 and Hermes v1.0.0 with their candidate releases in the design and
holds them; admitting them is a separate decision.

## What Changes

- `uv` 0.13.13 to 0.13.15, `gh` 2.106.1 to 2.107.0 and
  `github:goreleaser/goreleaser` 2.20.5 to 2.20.6 in
  `.config/mise/config.toml`, relocked with `mise lock`.
- `charm.land/bubbletea/v2` v2.2.0 to v2.3.0, `github.com/mattn/go-runewidth`
  v0.0.31 to v0.0.33 and `github.com/zalando/go-keyring` v0.2.8 to v0.2.9 in
  `go.mod` and `go.sum`, through the Go resolver.
- `@fission-ai/openspec` 2.3.0 to 2.4.1 in `package.json` and
  `package-lock.json`.
- The `tar` override scoped to `@fission-ai/openspec` moves 8.1.6 to 8.1.8 in
  `package.json`, the highest fixed stable release of that source, and
  `package-lock.json` changes only for it. The accepted requirement "A
  vulnerable exact transitive pin is overridden" is the one it serves.
- Record the move in `CHANGELOG.md` under `[Unreleased]`.

No product behavior changes. Nine further Go modules have newer versions and
are not moved here: the accepted scenario "A stable transitive update is
available" leaves a transitive closure to its owning direct dependency and the
native resolver, so they wait for an owning advance or a deliberate lane of
their own. One of them, `github.com/bits-and-blooms/bitset`, entered the graph
in this Change because `bubbletea` v2.3.0 requires v1.24.6; its newer v1.30.0
waits the same way.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change sets `skip_specs`: the accepted requirement "Latest stable
repository-owned supply chain" and its scenario "A declared stable dependency
advances" already state the behavior, and this Change moves declared versions
under it.

## Impact

Local development, GitHub and GitLab resolve the moved versions from the same
declarations. The released program's behavior is unchanged; the Mise tools are
CI and repository tools, the Go modules are used by the program and its tests,
and OpenSpec is a repository tool. `jdx/mise-action` stays at v5.6.0: v5.6.1
was published on 2026-12-14 and is inside the release age until
2026-12-15T01:29Z, when a later lane may move it. The four deliberately held
pins keep their locked versions until their own lane admits them.
