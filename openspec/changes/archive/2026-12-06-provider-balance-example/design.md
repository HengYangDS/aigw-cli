## Context

See `proposal.md` - Why. The example is a literal string in `internal/cli/provider/balance.go`; nothing reads it
programmatically and `aigw provider balance --help` prints it. The examples of the other `provider` commands name a
provider id (`ucloud`, `dmxapi`, `aihubmix`), and those commands do not depend on a probe being present.
`provider balance` does: it reports `no_probe` for a provider whose configuration declares no `balance` entry, or
whose declared probe kind this build lacks.

## Goals / Non-Goals

### Goals

- The example names only providers whose balance the command can report, and keeps its form of naming several.

### Non-Goals

- The behavior, probes, output and tests of `provider balance`.
- The examples of the other `provider` commands.

## Decisions

- **Name `dmxapi` and `aihubmix`**, so the third line reads `aigw provider balance dmxapi aihubmix --json`. They are
  the providers with a `balance` entry in the shipped team file, and `aigw provider edit`'s examples already show
  storing the balance credentials of both.
  - _Why not keep `ucloud`_: its configuration declares no probe, so the command reports `no_probe` for it.
  - _Why not `dmxapi` alone_: each probe reads balance credentials that `provider edit` stores, `dmxapi`'s as much as
    `aihubmix`'s, so which providers report a balance on a given machine depends on what that machine stores, not on
    the example. One name would also leave no example of naming several providers.
  - _Why not placeholder ids such as `provider-a`_: every other `provider` example names a real id, so placeholders
    would read as a different convention in one command only.

## Risks / Trade-offs

- [A machine without one provider's balance credentials runs the example] → That provider reports `failed` with the
  fix to store them, and the other is still reported; this is the command's documented behavior.
- [The team file later drops a probe or adds one] → The example is visible in `--help`, and the Change that edits a
  `balance` entry is where it is updated.
