## Context

Measured on 2026-12-09 at `dev a8c09d375`, in a lane with `mise run bootstrap` complete (`npm ci`, 0
vulnerabilities):

- `.config/npm/npmrc` carries `min-release-age=1`, the day the repository's one release-age declaration fills in; a
  resolution therefore already respects the 24-hour floor without a per-package read.
- `npm outdated --all --json`, 09:00:08: 35 entries are out of date. My first reading compared each entry's
  `wanted` with its `latest` and reported three; the subject is whether `current` differs from `wanted`, which is 18. That correction is the day's lesson: the census question was stated in terms of the wrong field.
- After `npm update --package-lock-only --ignore-scripts`, 18 entries moved and `npm outdated` reports one entry
  still behind its range, `@types/node`, an optional entry of `@inquirer/checkbox` that is not installed here.
- The 32 remaining name a `latest` beyond their parent's range — the `@inquirer` line's majors, `chalk` 6,
  `commander` 15, `ora` 10, `string-width` 9 and the rest. Only the requiring package's next release can move them.
- `re2js`: `markdownlint` requires it below 2.10.0, so 2.9.1 stays.
- `tar`: the registry reports 8.1.5 published 2026-12-07T17:57:13Z, which the floor admits; the override moves to it.
- The repository's Renovate inspect task (`--network none`) finishes with zero lookups offline, so npm's own
  comparison is the instrument here.

## Goals / Non-Goals

**Goals:**

- The override at the highest fixed stable release the floor admits.
- Every lock entry whose parent's range admits a newer release, refreshed.

**Non-Goals:**

- Upgrading a parent package to unlock its dependencies; that is the parent's release, not a lock change.
- Touching Go modules, Mise tools, Actions or the ETHOS runtime; those were `supply-refresh-dec08`'s subject.

## Decisions

1. **The override moves to 8.1.5, not 8.1.4.** The floor admits the newest, and the override exists to keep a fixed
   release rather than to lag one behind on the same day.
2. **The 32 blocked entries are recorded, not forced.** A hand edit or `--force` would put a version no parent
   selects into the tree.
3. **npm is the instrument.** Its `min-release-age=1` is the same floor the Renovate policy declares, and the
   offline inspect task cannot reach a registry.

## Risks / Trade-offs

- `tar` 8.1.5 must still be free of the advisory that motivated the override; `osv-scanner` over both lockfiles is
  the check, beside the repository's own `dependencies:check`.
- A lock-only change still needs the full check and a proof, because the lock is what CI installs.

## Migration Plan

1. Edit the override, re-resolve, and confirm the diff touches only the expected entries.
2. Run the check and the native acceptance; archive with a proof.
3. Land on `dev`; the next release carries it.
