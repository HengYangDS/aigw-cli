## Why

Each landing waits for two GitHub runs, one for the proposal and one for the `dev` push, and each run waits for its
macOS native job: 16.0 and 20.7 minutes for the head `7493a3ef3`. That job runs three things one after another: the Go
source check (112 s), the exhaustive selection tests (418 s) and the native coverage run (673 s). The selection tests
sit inside the native job because, when they were placed there, no command ran one gate of the quality graph; `ci gate
<gate>` now does. In a job of their own they run beside the native job, and each GitHub run ends about 7 minutes
sooner. On GitLab the macOS guest's two jobs still end before the Linux guest's jobs (12.8 minutes in pipeline 19115),
so the host's slot is held no longer.

## What Changes

- On every native platform where no quality job runs the quality graph (macOS today), each Forge runs the exhaustive
  selection tests in a job of their own, `selection-matrix-<platform>`, with `ci gate selection-matrix`, beside that
  platform's native job and under the same conditions as its source run.
- **BREAKING:** `ci native --selection-matrix` is removed; the native job no longer runs the selection tests. With
  `--full-quality` it still runs the whole quality graph, which holds them, and no matrix job runs.
- A release waits for the matrix jobs as for the native jobs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-quality`: on a platform without a quality job, the exhaustive selection tests run in a job of their own
  instead of inside the native job.

## Impact

`.config/ci/pipeline.cue` and the pipelines generated from it (`.github/workflows/verify.yml`, `.gitlab-ci.yml`, and
the release workflow's evidence jobs), `tools/ci/main.go`, `tools/ci/native_environment.go` and their tests,
`tools/ci/projection` tests.

- **Authority boundary:** the quality graph keeps the gate's command; the CUE graph keeps which job runs it. The full
  local proof is unchanged.
- **Non-goals:** shortening the selection tests or the coverage run; the Linux guest's job order on GitLab, which is a
  runner setting inside the guest.
