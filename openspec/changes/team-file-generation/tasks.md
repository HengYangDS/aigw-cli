# Tasks

## 1. Inputs

- [x] 1.1 Add `tools/team` with an `observe` subcommand that runs `aigw model search --json` for the configured providers and writes `manifests/team-observation.toml` only when every provider's catalog was read completely; a failed or partial read exits non-zero, names the provider and writes nothing. Done when a fixture test proves the refusal on a failed source, the record for a complete document, and that no file is written on failure.
- [x] 1.2 Write `manifests/curation.toml`: per curated line the provider → family mapping, each other vendor's single family, the channel-variant rule, the recommendation order per client, and each window override with its source. Done when the `toml` gate passes and a read-only count shows every provider and every family in the current `manifests/team.toml` is named in the declaration.

## 2. Derivation

- [x] 2.1 Implement `build`: read the declaration and the observation, expand each listed variant of a declared family, emit a configuration through `store.ExportTeamFile`, and refuse a declaration that carries a model ID or a provider the observation has no record for. Report a declared hold whose catalog lists no model, and a declared protocol the catalog did not list; omit any listed family the declaration does not name, and exit non-zero under `--strict`. Done when table tests cover each refusal, a variant joining its base family, an omitted unnamed variant, the observation's added/removed report, and two runs producing identical bytes.
- [x] 2.2 Regenerate `manifests/team.toml` from the committed inputs and correct the declaration — not the file — until the derived bytes equal the previously shipped file. Done when `go run ./tools/team build --check` exits 0 against the committed file.
- [x] 2.3 Add `TestShippedTeamFileMatchesCuration` to `tools/team`: it derives from the committed inputs and compares the bytes with `manifests/team.toml`. Done when it passes under `mise run check`'s test gate, and fails after a one-byte edit of the file, then passes again once the edit is reverted.
- [x] 2.4 Add the qualification record path as one declared default with a flag that moves it, and the digest of a model's projected definition (provider, ID, family, protocols, window) as the record's key beside the model reference. Done when a test shows the same model definition produces the same digest and a changed window or protocol set produces another.

## 3. Qualification

- [x] 3.1 Implement `qualify <provider/model>`: run `aigw check --model <ref> --depth client --json`, and append one entry to the local qualification record with the model reference, its definition digest, the clients and protocols exercised, the outcome and the time. Done when a fixture test appends one entry, and a model the shipped file does not carry is refused with the models it does carry.
- [x] 3.2 Implement `verify`: compare the derived bytes with the shipped file and require a passing entry whose digest matches for every emitted model; `--strict` exits non-zero on a missing or stale entry. Done when tests cover a pass, an unqualified model and a model whose window changed after its qualification.
- [x] 3.3 Qualify every model in the shipped file on this host and confirm `verify --strict` exits 0. Done when `verify` reports every emitted model qualified and no entry stale.

## 4. Documentation

- [x] 4.1 Rewrite the refresh procedure in `docs/guides/team-file.md` as observe, edit the declaration, `build --strict`, `qualify`, `verify`, and name what the quality gate fails on. Done when the guide names each of the four commands in that order with its output, and the `markdown` and `links` gates pass.
