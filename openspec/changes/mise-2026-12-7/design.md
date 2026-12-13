## Context

| Fact              | Value                                                                   | Read                                                           |
| ----------------- | ----------------------------------------------------------------------- | -------------------------------------------------------------- |
| Release           | Mise `v2026.12.7`, not a prerelease, published 2026-12-12T11:45:03Z     | `gh release view -R jdx/mise`, 2026-12-13T23:1xZ               |
| Linux image       | `jdxcode/mise:2026.12.7-debian`, index `sha256:84fba520…`               | `docker buildx imagetools inspect`, same read                  |
| macOS host Mise   | 2026.12.7, `sha256:98b08e96…`, linked into the host's Homebrew on 12-13 | `prlctl exec` on "CI macOS ARM64", 2026-12-13T22:5xZ           |
| `jdx/mise-action` | v5.6.0 at `138657d3…`, the latest release                               | `gh release list -R jdx/mise-action`, same read as the release |
| Declared now      | 2026.12.5 for the image, the action's input and the macOS check         | `.config/ci/pipeline.cue` on `dev` `601a8d94a`                 |

The host's shared Mise belongs to its Homebrew installation, which AIGW does
not own (`mise-2026-12-5`, design "Verify the shared executable"). Who
upgraded it is not known; no owner asked on 2026-12-14 plans to roll it back.

## Goals / Non-Goals

**Goals:** Every Forge job runs Mise 2026.12.7 and fails before the locked
toolchain installs if it would run another release.

**Non-Goals:** No change to the host's or the workstation's Mise, to the
repository's Mise floor, to how each Forge obtains Mise, or to any other
dependency.

## Decisions

**D1 — Follow the host, in one declaration.** `miseVersion` still derives from
the image tag, so the image, the action's input and the macOS version check
move together, and the macOS digest moves beside them. Rolling the host back to
2026.12.5 is not this repository's to do, and dmgr declares 2026.12.7.

**D2 — The digest names Homebrew's build.** As in `mise-2026-12-5`, the
macOS check pins the digest of the Homebrew executable, read on the host, not
the release asset.

**D3 — The preflight's record moves with its text.** The macOS preflight's
text contains the digest and the version, so its entry in
`.config/ci/retained-steps.toml` names the new text digest; its reason and
owner are unchanged.

## Verification

- `go run ./tools/ci project --check` reports no drift, and the generated
  pipelines name 2026.12.7 and the new digests only.
- The readiness proof reports no retained-step gap.
- `go run ./tools/ci check-release-age .` and `mise run dependencies:check`
  pass, and `mise run check` passes on the lane head.

## Risks / Trade-offs

- **The host can move again.** A later Homebrew upgrade fails AIGW's macOS
  jobs at their first step until the declaration follows, as this one did; that
  is the accepted cost of not owning a copy (`mise-2026-12-5`).
- **Pipelines created before this lands keep failing on macOS.** A retry of such
  a pipeline verifies 2026.12.5; a new pipeline on a head that contains this
  Change passes the check.
