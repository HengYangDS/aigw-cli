## Why

Every release refreshes `manifests/team.toml` by hand: an operator compares each provider's authenticated catalog with
the previous file, decides which family each curated line now holds, expands the provider's channel variants, runs a
real client turn per model, and writes the file. The rules are stated in `shipped-team-file`, the judgment lives only
in the operator's review, and the evidence lives in dated directories that no shipped file refers to. Nothing ties an
entry to the observation that admitted it, so the file's truthfulness rests on review alone: on 2026-11-27 a comparison
that covered only the lines expected to change missed a model UCloud had newly listed, and a fresh review found it.

The mechanical part of that work — what each provider lists, which variants exist, running the probe, emitting the
file — belongs to a command. The judgment — which family a curated line holds on a provider, and whether a newly
listed family is its line's successor — belongs to the owner, declared once and reviewed once.

## What Changes

- `manifests/curation.toml`, a repository-owned declaration, names each curated line and the family it holds on each
  provider, each other vendor's single family, the channel-variant rule, and each window override with its source. It
  declares judgment, not a model list.
- `manifests/team-observation.toml`, a repository-owned record, holds what each provider's authenticated catalog
  listed on each protocol, with the time of the read. It is the observation the shipped file is derived from.
- `tools/team observe` reads each configured provider's catalog through the product's own `aigw model search --json`
  and writes that record. It is the only step that needs a Token.
- `tools/team build` derives `manifests/team.toml` from the declaration and the record through the existing
  `internal/store` team-file writer. It reads no network, and the same inputs produce the same bytes. `--check`
  compares the derived bytes with the shipped file and exits non-zero on a difference.
- `tools/team qualify <provider/model>` runs the existing `aigw check --model <ref> --depth client` and records the
  outcome in a local qualification record, keyed by the model's definition.
- `tools/team verify` combines the byte comparison with a passing, current qualification for every emitted model;
  `--strict` fails on a missing or stale entry.
- **BREAKING (repository only):** `manifests/team.toml` becomes a generated file. The repository's quality gate fails
  while it differs from the projection. Applying the file to a client is unchanged.
- No product change: the command tree keeps its twelve top-level commands, the shipped file keeps `version = 9`, and
  `aigw setup --from` applies it as it stands.

## Capabilities

### New Capabilities

- `team-file-generation`: how the shipped team file is declared, observed, qualified, and held to the evidence that
  admitted each entry.

### Modified Capabilities

- `shipped-team-file`: an entry's admission evidence becomes a recorded qualification of the definition that the
  catalog lists, rather than a review of the file alone.

## Impact

`tools/team` (new, a repository tool under the same floor as `tools/release`), reuse of `internal/domain` and
`internal/store.ExportTeamFile`, the native `aigw model search --json` and `aigw check --model` commands, two new
manifest inputs, the generated `manifests/team.toml`, and the repository's Go test gate.

Authority boundary: the declaration is repository data and its judgment is the owner's; the tool reads it, cross-checks
it against the recorded catalogs, and never picks a line's successor on its own. Providers own their catalogs and
their model IDs; observation runs under the Tokens already configured, and the tool reads no Token itself.

Non-goals: a product command for the generator; pulling a team file from a URL or distributing one to another machine;
qualifying a model without a real client turn; reading a provider's catalog inside the quality gate; and changing the
team-file schema or the way `aigw setup --from` applies it.
