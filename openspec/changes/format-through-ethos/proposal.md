## Why

Two owners decide how this repository's text is formatted, and they disagree. The
repository's own `tools/ci format` and `check-format` run Prettier over the Git
inventory except the OpenSpec archive, and `check-toml` runs Taplo's format check.
ETHOS, which this repository declares as its governing tool, owns the same decision
through its format ownership: `ethos lane format` and the full proof's format gates
leave official OpenSpec artifacts to OpenSpec and require asterisk emphasis there.
On 2026-12-10 the repository's check rewrote two emphasis markers in an active
Change's design to underscores, and the full proof then refused them (MD049). Single
emphasis in active OpenSpec Markdown can satisfy one owner but never both.

The canonical requirement "repository text quality has one mature owner per concern"
already forbids a repository-specific analyzer that duplicates a mature tool's
responsibility.

## What Changes

- The quality graph's `format` gate runs `ethos lane format --check`. The `toml` gate
  keeps Taplo's lint for every TOML file and its layout check for
  `.config/mise/mise.lock`, the one file ETHOS's ownership leaves to the package
  manager.
- `mise run fix` applies the same ownership with `ethos lane format --apply`, after the
  release-age fill it already runs.
- Every CI job that runs the portable quality tools enables `http:ethos`, so local and
  hosted verification each run the same check independently.
- **BREAKING** for contributors: `go run ./tools/ci format .` and `check-format .` are
  removed with `tools/ci/format.mjs` and `.config/checks/prettier/prettierignore`;
  `mise run fix` and `mise run check` remain the entry points.
- `CONTRIBUTING.md`, the text policy and the change policy name ETHOS as the format
  owner.

Out of scope: Markdown lint, spelling and link checks, which are separate concerns; the
`.json5` Renovate configuration, which ETHOS's format ownership does not yet cover (see
design.md); the product's behavior.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `repository-organization`: native Markdown formatting is selected by ETHOS's format
  ownership, and official OpenSpec artifacts keep their owner's bytes.
- `product-quality`: OpenSpec artifacts, active and archived, stay outside formatter
  rewriting.

## Impact

`tools/ci` (format modes, the `format` and `toml` gates, their tests),
`.config/mise/config.toml` (`fix`), `.config/ci/pipeline.cue` and the CI files it
projects, `.config/checks/prettier/prettierignore` (removed), the three documents above,
and `CHANGELOG.md`. Each CI job that enables the portable quality tools downloads the
ETHOS release once per cache key: 389,950,241 bytes on Linux x64 and 277,708,114 bytes
on macOS arm64.
