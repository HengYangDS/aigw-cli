## Why

A full proof runs its gates in two tiers: the static gate first, then the test gates. The static gate runs the whole
quality graph one step after another, and the exhaustive selection tests are 174.7 s of its 251.2 s in the proof of
`a3cf8fdb6` (477.3 s in all). Since the configuration writes use an ordered flush instead of a full one, those tests and
the behaviour gate no longer slow each other much: run side by side on 2026-11-29 they took 192.8 s and 249.7 s. Run
beside the behaviour gate instead of before it, they would take the proof to about 354 s.

## What Changes

- `tools/ci quality --except <gate>` runs the quality graph without the named gate, and `tools/ci gate <gate>` runs one
  gate of the graph; a name that the graph does not declare is refused before any command runs.
- The proof's static gate runs the quality graph except the selection tests, and a new test gate,
  `go-selection-matrix`, runs them. It writes no file that another gate reads, and `go-behavior` declares the one
  folder where it writes shared files, `build/`, so ETHOS can run the two at once.
- The static gate also leaves out the quality graph's Node tests, which `node-behavior` already runs with their
  reports; they ran twice in every proof.
- The proof's test for its gates requires every gate of the quality graph to run in exactly one proof gate, and a
  gate that runs beside the others to name its locks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-quality`: a full proof runs the exhaustive selection tests in their own test gate, beside the native Go test
  attempt.

## Impact

`tools/ci/main.go`, `tools/ci/quality.go` and their tests, `tools/ci/ethos_profile_test.go`,
`tools/ci/native_matrix_test.go`, `.ethos/profile.toml`.

- **Authority boundary:** the quality graph and both Forges' pipelines are unchanged; the Forges still run the
  selection tests in their quality and native jobs.
- **Non-goals:** moving the performance acceptance tests, which measure time and memory and so stay in the static
  gate; moving the client and dependency acceptance tests (about 6 s together); shortening the selection tests
  themselves.
