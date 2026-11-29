## Context

Sources, read on 2026-11-29: the proof of `a3cf8fdb6` (its payload's `started_after_seconds`, `duration_seconds` and
step output): static gate 0 to 251.2 s, the readiness tail to 270.5 s, `go-behavior` to 468.7 s, `node-behavior` to
477.3 s; inside the static gate, whose steps `tools/ci/execution.go` runs one after another, the selection tests took
174.7 s and performance acceptance 26.0 s. One host ticket at the same head ran `go-behavior`'s command and the
selection tests side by side: 249.7 s and 192.8 s, both passing (`build/runtime/work/proof-overlap-20261129/notes.md`
of the main checkout), each with its own TMPDIR outside the repository. An earlier run of the two at `1186e29ce` found,
after both ended, no file of the selection tests left in the worktree, and `go-behavior`'s files under
`build/runtime/tool-cache` and `build/verification/coverage`. In a proof the driver sets TMPDIR to a hidden folder under
the lane's `build/tmp/`, as `CONTRIBUTING.md` asks, so both gates make their temporary folders there.

ETHOS 0.2.0-beta.12 (installation `3e6b10f27c7b9882`, `adapters/gates/runner.py` and `contracts/gates.py`): every
`test` or `package` gate waits for the whole readiness tier, so test gates start together after the static gate. Two
gates overlap only if `Gate.conflicts_with` allows it: a gate that writes files and declares no locks holds an
exclusive lock on everything, one that writes none holds a shared lock on everything, and an exclusive lock conflicts
with any lock on the same name, an ancestor or a descendant. ETHOS's own gates (`openspec`, `markdown-lint`, `prose`
and the others in `resources/system/gates.toml`) declare `writes_files = false` although their tools make temporary
files, so a process's own temporary folders are not what the field counts.

## Goals / Non-Goals

**Goals:**

- The selection tests run beside `go-behavior` in every full proof, and every gate of the quality graph still runs
  exactly once in it.

**Non-Goals:**

- Changing the quality graph, its order or either Forge's pipelines.

## Decisions

### The proof's own declaration names the split

- **Rests on:** the quality graph is the one list of quality gates, which `tools/ci quality` runs for the Forges'
  quality jobs, and the ETHOS profile is the proof's list of gates.
- **Considered:** take the selection tests out of the graph and run them in every native job of both Forges; mark them
  in the graph as a third kind of gate beside `SourceOnly`; let the profile name the split through two commands of
  `tools/ci`.
- **Chosen because:** the first changes both pipelines and which job covers Go source, for a saving only in the local
  proof; the second puts a fact about one consumer, the proof, into the graph that every consumer reads. With the
  third, the graph and both pipelines stay as they are, and the profile declares what the proof runs where.
- **Applies to:** `tools/ci quality --except <gate>`, which may name several gates and keeps the product provenance
  command when its inputs are set, and `tools/ci gate <gate>`, which runs that one gate's command. Both refuse a name
  that the graph does not declare, and `--except` also refuses a gate that `quality` does not run (`coverage`), before
  any command runs. The profile's static gate runs `quality --except selection-matrix --except node-source`, and
  `go-selection-matrix` runs `gate selection-matrix`. The profile's test requires that every gate of the graph runs in
  exactly one proof gate. It recognises a behaviour attempt by its command: `go-behavior` runs the `coverage` gate's
  command with its reports, and `node-behavior` runs Node's test runner over the `node-source` gate's files, so the
  static gate leaves `node-source` out; before this Change the Node tests ran twice in every proof.

### Locks that let the two gates overlap

- **Rests on:** ETHOS's conflict rule above; the earlier run's record of what each command wrote; the selection
  tests' code, which writes only through `t.TempDir`, `os.MkdirTemp` and Go's own build, under TMPDIR and Go's build
  cache.
- **Considered:** name each folder that `go-behavior` writes; one exclusive lock on `build`; locks on both gates.
- **Chosen because:** a lock that is too narrow is not refused by ETHOS, and `go-behavior` runs every package's tests,
  so a lock on the whole of `build` stays true when a test starts writing another folder there. The selection tests
  write no file that another gate reads: each temporary folder is new and named by `mkdtemp`, and Go locks its build
  cache for concurrent processes. Their gate therefore declares `writes_files = false`, as ETHOS's own gates do for
  their temporary files, and names a shared lock on a package it only reads, `internal/cli/acceptance`, because
  without locks it would hold every resource shared, which `go-behavior`'s lock on `build` excludes. Both gates' new
  temporary folders sit under the proof's TMPDIR in `build/tmp/`; neither gate reads or removes the other's.
- **Applies to:** `go-behavior` and `go-selection-matrix`; the profile's test requires both to name their locks, and
  only the behaviour attempt to declare that it writes. `node-behavior` keeps its global lock and runs alone.

### The new gate's bound

- **Rests on:** the selection tests' own bound, `SelectionMatrixBound` (35 minutes), which their command passes to
  `go test -timeout`.
- **Chosen because:** a gate bound above it lets Go's own diagnostics end a hang, as in the static gate today.
- **Applies to:** `go-selection-matrix` (`timeout_seconds = 2400`). The test that already requires every budget around
  the selection tests to outlast their bound now reads `ci gate selection-matrix` as running them and the static
  gate's `--except selection-matrix` as not. The static gate drops its own bound of 3600 s, which existed for the
  selection tests, and takes ETHOS's default of 600 s, about eight times its remaining work.

## Risks / Trade-offs

- **The two gates contend on the host** → the measurement above ran them side by side; a proof's peak rises from about
  5 to about 12 of 18 cores for about four minutes, inside the same proof ticket.
- **A selection test starts writing a shared file, or a test of `go-behavior` one outside `build/`** → nothing checks
  it: ETHOS does not compare a lock with what a gate writes, and a proof's record of changed files covers the whole
  run, not one gate. A Change that makes a test write such a file has to change these locks; its review is the only
  guard.
- **Timed native resource tests in `go-behavior` (a 5 s reclaim, the 60 s deadline cases) run under more load** →
  they passed in the side-by-side run; the Change's proof and the next proofs show whether they hold.
- **The saving is one measurement against one proof** → the Change's own proof gives the first number of the new
  form.
