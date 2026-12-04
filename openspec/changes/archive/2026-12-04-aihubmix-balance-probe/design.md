## Context

`internal/balanceprobe` bundles one probe, DMXAPI's, behind `diagnostic.Report` and `diagnostic.Credential`. DMXAPI
runs `new-api`: its probe reads `/api/user/self` and searches the account's Tokens for AIGW's, sending the balance token
as a bearer token and the user ID in two headers. Everything around the probe took that shape as the contract:
`secret` refuses a balance credential without a user ID, the environment backend needs both variables,
`aigw provider edit` takes `--balance-token-stdin` only with `--balance-user-id`, `aigw provider balance` always reads
the provider's Token, every report carries a Token quota, and five fix strings name both flags or both variables.

AIHubMix runs a `one-api` fork. Its documentation (the [command-line guide](https://docs.aihubmix.com/en/api/Cli), read
2026-12-05, and its [`/api/user/self` reference](https://docs.aihubmix.com/en/api/CliEndpoints/get-self)) gives
`GET https://aihubmix.com/api/user/self`, with `https://api.aihubmix.com` as the alternative host, authenticated by the
account's system access token sent raw in `Authorization` with no user header, answering
`{success, message, data: {quota, used_quota, request_count, ...}}`; `/api/status` gives `quota_per_unit` 500,000. The
system access token is generated once on the account settings page and is account-wide. The guide's key list
(`/api/token/`) returns no key, so no Token can be matched to AIGW's.

## Goals / Non-Goals

**Goals:** an AIHubMix account balance in `aigw provider balance`, through the same contract and the same request
handling as DMXAPI's; the user ID and the provider's Token read only by a probe that needs them, with every rule and
fix derived from one declaration per probe.

**Non-Goals:** an AIHubMix Token quota; probes for Suhe.AI or UCloud, whose account APIs answered HTTP 404 to the
paths that `new-api` and `one-api` use; any change to how DMXAPI is probed or reported beyond the shared reading of
its account answer (D4).

## Decisions

### D1. Each probe declares what it reads

`diagnostic.Reads{UserID, Token bool}` names what a probe reads beside its balance token: the balance user ID, and
the provider's Token, which a probe reads to find it among the account's Tokens. Each probe package exports its
`Reads`; the registry pairs it with the probe, and `balanceprobe.Reads(kind)` returns it with whether this build has
the probe. DMXAPI reads both, AIHubMix neither. Everything else derives from it: the flags of `aigw provider edit`
(D6), the environment variables (D5), each fix (D7) and whether `aigw provider balance` reads the Token. A probe's
needs live with the probe, and no other package carries a per-provider rule.

Rejected: keeping every credential at two fields and sending AIHubMix a user ID that it ignores. That would make the
operator supply a value that has no meaning at AIHubMix and keep five fix strings wrong for it.

### D2. The AIHubMix probe reads the account balance and nothing else

`internal/balanceprobe/aihubmix` sends `GET {base_url}/api/user/self` with `Authorization: <balance token>`, as the
documentation shows, and reports `quota / 500000` dollars. `success: false` is a `RefusedError` with the redacted
message, as DMXAPI's is; a status outside 2xx is a `StatusError`, so HTTP 401 and 403 send the operator to new balance
credentials through the existing `probeFix`. An answer without `success`, or a successful one without `data.quota`,
is not the account API's: it fails without being a refusal, so its fix points at the probe's settings, and it is
never reported as a balance of zero. The probe does not read `/api/status` on each call: 500,000 is the unit
of `one-api` and `new-api` alike, and DMXAPI's probe fixes it the same way.

Not taken: `GET /dashboard/billing/remain` with the inference key, which third-party tools
([aihubmix-usage](https://github.com/GoldenStain/aihubmix-usage),
[CodexBar PR 3202](https://github.com/steipete/CodexBar/pull/3202),
[llm-status-board PR 5](https://github.com/sdogsq/llm-status-board/pull/5)) read, because AIHubMix documents no such
endpoint; and the key list, which carries no key to match and whose `used_quota` one of those tools reports as not
maintained. A Token quota that AIGW cannot attribute to its own Token would be a number without a meaning.

### D3. A report carries a Token quota only when the provider reports one

`diagnostic.Report` becomes `{AccountBalance float64; Token *TokenReport}`, and `TokenReport` holds the seven Token
fields that `Report` held. DMXAPI's probe fills it; AIHubMix's leaves it nil. `aigw provider balance` writes the
balance and then an information row, "Token quota: Not reported by this provider"; its JSON omits `token`. Because a
reported provider's document can now lack `token`, `schema_version` of `aigw provider balance` becomes 3, as
"A document's fields change" in `command-output` requires.

### D4. One request function and one account reader for every probe

`diagnostic.GetJSON` sends a probe's prepared request through the `Sender`, turns a missing response into
`UnreachableError` and a status outside 2xx into `StatusError` with the start of the body, decodes at most 2 MiB into
the target, and redacts the credential values that the probe names from every error. The probe builds the request
with its own headers and names its platform for the messages. DMXAPI's `getJSON` becomes a call to it, unchanged in
behavior; its tests keep passing unchanged.

`diagnostic.AccountQuota` reads `{success, message, data: {quota}}`, the account answer that both probes read, with
the checks of D2. The review of this Change found that a successful answer without `data` was reported as a balance of
zero, and one without `success` as a refusal with an empty message; DMXAPI's probe had the same defect, so both now
read their account answer through this one function. A refusal without a message says "no reason given".

### D5. The balance credential needs its token; its user ID is optional in storage

`secret.DiagnosticCredential` keeps its two JSON fields, and `Get` and `Set` require only `SystemToken`: storage does
not know which probe reads the credential, and a stored credential from an earlier release keeps both fields. The
environment backend builds a credential from `AIGW_BALANCE_TOKEN_<PROVIDER>` alone or with
`AIGW_BALANCE_USER_ID_<PROVIDER>`; a user ID without a token is incomplete, and `Exists` follows the token's variable.
`aigw provider balance` reports a credential without a user ID as incomplete for a probe that reads one, naming the
missing variable or the edit that stores it.

`invocation.BalanceExists` is the one judgement of availability that `aigw provider show`, `aigw status`'s optional
diagnostics and the fixes of `aigw provider balance` share, without reading a value. With the environment backend it
requires every variable that the provider's probe requires, as before this Change for DMXAPI; with a stored backend it
observes the slot, whose contents only the probe's own read checks. A stored DMXAPI credential without a user ID can
arise only from a probe kind changed after storing; `show` then reports it stored and `balance` reports it
incomplete with the edit that fixes it.

`aigw provider balance` reads the provider's Token only for a probe that looks it up, so the requirement "Token
availability is scoped to active demand" in `secret-storage` changes with this Change.

### D6. `aigw provider edit` checks the user ID once the probe is known

Before configuration access, `checkEdit` still refuses `--balance-user-id` without `--balance-token-stdin`, a blank
user ID, and `--no-balance-token` with either. After the provider is read and before any input,
`admitBalanceChange`, which already refuses a balance token for a provider without a probe, refuses a missing
`--balance-user-id` for a probe that reads one and a given one for a probe that reads none. For a probe kind that this
build lacks, the user ID is optional: the build cannot tell, and a later build's probe reports a missing one.

### D7. Every fix names what the provider's probe reads

One function in `internal/cli/provider` gives a provider's balance edit command and, with the environment backend,
its balance variables, from `balanceprobe.Reads`; `balance`, `edit`, `show` and `aigw status`'s optional diagnostics
use it, through an exported form for `internal/cli/status`. The Keychain refusal's fix in `secret` stays free of probe
knowledge: its last step for a balance credential is `aigw provider edit <provider> --balance-token-stdin`, "with
`--balance-user-id <user-id>` when its balance probe reads one", since `provider edit` itself refuses the wrong form
before reading input. Where the caller knows the probe, `secret.AfterDeletionStore` makes the exact command the last
step: `aigw provider balance` names the probe's store command, and `aigw provider edit` names the form that it was run
with, the user ID as a placeholder, which also holds for a probe kind that this build lacks.

### D8. The team file declares the probe at `https://aihubmix.com`

`balance = { kind = 'aihubmix', base_url = 'https://aihubmix.com' }`. The inference endpoints stay at
`api.inferera.com`, the host that AIHubMix gave for them; the account API is documented only at `aihubmix.com` and
`api.aihubmix.com`.

## Risks / Trade-offs

- [Unverified against the live service] → The probe follows the documentation and is tested against a fake server
  with the documented response. A live read needs the owner's system access token; until the owner stores it after a
  release and runs `aigw provider balance aihubmix`, the live shape is unproved.
- [The system access token is account-wide] → It is stored only in the selected credential backend's balance slot,
  sent only to the probe's base URL through the `Sender`, which follows no redirect, and redacted from every error.
- [JSON consumers that require `token`] → `schema_version` 3 and a changelog entry name the change.
- [A negative balance] An overdrawn account reports a negative quota, which the text shows as `$-5.0000`; the sign is
  unambiguous, so the format stays as DMXAPI's has always been.
