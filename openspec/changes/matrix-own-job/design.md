## Context

Read on 2026-11-29 between 21:30 and 21:50 CST from the GitHub runs of `7493a3ef3` (run `46251514189`, job
`141310564244`, its log and its `source-evidence-darwin` JUnit): the step `ci native --platform darwin
--selection-matrix` ran the Go source check from 10:17:10 to 10:19:02, the selection tests to 10:26:00 (their package
410 s) and the coverage run to 10:37:13; the job took 20.7 minutes, the proposal's run 16.0. The Linux native job took
7.7 to 9.8 minutes and the quality job 6.0 to 7.5. GitLab pipeline 19115 ran `native-darwin` in 9.5 minutes and the
Linux guest's three jobs one after another in 12.8.

The design of `selection-matrix-native-platforms` placed the matrix in the native job of every platform without a
quality job, under six constraints that still hold: the full local proof runs every check; each Forge runs the same
checks on the same systems from one declaration; native evidence on each platform; each test once per pipeline; hang
bounds with room for a slow host; one owner per fact. It rejected a CI step running one gate of the quality graph
because no such selector existed; `ci gate <gate>` (Change `matrix-test-gate`) is that selector.

## Goals / Non-Goals

**Goals:**

- On each Forge, the selection tests of a platform without a quality job run beside that platform's native job.

**Non-Goals:**

- Shortening the selection tests or the coverage run.
- The order in which a guest's runner takes jobs.

## Decisions

### A job of its own for the selection tests of each platform without a quality job

- **Rests on:** the run above, where the three parts of the macOS job ran one after another; the six constraints.
- **Considered:** keeping them in the native job; a job of their own on each such platform; running them on Linux only
  (it breaks native evidence on macOS, which the owner chose on 2026-11-24).
- **Chosen because:** the two jobs share nothing but the checkout, so on GitHub each gets its own runner and the run
  ends with the slower of about 13.6 and 7.5 minutes instead of their sum. On GitLab, if the macOS guest runs one job
  at a time, the two take about a minute more than one (a second setup) and still end before the Linux guest's jobs.
- **Applies to:** `.config/ci/pipeline.cue`: a job `selection-matrix-<platform>` for every native platform other than
  `qualityPlatform`, running `ci gate selection-matrix` with the Go toolchain alone, with the Forge's runner for that
  platform (GitLab's protected and review runners as for the native job); the release waits for it. `ci native` loses
  `--selection-matrix`, and the native job no longer runs the tests.

### The matrix job runs when the native job's source run ran the tests

- **Rests on:** the accepted scenarios: once per verifying pipeline on each platform, once in a manual run that
  qualifies every quality tool, and not in a run that accepts prebuilt artifacts only.
- **Considered:** admitting the matrix job wherever the native job runs; repeating the native job's conditions in it;
  declaring each condition once and using it in both jobs.
- **Chosen because:** a run with `--full-quality` already runs the tests through the quality graph, and an
  artifact-only run runs no source test, so the matrix job must stay out of both; one declaration keeps the two jobs
  from drifting apart.
- **Applies to:** GitHub: one source-run condition (not a manual run with full quality, a baseline tag or a candidate
  tag) and one platform-selection condition, used by the native job and the matrix job. GitLab: the matrix job's
  rules first refuse the native job's artifact-only scope and full quality, then admit by the native job's conditions;
  the release's need on a matrix job is optional, because a manual tag pipeline that accepts prebuilt artifacts or
  qualifies every quality tool has none.

### The tests run in the job's own environment

- **Rests on:** inside the native job the tests ran in the coverage run's private temporary folder; in the quality
  jobs and in a full-quality native run they run in the job's environment, and in the full proof on the host. Their
  package takes its folders from `t.TempDir`, which Go removes after each test, so a runner host shared by the native
  job and the matrix job keeps no folder of theirs.
- **Considered:** giving the new job the coverage run's private environment through `ci native`.
- **Chosen because:** the tests write no file that another check reads (the proof declares it), and the quality jobs
  already run them this way on every pipeline.
- **Applies to:** the matrix jobs of both Forges.

### GitHub requires the new job before the change reaches `dev`

- **Rests on:** GitHub's `dev` and `main` require four checks by job name, `Native macOS acceptance` among them (read
  on 2026-11-29 at 22:1x); a job that no required check names can fail without blocking a merge.
- **Considered:** leaving the protections as they are; adding `macOS selection matrix` to both before the first `dev`
  push of this Change.
- **Chosen because:** the selection tests leave a required check, so without the addition a failing run of them no
  longer blocks `dev`. A required check that no run reports would block every pull request, so it is added only when
  this Change's own pull request reports it. The owner approved the addition to both protections on 2026-11-29.
- **Applies to:** the protections of GitHub `dev` and `main`; GitLab has no required checks.

## Risks / Trade-offs

- **A tool missing from the Go-only toolchain** → the first hosted run of each Forge fails the matrix job visibly; the
  fix is to enable the tool in that job.
- **One more hosted macOS job per GitHub run** → the repository is public and pays no minutes; it holds a second macOS
  runner of the account's concurrent limit while it runs.
- **The GitHub budget** → the matrix job takes `matrixJobMinutes`, the one budget of every job that runs the tests; it
  is generous for a job with nothing before them, and the tests' own bound still stops a hang first.
- **Re-verifying an older tag on GitHub** → the release workflow of `dev` or `main` requires the matrix job, which the
  `Verify` run of a tag made before this Change lacks; the workflow is run from that tag, whose own workflow names the
  jobs it had (the operations guide says so).
