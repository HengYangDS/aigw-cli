## Why

CI is the last place on Mise 2026.12.2: the GitLab Linux image tag, which also
names the release GitHub's jobs install. The macOS ARM64 CI host's shared
Homebrew Mise is already 2026.12.5 (read 2026-12-09 13:49), and this
workstation's is 2026.12.5 (13:52).

AIGW also keeps its own Mise executables for that host, one directory per
release, left from `mise-2026-11-7` and `mise-2026-11-14`. The reason recorded
in 2026-11-13 was that the host's shared Mise is another owner's and no job
checks it, so AIGW's jobs could silently run a release that every other Forge
job does not. Verification, not ownership, answers that: a job that checks the
digest and version of the executable it is about to run fails closed exactly as
well, and costs no host install per release. Two release directories now sit on
the host with no job of a new declaration using them.

## What Changes

- Pin the GitLab Linux image to `2026.12.5-debian` by index digest; the version
  that GitHub's mise-action installs follows from the tag.
- Pin `jdx/mise-action` v5.6.0 by its commit.
- Verify the host's shared Mise (`/opt/homebrew/bin/mise`) by digest and version
  in each macOS preflight, instead of running AIGW's own copy; a job-owned
  directory with one symlink makes the word `mise` run the verified executable.
- Modify `supply-chain`: a job verifies the Mise it runs; no requirement asks a
  runner to hold a release of its own, and a runner-held executable that no job
  consumes is removed rather than kept.
- Remove `/opt/mise-aigw-cli` from the host once this declaration lands, and the
  CUE fields that named it.

No product behavior changes.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `supply-chain`: every job verifies the Mise executable it runs by digest and
  version, whether the runner holds it or the host shares it.

## Impact

`.config/ci/pipeline.cue`, its generated projections, `.config/ci/retained-steps.toml`,
the macOS projection test, the dependency maintenance guide and `CHANGELOG.md`.
The macOS host loses a directory tree; no repository-owned executable replaces
it.
