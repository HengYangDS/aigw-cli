## Why

A lane runs a few quick gates before each commit. Which gates those are is written down outside the repository, as a
list of gate ids in the operator's lane driver. Only the commands come from the quality graph, through `tools/ci gate
<id>`.

The copy goes stale whenever the graph changes. On 2026-12-10 the Change `format-through-ethos` removed `check-format`
from the graph, and every lane's commit kept trying to run it until 2026-12-11 (that day's review, cause 3). The
repository is the only party that knows which of its gates are cheap and read no other gate's output, so it should
declare them.

## What Changes

- Each gate of the quality graph in `tools/ci/quality.go` can be marked fast. The seven gates the driver lists today
  carry the mark:
  - `spelling`, `markdown`, `toml`, `openspec`, `changelog`, `go-analysis`, `architecture`.
- A new command, `go run ./tools/ci fast`, runs exactly the marked gates in the graph's order and names each gate as
  it starts. It validates the graph first, as `quality` and `gate` already do, and refuses any argument.
- The graph's validation refuses a graph that marks no gate, and a mark on a gate that only the source check runs.
- Tests pin all of this, and the proof's division of the graph counts what `ci fast` runs, so a proof gate that called
  it would be refused for running those gates twice.
- The lane driver, which lives outside this repository, then calls `tools/ci fast` instead of keeping its list. That
  change is not part of this Change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-quality`: adds a requirement that the quality graph declares the gates a lane runs before each commit, and
  that one repository command runs exactly those.

## Impact

`tools/ci/quality.go`, `tools/ci/main.go`, `tools/ci/quality_selection_test.go`, and the `product-quality`
specification.

- **Authority boundary:** the quality graph stays the one owner of its gates. Callers outside the repository learn
  which gates are fast only by running `tools/ci fast`; no list is copied anywhere.
- **Breaking removals:** none. `quality`, `source`, `gate` and the proof's gates are unchanged.
- **Reuse:** the command reuses the graph's validation, its gate records and the existing command runner.
- **Non-goals:**
  - changing which gates are fast;
  - changing what `quality` or the proof runs;
  - capping a gate's processor use;
  - any product behavior.
- No product behavior changes, so there is no changelog entry (design.md).
