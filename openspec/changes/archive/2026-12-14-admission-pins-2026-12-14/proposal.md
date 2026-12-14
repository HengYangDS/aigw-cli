# Supply Admission Pins, 2026-12-14

## Why

`docs/governance/dependency-maintenance.md` keeps native client proposals,
images and pre-1.0 versions off the automatic dependency path, and the
2026-12-14 supply refresh named four such pins and held them. The owner chose
on 2026-12-14 to move them in a lane of their own, because each needs an
acceptance the automatic path cannot give: the local dependency gates for the
image, and a client installation and journey for each native client.

## What Changes

- `ghcr.io/renovatebot/renovate` 45.19.1 to 45.32.2 with that release's
  manifest digest in `.config/mise/config.toml`; the image is cached locally
  because the dependency policy step runs it with `--pull=never`.
- Codex 0.175.0 to 0.177.4 and Claude Code 2.1.341 to 2.1.346 in
  `.config/ci/pipeline.cue` `nativeClients`; the peer workflows change only
  through that one CUE graph.
- Hermes v1.0.0 to v1.0.3: the release commit moves to
  `0d1146454c1f98757ec420f14ab480c29dc8367e`; the installer digest stays,
  because `scripts/install.sh` hashes to the same
  `834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39` at both
  tags.
- Record the move in `CHANGELOG.md` under `[Unreleased]`.

The released program does not change. The image is a dependency-maintenance tool, and the three
client pins set the baseline that real-client acceptance measures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change sets `skip_specs`: the accepted requirement "Latest stable
repository-owned supply chain" and its scenario "A pinned client publishes a
newer stable release" already state the behavior, and this Change moves pins
under it.

## Impact

GitHub's native jobs install the two clients at the versions the pins name, on
macOS and Linux. GitLab's native job runs from its own inputs and does not
install these two clients, so the pins act on GitHub; a client that fails its
journey leaves that job unverified rather than borrowing another peer's result.
The Renovate image runs only in the local `mise run dependencies:check` and
`mise run dependencies:inspect` gates; it appears in the mise configuration
alone, no pipeline declaration carries it, and no CI job in this repository
runs it.
