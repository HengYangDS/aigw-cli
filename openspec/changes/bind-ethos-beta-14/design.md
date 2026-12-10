## Context

The repository declares every other tool it uses by version in
`.config/mise/config.toml`, with `locked = true`. ETHOS was the exception: it governs
the repository through `.ethos/`, but no config entry named it, so Mise refused to
run it.

## Goals / Non-Goals

**Goals:**

- `mise exec -- ethos` runs 0.2.0-beta.14 in this repository without an absolute
  installation path.
- The declaration, the lock and `ethos/runtime/CURRENT` name one release, so no
  reader has to reconcile two.

**Non-Goals:**

- Moving the runtime selection, changing the product, its tests or its release.
- Declaring any other tool differently from how it is declared today.

## Decisions

**`http:ethos` rather than `github:HengYangDS/ethos`.** Both keys fetch the same
release tarballs; `http:` reads them over HTTPS with the checksums in the config,
which needs no GitHub API token in CI or on a developer machine. Eight of the twelve
governed repositories use this key, so a reader meets one shape.

**`0.2.0-beta.14`, the release the Git common-dir already selects.** Declaring a
different version than `ethos/runtime/CURRENT` would let `mise exec -- ethos` and the
repository's selected runtime disagree, which is the confusion this Change removes.

**Three platform rows with the release's checksums.** Mise resolves a platform row
only for the platforms `lockfile_platforms` names (`linux-arm64`, `linux-x64`,
`macos-arm64`), and `locked = true` refuses an install whose digest differs from the
declared one. The digests are the release's `SHA256SUMS`.

**Lock only this tool.** `mise lock http:ethos` writes the one entry; a bare
`mise lock` re-resolves every tool and would mix this Change with unrelated version
moves.

**An executable version probe for the declared tool.** `tools/ci` refuses a declared
tool that no probe observes, so the probe table gains `ethos --version`, whose first
field is the release Mise installed.

## Verification

- `mise exec -- ethos --version` in this worktree reads `0.2.0-beta.14`.
- `mise lock --check` exits 0, and the lock diff holds only the `http:ethos` entry.
- `mise run check` passes on the lane head.

## Risks / Trade-offs

If the declared checksum or URL disagreed with the release, `mise install --locked`
would refuse rather than run a substituted archive; the check exercises exactly that
path, so a wrong digest surfaces before the archive step.
