## Context

See `proposal.md` - Why. The example is a literal string in `internal/cli/provider/balance.go`; nothing reads it
programmatically and `aigw provider balance --help` prints it. The `provider` commands' other examples name a
provider id (`dmxapi`, `ucloud`), and those commands do not depend on a probe being present. `provider balance` does:
a provider without a balance probe answers `no_probe`.

## Goals / Non-Goals

### Goals

- The example runs as written and shows an answer the named provider can give.

### Non-Goals

- The behavior, probes, output and tests of `provider balance`.
- The examples of the other `provider` commands.

## Decisions

- **Name `dmxapi` and drop the second provider**, so the third line reads `aigw provider balance dmxapi --json`.
  - _Why not `ucloud`_: it has no balance probe, so the command answers `no_probe` for it, which is the misleading
    answer this Change removes.
  - _Why not `aihubmix`_: it has a probe, but reading it needs a system access token the owner has not supplied, so
    the example would fail on a credential it does not mention.
  - _Why not placeholder ids such as `provider-a`_: every other `provider` example names a real id, so placeholders
    would read as a different convention in one command only.

## Risks / Trade-offs

- [The example shows one provider, not argument plural] → The `Long` text already says "every provider, or of those
  named"; the example's job is a runnable line.
- [A future balance provider arrives and the example is not updated] → No mitigation needed: the example names a
  provider that has a probe today, and a stale example is visible in `--help`.
