# Keep the Token where a client may still read it, and out of where none should

## Why

Three paths move a provider Token across a boundary it should not cross. A failed setup or selection deletes the Token
it stored even when a client file could not be restored and still calls the credential command, so that client fails
authentication while the message says the credentials were rolled back. A client-depth check of Claude Code passes the
caller's `ANTHROPIC_CUSTOM_HEADERS` to the selected provider, although the check exists to verify the files AIGW wrote
and nothing else. The hidden credential command prints the Token to whatever stream it is given, a terminal included,
although the clients that call it read through a pipe (Claude Desktop's connection is not observed). The audit of 2026-12-16 found all three, and each still holds
at dev `d0b47fd17`.

## What Changes

- A setup or a client selection whose failure includes a client file that could not be restored
  (`ErrProjectionRollbackFailed`) keeps the Token it stored and says so, as the transaction already keeps the credential
  entrypoint in that case, while the configuration that the entrypoint reads still names the Token's provider. Any
  other failure still removes that Token, as now.
- A Claude Code client-depth check starts the client without `ANTHROPIC_CUSTOM_HEADERS`. The local depth is unchanged:
  the header is a gateway user's own setting, not a credential that competes with the Token.
- **BREAKING** `aigw credential <client> <fingerprint>` refuses when its standard output is an interactive terminal,
  writes no Token, and names `aigw check <client> --depth local` as the way to inspect the credential. A pipe, a file
  or a client's helper connection behaves as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `projection-format`: two added requirements, one that a Token stays while a client file that could not be
  restored may still read it, and one that the credential command writes no Token to a terminal. The existing recovery
  and credential-command requirements are unchanged.
- `client-adapters`: the parent-session requirement names the custom-header variable among those a check removes.
- `model-selection` and `progressive-team-onboarding`: the selection and setup compensation requirements except the
  Token that the projection-format requirement keeps.

## Impact

- Code: `internal/app/synchronization/setup.go` and `selection.go` (the two deferred Token rollbacks),
  `internal/secret/replacement.go` (a compensation that keeps named accounts), `cmd/aigw/main.go` (which output is
  the terminal),
  `internal/adapter/claude/plan.go` (`WithoutParentSession`), `internal/cli/credential/credential.go` and the
  invocation context that tells it whether its output is a terminal, and `internal/terminal`, which states a kept
  Token in a failure's impact.
- Tests beside each, including `internal/adapter/claude/plan_test.go`, which today pins the header as retained.
- No configuration format, client file format, dependency or credential store changes. A person who runs
  `aigw credential` by hand in a terminal gets a refusal instead of the Token.
