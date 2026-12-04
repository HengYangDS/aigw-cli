## Why

`aigw provider balance` reports a balance for DMXAPI only: it is the one bundled balance probe, and the team file
declares no probe for AIHubMix, Suhe.AI or UCloud. AIHubMix documents an account API that can carry one. Its
[command-line guide](https://docs.aihubmix.com/en/api/Cli) and its
[`GET /api/user/self` reference](https://docs.aihubmix.com/en/api/CliEndpoints/get-self) name
`https://aihubmix.com/api/user/self`, authenticated by an account-wide system access token sent raw in
`Authorization`, without a user ID header, and answering `{success, message, data: {quota, used_quota, ...}}`, of
which `quota` divided by the 500,000 units per dollar of `/api/status` is the balance in dollars. The same guide's
key list carries no key, so a probe cannot find AIGW's Token there and cannot report that Token's quota.

The probe contract assumes DMXAPI's shape everywhere outside the probe: every balance credential needs a user ID, in
storage, in the environment backend and in each fix, the probe always reads the provider's Token, and every report
carries a Token quota.

## What Changes

- A bundled `aihubmix` balance probe reads the account balance from `GET {base_url}/api/user/self` with the balance
  token sent raw in `Authorization`, and reports no Token quota.
- Each bundled probe declares what it reads beside its balance token: a user ID, and the provider's Token. DMXAPI
  reads both; AIHubMix reads neither. AIGW derives from that declaration which flags `aigw provider edit` takes,
  which environment variables supply the credential, which fix each failure names, and whether `aigw provider
balance` reads the provider's Token.
- A stored or environment balance credential needs its token; its user ID is optional in storage. A probe that reads
  a user ID reports a credential without one as incomplete. For a probe kind that this build lacks, the user ID is
  optional.
- A probe's report carries a Token quota only when the provider reports one. `aigw provider balance` says that the
  provider reports no Token quota, which is not a failure; its JSON omits `token` then, so its `schema_version`
  becomes 3.
- The DMXAPI probe's request and error handling move into one shared request function that both probes use, and both
  read their account answer through one function that fails, rather than reporting a balance of zero, when the answer
  lacks the account's quota; this also fixes DMXAPI's probe.
- The team file declares the AIHubMix probe with base URL `https://aihubmix.com`; credentials stay in the selected
  credential backend, which on macOS is the Keychain.

Breaking for consumers of `aigw provider balance --json`: `schema_version` 3, and `token` may be absent for a
reported provider. `aigw provider edit <provider> --balance-token-stdin` without `--balance-user-id` is refused for
DMXAPI as before, after the configuration is read rather than before; for AIHubMix it is the only accepted form.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-control-plane`: optional provider-native diagnostics add a provider that reports only its account balance.
- `secret-storage`: the balance credential's user ID is required only where the provider's probe reads one, in
  `aigw provider edit` and in the environment backend, and `aigw provider balance` reads the provider's Token only for
  a probe that looks it up.
- `credential-continuity`: recovery advice names the balance variables and flags that the provider's probe reads.
- `command-line`: `aigw provider edit` refuses `--balance-user-id` without `--balance-token-stdin` before
  configuration access; whether a provider needs the user ID is checked once its probe is known.

## Impact

- Code: `internal/balanceprobe` (registry, `diagnostic`, `dmxapi`, new `aihubmix`), `internal/secret`
  (`diagnostic.go`, `env.go`, `recovery.go`), `internal/cli/invocation/balance.go`, `internal/cli/provider`
  (`balance.go`, `edit.go`, `list.go`, `documents.go`), `internal/cli/status/status_render.go`, and their tests and
  command scripts.
- Team file: `manifests/team.toml` provider `aihubmix`.
- Documents: `docs/concepts/product-concepts.md`, `docs/guides/team-rollout.md`,
  `docs/architecture/security-model.md`, `CHANGELOG.md`.
- Specifications: the four capabilities above.
- Not covered: a live AIHubMix read. It needs a system access token that only the account owner can generate, so the
  probe is tested against a fake server, and a live read after a release stays the owner's step.
