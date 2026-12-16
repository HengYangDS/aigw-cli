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
- `aigw credential` writes the Token to `invocation.Context.Out`. Four clients call it: Claude Code's `apiKeyHelper`,
  Codex's auth command and Hermes's credential command, whose native journeys start it with a pipe for standard
  output, and Claude Desktop's `inferenceCredentialHelper`, which AIGW cannot start (its acceptance is inside the app),
  so how Desktop connects the helper's output is not observed. The context records whether standard input is a
  terminal (`Interactive`) and nothing about standard output.

## Goals / Non-Goals

**Goals:** each of the three fixes lands at the one place that owns its rule, and each is pinned by a test that fails
without it.

**Non-goals:**

- Redacting `ANTHROPIC_CUSTOM_HEADERS` values that a provider echoes in an error body. With the variable gone from
  the caller's environment that the check passes on, there is nothing of the caller's to echo; a header that the
  user's own `settings.json` sets in its `env` block is out of scope, as is whether Claude Code applies that block
  under `--bare`.
- Removing the header from a user's real Claude Code sessions. AIGW does not own the user's shell, and a gateway user
  may need the header there.
- Hiding the Token from a person who redirects the command to a file on purpose. The refusal is for the accidental
  case, a terminal; a pipe or a file is how the protocol works.

## Decisions

### A failed client-file rollback keeps the Token, in both deferred rollbacks

Each `defer` asks `keptTokens` which of the Tokens it stored stay, keeps those, takes back the rest, and joins a
`platform.KeptError` naming the kept providers, which the terminal states in the failure's impact instead of
"credentials were rolled back". Nothing stays unless the failure wraps `adapter.ErrProjectionRollbackFailed` (the
same test by which the transaction keeps the entrypoint). Then every Token stays when the configuration could not be
restored, since it still holds the command's change; otherwise each Token stays whose provider the configuration it
was restored to names, decided per provider. A setup on an empty home that fails this way restores a configuration
without the provider, so no entrypoint can return its Token, and it leaves; a setup that adds provider B beside an
already configured A keeps A's Token and takes back B's. `secret.ReplaceKeeping` gives the setup a compensation that
puts back every Token but the kept ones, and keeps the backend choice while any Token stays in it; `secret.Replace`
keeps its signature for the other callers.

- Alternative: move the Token's undo into the transaction beside the entrypoint's. That would give one owner for both,
  but `commit` does not know which Tokens this command stored, and the selection path stores one before it computes
  the desired configuration. Passing the undo down widens `commit` for two callers; a guard in each `defer` does not.
- The kept Token is the one this command stored, which may have replaced an older Token of the same provider. The
  older one is not put back: the command validated the new Token before storing it, and a client file that survived
  the failure was written for the command's configuration, not the one before it.

### The custom-header variable leaves through `WithoutParentSession`, not `managedEnvironmentKeys`

`managedEnvironmentKeys` lists keys that AIGW writes into Claude Code's settings file and withdraws; adding the header
there would make the adapter treat a user's own settings entry as AIGW's. The deletion is one more unconditional name
in the function that already removes the parent session's names, and its comment says why: the check verifies the
files AIGW wrote, and a header the caller set is not one of them.

A failed session whose caller set the header says that the check started Claude Code without it, naming the variable
and never its value, before the retry command: a gateway that routes on the header refuses the session, and nothing
else in the failure would name the cause. The local depth does not report the header. A gateway user sets it on purpose for their real sessions (a non-goal
below), and it does not replace the Token; listing it among the conflicting variables would fail every client's local
check for that user.

- Alternative: add it to `conflictingVariables`. That fails the local depth for every client, Codex included, which
  never reads the header, and tells the user to remove a setting the gateway needs.

### The credential command refuses a terminal by observing its own output

`invocation.Context` gains `OutputTerminal bool`. `App` fills it from its own output, `os.Stdout` in `NewDefault` beside
`Out`, and `run` in `cmd/aigw` reads it again from the stdout that it sets as `Out`, so the field always describes the
writer the command writes to. The command checks it after it admits the client and before it reads the
configuration or the Token, so a refusal reads nothing. The refusal is a `terminal.ProblemError` that names `aigw check <client> --depth local`.

- Alternative: test `runtime.Out` for an `*os.File` inside the command. That ties the command to the process's own
  stream and cannot be driven from a test without a pseudo-terminal; the context field is how the other
  terminal-sensitive commands already learn about their streams.
- Alternative: write to the terminal but mask the value. The protocol has one output, the Token, so a masked value is
  only an error that looks like success to a person.

### The two added requirements belong to `secret-storage`

Both state what happens to a stored Token: when a failure keeps it, and where the credential command may write it.
They first went to `projection-format`, whose own subject is the client files; archived there, that specification
reached 536 non-blank lines against the 500-line ceiling, and the proof's static analysis refused it. In
`secret-storage`, beside "Credential compensation is postimage-guarded", it holds 399. The reference to the
credential command's endpoint rule names `projection-format`, which keeps that rule.

- Alternative: shorten `projection-format` to make room. That rewrites accepted requirements that this Change does
  not otherwise touch, and leaves the Token rules in a specification about files.

## Risks / Trade-offs

- [A user relied on reading the Token by hand in a terminal] → The refusal names the inspection command; anyone who
  needs the raw value can still pipe it, which is a deliberate act.
- [A client that starts the helper on a pseudo-terminal] → Claude Code, Codex and Hermes use a pipe, verified by
  their native journeys, which would fail at once if that changed. Claude Desktop is not observed: if it gave the
  helper a terminal, its authentication would fail with the refusal's message, and the next Desktop acceptance would
  show it.
- [A kept Token outlives the failure] → The error names its provider, and the next successful setup or selection
  replaces it.
- [The configuration's restore is reported as one outcome] → When the configuration file is restored but its backup
  or checkpoint is not, `restored` is false and every stored Token stays, although a provider the file no longer names
  has no reader. Mutations hold the configuration lock, so this needs a concurrent edit; the error still names each
  kept Token, and `aigw provider remove` takes one back.

## Migration Plan

None. The change ships in the next release; rolling back that release restores the earlier behavior.
