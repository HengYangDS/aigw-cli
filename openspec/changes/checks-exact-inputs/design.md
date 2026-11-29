## Context

Renovate image 44.239.1, read on 2026-11-29: `calculateMinimumReleaseAgeMs` in `dist/util/minimum-release-age.js`
takes the larger of `minimumReleaseAge` and an age that a manager extracts, returns zero when that is zero, and
otherwise adds `minimumReleaseAgeBuffer`, whose default in the option list is `"30 minutes"`. The security rule's zero
age therefore gets no buffer; the root age of 24 hours gets 24.5. Hermes v0.23.5 was published at 03:20:13Z; both dry
runs of that morning's supply sweep, at 11:24 and 11:26 CST, held it, and the next Change took it by hand once its
timestamp was read.

`tools/ci check-go` runs `golangci-lint fmt --diff --config <policy>` with no paths, then `golangci-lint run` on the
packages of the current Go sources. On 2026-11-28 the walk covered 137,167 files, `build/` included, which the policy's
formatter exclusion `^(\.\./){3}build/` drops only after the walk has listed each of them (`lstat`). Under a 1-minute load of 10 to 14 the walk took
10 to 16 s and the 984 tracked Go files named on the command line about 10 s. A measurement that ran the behaviour gate
beside it failed the formatter with `lstat build/runtime/work/…: no such file or directory`, because the behaviour gate
removed a file during the walk. ETHOS runs the two gates in separate tiers, so a proof does not race today; any overlap
of the formatter with a writer under the checkout would.

## Goals / Non-Goals

**Goals:**

- Renovate's effective age equals the declared age.
- The Go formatter reads exactly the current Go sources.

**Non-Goals:**

- The npm age, which npm holds in whole days.
- Which packages the linter loads.

## Decisions

### The buffer is a fixed zero, refused otherwise

- **Rests on:** the supply-chain requirement holds every source other than Mise's declaration to the declared age;
  Renovate adds its buffer to any age above zero, and its default is not zero.
- **Considered:** leave the default and describe 24.5 hours as the effective age; derive the buffer from the
  declaration; hold it at zero and refuse any other value.
- **Chosen because:** the buffer is not a second age but an addition to the one age, so the only value that keeps
  Renovate at the declaration is zero. The reader refuses a missing buffer, because Renovate's default then applies.
  The literal zero in the policy, the reader and the tests is the invariant itself, not a configured value.
- **Applies to:** the root of `.config/checks/renovate/renovate.json5` and `tools/ci/release-age.mjs`; `mise run fix`
  does not write the buffer, as it has no declaration to fill.

### The formatter takes the linter's file list

- **Rests on:** `currentRepositoryFiles` already lists the tracked and unignored Go files that exist, and the linter's
  packages come from that list without the files that the Go tool skips: a name that starts with `.` or `_`, and, since
  this Change, a `testdata` directory, which the walk skipped and the linter would fail on.
- **Considered:** move each gate's temporary folder out of the checkout; keep the walk and widen the exclusion; name the
  files.
- **Chosen because:** the behaviour gate itself writes under `build/` (tool caches, the coverage profile), so moving
  temporary folders leaves the race, and an exclusion still lists each excluded path. Named files touch nothing else.
  With no walk left, the `build/` exclusion has no input and is removed rather than kept as a dead rule.
- **Applies to:** `checkGo` and `goToolSource` in `tools/ci/checks.go`; the file list is computed once and refused when
  empty before either tool runs. A directory starting with `_`, which the walk formatted, is no longer formatted; the
  repository has none (2026-11-29).

## Risks / Trade-offs

- **A long file list on the command line** → 37,707 bytes for the 987 current sources, against a macOS argument limit
  of 1 MiB; the list grows with the source.
