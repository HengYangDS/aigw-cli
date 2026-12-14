## Context

| Fact                   | Value                                                               | Read (CST)                                                        |
| ---------------------- | ------------------------------------------------------------------- | ----------------------------------------------------------------- |
| Release                | Mise `v2026.12.7`, not a prerelease, published 2026-12-12 19:45 CST | `gh release view -R jdx/mise`, 2026-12-14                         |
| Linux image            | `jdxcode/mise:2026.12.7-debian`, index `sha256:84fba520…`           | `docker buildx imagetools inspect`, same read                     |
| macOS host Mise        | 2026.12.7, `sha256:98b08e96…`                                       | `prlctl exec` on "CI macOS ARM64", 2026-12-14, twice              |
| Its install receipt    | poured from a `homebrew/core` bottle, 2026-12-14 05:44 CST          | the host's `Cellar/mise/2026.12.7/INSTALL_RECEIPT.json`, same day |
| The workstation's Mise | the same bytes, `sha256:98b08e96…`, poured from `homebrew/core`     | `/opt/homebrew/bin/mise` and its receipt, 2026-12-14              |
| `jdx/mise-action`      | v5.6.0, pinned by tag to commit `138657d3…`                         | `gh release list` and `gh api …/tags/v5.6.0`, 2026-12-14          |
| Declared now           | 2026.12.5 for the image, the action's input and the macOS check     | `.config/ci/pipeline.cue` on `dev` `601a8d94a`                    |

The workstation's receipt records its bottle poured at 2026-12-13 23:29 CST,
and 2026-12-14 is when the binary and the receipt were read. The action's
release list on the same day showed v5.6.1 published that morning; it is left
to the supply lane, and this change pins v5.6.0 by its tag's commit.

The host's shared Mise belongs to its Homebrew installation, which AIGW does
not own (`mise-2026-12-5`, design "Verify the shared executable"). The proposal
says who was asked about it.

## Goals / Non-Goals

**Goals:** Every Forge job runs Mise 2026.12.7 and fails before the locked
toolchain installs if it would run another release.

**Non-Goals:** No change to the host's or the workstation's Mise, to the
repository's Mise floor, to how each Forge obtains Mise, or to any other
dependency.

## Decisions

**D1 — Follow the host, in one declaration.** `miseVersion` still derives from
the image tag, so the image, the action's input and the macOS version check
move together, and the macOS digest moves beside them. Asking the host's owner
to hold Mise with `brew pin` was considered and not taken: nobody asked owns
the upgrade, and a pin there would hold every other project on the host to
AIGW's declaration.

**D2 — The digest names Homebrew's build.** As in `mise-2026-12-5`, the macOS
check pins the Homebrew executable, not the release asset (`sha256:4f0b25ff…`).
The host's receipt says the file was poured from a `homebrew/core` bottle, and
the workstation's Mise, poured from the same formula's bottle, has the same
bytes.

**D3 — The preflight's record moves with its text.** The macOS preflight's
text contains the digest and the version, so its entry in
`.config/ci/retained-steps.toml` names the new text digest; its reason and
owner are unchanged.

**D4 — What 2026.12.6 and 2026.12.7 change here.** Their release notes change
`mise lock` in two ways, of which one touches this repository: a lock drops a
platform row that a registry entry's `os` list excludes. The other, `--quiet`
silencing routine output, reaches nothing here, because no command in the
repository passes it. In the lane's tree, with the host's 2026.12.7,
`mise lock --platform macos-arm64`, `--platform linux-x64` and `--platform
linux-arm64`, run one at a time on a copy of the tree, each leave
`.config/mise/mise.lock` byte for byte unchanged (`cmp` reports no difference
for each). Task freshness also changed,
which can rerun a task once; the repository's tasks declare no `sources`.

**D5 — The local check of a lane on `dev` meets the ETHOS selection.** Since
2026-12-14 this repository's Git common-dir selects ETHOS 0.2.0-beta.15 while
`dev` still pins 0.2.0-beta.14. In a checkout of this repository, the
beta.14 executable that Mise runs answers `--version` with the selected
beta.15, so `TestMiseToolExecutablesMatchDeclaredVersions/http:ethos` fails in
any lane based on `dev`; outside the repository the same executable answers
beta.14. Change `bind-ethos-beta-15` moves the pin, so this Change lands after
it and checks again on that base.

## Risks / Trade-offs

- **The host can move again.** A later Homebrew upgrade fails AIGW's macOS
  jobs at their first step until the declaration follows, as this one did; that
  is the accepted cost of not owning a copy (`mise-2026-12-5`).
- **Every ref that GitLab builds on the macOS host fails until it carries this
  Change**: `dev`, `main`, a lane's proposal and a release tag alike, since
  `release-version` and `accepted-ref-parity` run there too.

## Migration Plan

1. Land this Change in `dev` on both Forges after `bind-ethos-beta-15`.
2. Read back once that the next `dev` pipeline's macOS jobs print the verified
   2026.12.7 release.
3. `main` and the next release tag carry it through the next release; no tag is
   cut from a `main` that lacks it.
