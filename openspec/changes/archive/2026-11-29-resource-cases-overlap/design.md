## Context

Measured on 2026-11-29 in one host ticket at `0d927bd4` (`build/runtime/work/release-tests-20261129` of the main
checkout): `go test -count=1 ./tools/release/` took 51.9 s without the race detector and coverage, and 207.3 s with
`-race -cover -tags=native_resource_acceptance`, with 22.9 s user and 14.7 s system CPU. The tagged
`TestNativeVerificationResources` took 129.9 s: for each of Hermes and Codex, four cases of about 1 s and a `deadline`
case of 60.6 s and 61.0 s, which by design waits for the product's own deadline and fails if it returns before 59 s. In
the two proofs of that day the package took 220.6 s and the whole gate about 241 s; the next slowest packages took
115 s and 88 s.

`newNativeJourney` calls `t.Chdir` so that every journey runs outside the checkout, and Go refuses `t.Parallel` in a
test that changes the working directory. `TestNativeProductSelectionDoesNotBuildUnselectedFixtures` already starts the
package's own test program for a selected test, with `AIGW_ACCEPTANCE_RELEASE` naming the built candidate.

## Goals / Non-Goals

**Goals:**

- The two deadline cases overlap, so the test takes about one deadline instead of two.

**Non-Goals:**

- Changing the deadline or what the cases check.

## Decisions

### One child process per client

- **Rests on:** the cases of one journey share nothing with another journey's but the process's working directory and
  the built candidate, which a child receives through `AIGW_ACCEPTANCE_RELEASE`.
- **Considered:** pass a working directory to every process that a journey starts and drop `t.Chdir`, then mark the
  cases parallel; one child per case; one child per client.
- **Chosen because:** the first touches about twenty process starts across the harness, and a start that is missed
  runs in the checkout without failing, which is what `t.Chdir` prevents. A child per client overlaps the two 60 s
  cases with two processes; a child per case would save about 4 s more for eight more processes.
- **Applies to:** `TestNativeVerificationResources`. A child is told its client by `AIGW_TEST_RESOURCE_CASE_CLIENT`
  and runs that client's cases in-process, stopping at its first failure (`-test.failfast`), so a broken case does not
  wait out the deadline case. The parent changes no working directory, so it starts each child from a parallel subtest
  named after its client, which keeps per-client selection and timing. Each child is bounded
  like the package's other selected fixture (`selectedFixtureHangBound`). A regression starts a child for a client
  that AIGW does not know and requires the parent to report its failure.

## Risks / Trade-offs

- **A child's coverage is not collected** → the cases run the separately built candidate, whose code no profile
  counts; the non-test statements that a child runs in-process (such as `secret.EnvironmentKey`) are also run by
  untagged tests in the profiled process, and the parent still builds the candidate there.
- **A caller that already sets `AIGW_TEST_RESOURCE_CASE_CLIENT`** → the test runs that one client in-process; no
  caller sets it.
- **The release acceptance that selects this test** (`construction/native.go`) → it selects the parent by name, which
  starts the children as before.
