## Context

Sources read on 2026-12-10 between 11:19 and 11:40 CST at `dev 046223023`. The floor at 11:19 (03:19Z) admits a
release published at or before 2026-12-09T03:19Z.

- Renovate 45.19.1's dry run, 11:22 (`build/evidence/supply-chain-20261210/` in the lane): two updates found and
  nine held by the age. Found: `@openai/codex` 0.175.0 and Hermes v1.0.0. Held: the Mise image 2026.12.6
  (2026-12-09T11:52Z), golangci-lint v2.16.0 (12:45Z), `x/crypto` v0.61.0 (16:39Z), `x/term` v0.49.0 (15:59Z),
  `x/tools` v0.54.0 (23:22Z), `tar` 8.1.6 (15:46Z), `js-yaml` 5.6.0 (16:32Z), glab v1.138.0 (20:32Z), and the
  Renovate image 45.25.3, whose registry publishes no time.
- npm: `@openai/codex` 0.175.0 published 2026-12-09T02:00:04Z; GitHub release `rust-v0.175.0` 2026-12-09T01:53:45Z.
- Codex 0.175.0's release note: new features, bug fixes, and under Chores it deprecates `-c`/`--config` for
  non-legacy keys and removes the legacy `codex cloud` and `codex apply` commands.
- Codex 0.175.0's source, `codex-rs/utils/cli/src/legacy_fields.rs` and `config_override.rs`: `-c` accepts only keys
  on a frozen list, and the `app-server` subcommand skips the check. `sqlite_home`, `log_dir`, `approval_policy` and
  `features.memories` are on the list.
- The host, 11:35: `codex --version` reads `codex-cli 0.175.0`; `codex exec --help` lists every flag AIGW passes;
  `aigw check codex --depth client` passed, including native file-tool execution.
- AIGW's own code passes `-c` only in `internal/adapter/codex/client.go` and `catalog.go`, for those four keys and
  `model_catalog_json`, and runs `exec`; it calls neither `codex cloud` nor `codex apply`.

## Goals / Non-Goals

**Goals:**

- The native clients at the latest stable releases the floor admits.

**Non-Goals:**

- Hermes v1.0.0: a major release whose move needs the native-client acceptance, in its own Change.
- A change of a supply rule; the supply of openai-responses-proxy.

## Decisions

1. **Take Codex 0.175.0 now.** It is the only candidate past the floor, and its two removals reach no AIGW path.
2. **Prove the `-c` contract against the client, not only the source.** The source list says which keys survive;
   the real client check at depth `client` says the check's own session works, which is what AIGW runs.
3. **Move the native client inside the CUE authority**, so both pipelines are generated from one declaration.

## Risks / Trade-offs

- Codex 0.175.0 may reject a key that a later AIGW release adds to `-c`; the frozen list is Codex's, and the check's
  use of `-c` is pinned by `internal/adapter/codex/client_test.go`.
- The rest of the round waits for ages that end between 19:52 CST on 2026-12-10 and 07:22 CST on 2026-12-11.

## Migration Plan

The pipelines install 0.175.0 for the native acceptance; no installed client changes with this landing.
