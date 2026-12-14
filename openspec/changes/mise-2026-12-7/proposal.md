## Why

The macOS ARM64 CI host's shared Homebrew Mise moved to 2026.12.7 on
2026-12-14 (CST). Who upgraded it is not known; asked on 2026-12-14, neither the
workstation's supply-chain owner nor dmgr's maintainer did it or plans to roll
it back, and dmgr declares 2026.12.7 for itself. Every AIGW job on that host
verifies the executable it runs by version and digest before any locked tool
runs, and the declaration still names 2026.12.5, so each of those jobs fails at
its first step: on `dev`, `main`, every lane and a release tag. Mise
2026.12.7 was published on 2026-12-12 and is the latest stable release.

## What Changes

- Pin the GitLab Linux image to `2026.12.7-debian` by index digest in
  `.config/ci/pipeline.cue`; the release GitHub's jobs install with
  `jdx/mise-action` follows from the tag, and the action stays at v5.6.0, the
  release whose tag names commit `138657d3…`; v5.6.1 appeared on 2026-12-14 and
  is left to the supply lane.
- Pin the macOS host's shared Homebrew Mise by the digest of its 2026.12.7 build.
- Regenerate both pipelines, and record the macOS preflight's new text digest in
  `.config/ci/retained-steps.toml`.
- Record the move in `CHANGELOG.md` under `[Unreleased]`.

No product behavior changes, and nothing breaks for a user. The Change reuses
the verification that `mise-2026-12-5` built and adds no mechanism. Out of scope: the workstation's Mise and the
host's Homebrew installation, which other owners keep; the repository's Mise
floor `min_version`; every other dependency.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The metadata sets `skip_specs`: the accepted `supply-chain` requirement
"Latest stable repository-owned supply chain" already states this behavior in
its scenarios "A declared stable dependency advances" and "A runner-owned tool
advances with its declaration".

## Impact

`.config/ci/pipeline.cue`, `.github/workflows/verify.yml`,
`.github/workflows/release.yml`, `.gitlab-ci.yml`,
`.config/ci/retained-steps.toml` and `CHANGELOG.md`. A pipeline created before
this Change lands still verifies 2026.12.5 and fails on the macOS host. It
lands after `bind-ethos-beta-15` (design D5).
