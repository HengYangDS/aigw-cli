# Design

## Context

See proposal.md for why. Four facts in the code shape the approach.

- `guidedSetup.check` finds the command tree's `check <client>` and calls its `RunE` directly
  (`internal/cli/setup/guided.go`). The command binds `--depth` to its options only through flag parsing
  (`internal/cli/check/check.go`), and `parseDepth` treats an unset depth as `model`. The setup test registered a
  `check` command with no flags, which is why the test could not tell what depth setup used.
- `internal/cli/check/ladder.go`'s `remote` already sets `r.deeper` when the endpoint depth is skipped (a 404 on
  Claude Code's model list, or an external credential helper), through `deeperCheck`, which names
  `aigw check <client>` or a deeper depth. A healthy endpoint pass leaves `r.deeper` empty, so the output has neither
  a `Deeper check` line nor a `Next` section.
- `stopWithoutClient` writes the Token before it commits the provider, and `Synchronizer.Commit` refuses to write
  when the stored configuration no longer matches the one that setup read. `secret.Replace` returns the undo that
  restores the previous Token or removes a new one. `selection.go` keeps that undo and joins a `platform.FailedUndo`
  on failure; `provider add` adds the impact "Nothing was saved; the Token was deleted again."
- `program.PlanUninstall` lstat's the target and its rollback copy and returns the files present. `self uninstall`
  called `os.Stat` for its result and `PlanUninstall` only in the preview.

## Goals / Non-Goals

**Goals:** each fix lands at the one place that owns its rule (check owns what proves more; setup owns its check
depth and the undo of the Token it stored; program owns whether a file is present), and each is pinned by a test that
fails without it.

**Non-goals:**

- Changing `aigw check`'s default depth, which `cli-readiness` keeps at `model` with its quota warning.
- Naming a deeper check after a `local`-depth pass. The audit asks for the model check after setup's endpoint check,
  and a successful local pass already leaves the choice of depth to the person.
- Changing how uninstall treats a symbolic link that leads to an existing file: `os.Stat` and `os.Lstat` agree that
  the path holds a file, and `os.Remove` removes the link in both the old and the new code.

## Decisions

### Setup sets check's depth through the flag that owns it

`guidedSetup.check` calls `check.Flags().Set("depth", "endpoint")` before `RunE`, and returns the error if the flag
does not exist. The `check` command stays the one owner of its options: setup does not build a checker or call an
internal function, and the output, the JSON document and the exit status are the ones `aigw check <client> --depth
endpoint` gives.

- Alternative: call check's internal run with a depth value. That would bypass the command's flag binding and give
  setup a second way into check's options; a command tree whose `check` lacks the flag would fail silently instead of
  at `Set`.
- The endpoint depth sends one authenticated request without a model, which proves the Token and the endpoint and
  spends no inference quota. The model depth remains one command away, named by check itself (below).

### The next step belongs to check

`ladder.remote`'s healthy endpoint branch sets `r.deeper = c.deeperCheck(r.spec.ID, depthModel)`, as its 404 skip
branch already does. When the requested depth runs the model depth, `deeperCheck` returns empty and the later
`r.deeper = ""` clears it; at the endpoint depth the output and `next_action` name `aigw check <client>`, or the check
that keeps `--model` and `--token-stdin` for a named model with a one-time Token.

- Alternative: setup renders its own `Next` after check passes. Rejected: when Claude Code's endpoint lists no models,
  check skips the endpoint depth and already prints a `Next` section, so setup would print a second one. Naming the
  deeper check in check keeps one owner for what proves more.
- `renderSaved` says "Saved; the check below checks <client> at the endpoint without an inference request." The old
  message said the check tells whether the client works, which an endpoint request does not show; "checks" stays true
  when the endpoint depth is skipped.

### A failed provider commit removes the Token that the stop path stored

`stopWithoutClient` keeps `restore, err := secret.Replace(...)` and notes whether a Token existed before, as
`provider add` does. When `provider.added` and the `Commit` fails, it calls `restore()` and builds a structured
problem whose fix is `invocation.Retry(g.cmd, nil)` (`aigw setup`, which adds the provider and selects a model). When
the undo succeeded, the impact is "Nothing was saved; the Token was deleted again." (or "the previous Token was put
back"); when it failed, the title is "provider <id> was not added, and the Token stays stored" and the evidence names
the undo failure, as `provider add`'s `saveFailure` does. `provider`'s `saveFailure` now uses the fix its callers pass
in its all-undone branch too, instead of the generic `aigw check` fallback. When the provider already exists, no
commit happens and the asked Token stays, as today. No client file is written on this path, so the exception for a
Token that a client file may still read does not apply.

- Alternative: route the stop path through `Synchronizer.Setup`. `Setup` always commits and reconciles changed
  clients; this path changes no client and stores a Token for an existing provider without any commit, which `Setup`
  does not express. The stop path's Commit call is already the one transaction it needs.

### One PlanUninstall decides what is there

`uninstall.go` calls `program.PlanUninstall(target)` once, before the configuration is inspected, and derives
`programFound` from whether the returned list contains the target. The preview receives that value instead of
recomputing `removed[0] == target`. `PlanUninstall` is the same function that produces the preview's removable list,
so the preview, the run's JSON and the removal agree on whether the target is a program file.

### Review answers

A fresh review of `b767ed52b` raised no must-fix and three should-fix items, all answered in code: the failed stop
above, the onboarding delta keeping the accepted requirement wording verbatim, and the dangling-link scenario naming
the preview and the uninstall's JSON rather than text output. Two nice-to-haves are left out: a native client that
already knows its local result still steps through `aigw check <client>` before the model check, and
`incompleteUninstall`'s JSON has no dangling-link test.
A second look at `cf7ca3686` said ship and noted that the previous-Token claim read an existing but empty slot as a
previous Token; `stopWithoutClient` now takes it from `secret.ObserveToken(...).Usable()` right before `secret.Replace`,
as `secret.Replace`'s own undo decides.

## Risks / Trade-offs

- `aigw check --depth endpoint` adds a `Deeper check` line and a `Next` section to its text output and `next_action`
  to its JSON for every client that passed the endpoint depth. Existing goldens in `check.txtar` change, and a tool
  that follows `next_action` will run the model depth next, which spends quota; the spec's ladder says the default
  already spends it.
- The saved message and the check output now describe an endpoint proof, not a working client. A person who wants
  the model proof follows the named next check.
