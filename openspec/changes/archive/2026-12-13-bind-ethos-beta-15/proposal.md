## Why

ETHOS 0.2.0-beta.15 was published on 2026-12-13, and the Git common-dir of this
repository already selects it: `ethos/runtime/CURRENT` names runtime
`fda39382a918af5f`, with 0.2.0-beta.14 kept as the rollback. The tracked
declaration still names 0.2.0-beta.14 through the `[tools."http:ethos"]` table, so
`mise exec -- ethos` and the selected runtime name two releases.

beta.15 reads `http:ethos` only as the legacy form. Its runtime selection follows an
accepted pin only in the `github:HengYangDS/ethos` form, with a lock entry that
records that the release's archives were verified against their GitHub
attestation, and its paradigm repair moves an
`http:ethos` table to that form.

## What Changes

- `.config/mise/config.toml` takes the move that `ethos lane repair-paradigm --pin`,
  run from beta.15, plans: it drops the `[tools."http:ethos"]` table and its three
  platform rows, declares `"github:HengYangDS/ethos" = "0.2.0-beta.15"` and sets
  `locked_verify_provenance = true`.
- `mise lock`, the writer's follow-up, writes the release's platform entries
  with their checksums and `provenance = "github-attestations"`; the stale
  `http:ethos` entry leaves the lock, and 24 platform entries, of eight of the
  tools that record no provenance, gain `checksum_source = "mise-versions"` with
  unchanged checksums (design D3).
- GitLab jobs set `MISE_LOCKED_VERIFY_PROVENANCE=false`, since they hold no GitHub
  token: they trust the provenance the lock recorded, as before.
- A Renovate package rule leaves `github:HengYangDS/ethos` to ETHOS's own writer.
- The CI graph in `.config/ci/pipeline.cue` names the tool by its new key, and
  `go run ./tools/ci project` writes the two generated pipelines from it.
- `tools/ci`'s version probe and the format gate's test name the new key, and
  `requireMiseTool` fails on a name that is not a declared tool.
- `docs/governance/dependency-maintenance.md` states that ETHOS's own releases do
  not wait for the declared release age.
- The supply-chain requirement that names `http:ethos` is restated for the pin.
- `CHANGELOG.md` records the move under `[Unreleased]`.

Out of scope: the runtime selection, which already reads beta.15; the product's
behavior; the release; the draft Change `history-rebuild`, whose context names the
release it read on its own date; the 36 page repairs the same writer plans in
`docs/`, which its patch admission refuses in this repository (design D2).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `supply-chain`: the repository declares its ETHOS runtime as the
  `github:HengYangDS/ethos` pin that ETHOS writes, locked with the release's
  attestation.

## Impact

- `.config/mise/config.toml` and `.config/mise/mise.lock`: one tool changes form
  and release, and one setting is added.
- `.config/ci/pipeline.cue`, `.github/workflows/verify.yml` and `.gitlab-ci.yml`:
  the enabled-tool lists name the new key, and GitLab's variables gain one.
- `.config/checks/renovate/renovate.json5`: one package rule.
- `tools/ci/toolchain_test.go` and `tools/ci/format_test.go`: the tool key and
  the helper's refusal.
- `docs/governance/dependency-maintenance.md`, `openspec/specs/supply-chain/spec.md`
  and `CHANGELOG.md`.
- No product code changes. A job or developer install of a tool not yet
  installed re-verifies its recorded provenance, except on GitLab: a GitHub
  attestation through the GitHub API, an SLSA file from the release's download
  page (design D3).
