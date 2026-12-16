# Design

## Context

See proposal.md for why. Three facts in the current code shape the approach.

- `Synchronizer.commit` keeps the credential entrypoint when a client adapter's own rollback fails
  (`transaction.go`, `errors.Is(err, adapter.ErrProjectionRollbackFailed)`), because a client file that could not be
  restored may still call it. The Token behind that entrypoint is undone separately, by a `defer` in `Setup`
  (`setup.go`) and in `selectModel` (`selection.go`), each testing only that the command failed.
- `claude.WithoutParentSession` is the one rule by which both the client-depth check and the release journey start
  Claude Code. It removes the settings keys AIGW owns and the variables of a parent session. Claude Code adds each line
  of `ANTHROPIC_CUSTOM_HEADERS` (`Name: Value`) to every request it sends to its endpoint, and gateway documentation
  tells users to set it; the rule leaves it in place, and `plan_test.go` pins it as retained.
- `aigw credential` writes the Token to `invocation.Context.Out`. Both callers, Claude Code's `apiKeyHelper` and
  Codex's auth command, start it with a pipe for standard output. The context records whether standard input is a
  terminal (`Interactive`) and nothing about standard output.

## Goals / Non-Goals

**Goals:** each of the three fixes lands at the one place that owns its rule, and each is pinned by a test that fails
without it.

**Non-goals:**

- Redacting `ANTHROPIC_CUSTOM_HEADERS` values that a provider echoes in an error body. With the variable gone from
  the check's environment, there is nothing of the user's to echo.
- Removing the header from a user's real Claude Code sessions. AIGW does not own the user's shell, and a gateway user
  may need the header there.
- Hiding the Token from a person who redirects the command to a file on purpose. The refusal is for the accidental
  case, a terminal; a pipe or a file is how the protocol works.

## Decisions

### A failed client-file rollback keeps the Token, in both deferred rollbacks

Each `defer` keeps the Token when `keepsTokens` holds and joins a `platform.KeptError`, which the terminal states in
the failure's impact instead of "credentials were rolled back". `keepsTokens` holds when the command stored a Token,
the failure wraps `adapter.ErrProjectionRollbackFailed` (the same test by which the transaction keeps the
entrypoint), and the configuration that the entrypoint reads names every provider whose Token was stored: either the
configuration could not be restored and still holds the command's change, or the configuration it was restored to
already names them. A setup on an empty home that fails this way restores a configuration without the provider, so
no entrypoint can return its Token, and the Token leaves.

- Alternative: move the Token's undo into the transaction beside the entrypoint's. That would give one owner for both,
  but `commit` does not know which Tokens this command stored, and the selection path stores one before it computes
  the desired configuration. Passing the undo down widens `commit` for two callers; the two-line guard does not.
- The kept Token is the one this command stored, which may have replaced an older one. Putting the older one back
  would also break the surviving client file, which now names the new provider, so it is not put back either.

### The custom-header variable leaves through `WithoutParentSession`, not `managedEnvironmentKeys`

`managedEnvironmentKeys` lists keys that AIGW writes into Claude Code's settings file and withdraws; adding the header
there would make the adapter treat a user's own settings entry as AIGW's. The deletion is one more unconditional name
in the function that already removes the parent session's names, and its comment says why: the check verifies the
files AIGW wrote, and a header the caller set is not one of them.

The local depth does not report the header. A gateway user sets it on purpose for their real sessions (a non-goal
below), and it does not replace the Token; listing it among the conflicting variables would fail every client's local
check for that user.

- Alternative: add it to `conflictingVariables`. That fails the local depth for every client, Codex included, which
  never reads the header, and tells the user to remove a setting the gateway needs.

### The credential command refuses a terminal by observing its own output

`invocation.Context` gains `OutputTerminal bool`, filled at the composition root as `terminal.Interactive(os.Stdout)`,
which `App` already computes for colour. The command checks it before it reads the configuration or the Token, so a
refusal reads nothing. The refusal is a `terminal.ProblemError` that names `aigw check <client> --depth local`.

- Alternative: test `runtime.Out` for an `*os.File` inside the command. That ties the command to the process's own
  stream and cannot be driven from a test without a pseudo-terminal; the context field is how the other
  terminal-sensitive commands already learn about their streams.
- Alternative: write to the terminal but mask the value. The protocol has one output, the Token, so a masked value is
  only an error that looks like success to a person.

## Risks / Trade-offs

- [A user relied on reading the Token by hand in a terminal] → The refusal names the inspection command; anyone who
  needs the raw value can still pipe it, which is a deliberate act.
- [A client that someday starts the helper on a pseudo-terminal] → Both current callers use a pipe, verified by the
  existing client-depth journeys, which would fail at once if that changed.
- [A kept Token outlives the failure] → The error names it, and the next successful setup or selection replaces it;
  the Token the command replaced is not put back, because the surviving client file names the new provider.

## Migration Plan

None. The change ships in the next release; rolling back that release restores the earlier behavior.
