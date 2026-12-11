## Context

The quality graph in `tools/ci/quality.go` declares every gate: its id, its command, the concerns it covers, and whether
only the source check runs it. `ci quality` runs the graph and `ci gate <id>` runs one gate. Both refuse an id that the
graph does not declare.

Before each commit, a lane runs a few gates that end in seconds. The operator's lane driver keeps their ids
(`spelling markdown toml openspec changelog go-analysis architecture`) and runs each one through `ci gate`. When the
Change `format-through-ethos` removed `check-format` on 2026-12-10, that list still named it, and the driver ran it on
every commit until 2026-12-11. The proposal states why this Change is needed; this document records how.

## Goals / Non-Goals

**Goals:**

- The repository declares which of its gates are fast.
- A caller runs them with one command and keeps no list of its own.

**Non-Goals:**

- Choosing a different set of fast gates.
- Changing `quality`, `source`, `gate` or the proof's division of the graph.
- Bounding a gate's processor use.
- Any product behavior.

## Decisions

1. **The mark sits on the gate record.** `qualityGate` gains a boolean `Fast`. The other option was a list of ids in
   the graph, like `CommonGates`, but that list would be a second place to edit whenever a gate is removed or renamed.
   A field cannot name a gate that does not exist, and it is removed together with its gate.
2. **The command runs the gates; it does not print their ids.** `ci fast` returns the commands of the marked gates in
   the graph's order to the same runner that `quality` uses.
   - A listing mode such as `ci fast --list` would let a caller run its own loop. No caller needs the ids on their
     own, and a listing would be one more surface to keep.
   - `ci fast` checks the graph first, like `ci gate`, so a broken graph stops it before any gate runs.
   - It takes no argument. An argument is refused with its usage.
3. **The set is the one the driver runs today.** The seven gates above keep the set that every lane has run before
   its commits since 2026-11-21. They meet the requirement's criterion: in the driver's practice each ends in seconds,
   and none reads a file that another gate writes. The Go analysis gate is the longest, at about 35 s by the driver's
   record. This Change neither classifies the other gates nor adds any of them. Doing so would change what every
   commit costs, so it belongs to a Change of its own.
   - Measured on this lane from 2026-12-11 23:59:26 to 00:00:26 CST, with the host's light-work measure at nice 15
     and a 1-minute load of 13.96 at the start: `go run ./tools/ci fast` passed in 58.4 s of wall time, using 99.9 s
     of processor time (1.71 cores on average). The process tree's processor use, sampled every 5 s, peaked at 194%
     and never exceeded 200%. By both measures of the host's rule for light work it stays within two cores, so a lane
     runs it without a host ticket.
4. **No changelog entry.** The changelog records product behavior, and this Change touches only repository tooling.

## Risks / Trade-offs

- **A lane cut before this Change has no `ci fast`.** `tools/ci` refuses the unknown command. The driver reports that
  and skips the fast gates for that lane. Every gate still runs in the lane's check and proof, so nothing goes
  unchecked; only the early warning is lost until the lane's base is refreshed.
- **A fast gate can grow slow.** The mark is the repository's statement of its cost. Its measurement in Decision 3 is
  how the statement is checked, and a gate that outgrows it loses its mark in a Change.

## Migration Plan

After this Change lands, `fast_gates` in the operator's lane driver
(`~/projects/agentic-workstation-notes/ethos-lane/lane-lib.zsh`) runs `go run ./tools/ci fast`. Its list of ids is
removed, and so is its skip of an id that the graph no longer declares, since the graph's own command cannot name a
missing gate. Rollback is the reverse: the driver's previous version still runs gate by gate through `ci gate`, which
this Change keeps.
