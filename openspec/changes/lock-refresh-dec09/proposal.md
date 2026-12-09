## Why

The lock's transitive entries age faster than the parents that select them. A clean install of `0.18.1` on
2026-12-09 (`npm ci`, then `npm outdated --all` at 09:00:08 CST) shows 35 outdated entries; a re-resolution takes
every one whose parent's range admits a newer release. The `tar` override this repository declares sits at 8.1.2
while 8.1.5 is the newest stable release the 24-hour floor admits.

## What Changes

- The `tar` override moves from 8.1.2 to 8.1.5, keeping the override's purpose: a fixed stable release under
  OpenSpec's requirement.
- The lock re-resolves 18 transitive entries to the newest release their parents' ranges admit under npm's own
  `min-release-age=1`, among them `brace-expansion` 5.1.4, `fast-wrap-ansi` 0.2.4, `tinyexec` 1.5.1 and the
  `@inquirer` line's patch releases.
- The other 32 entries name a `latest` beyond their parent's range and stay; `re2js` stays at 2.9.1 for the same
  reason, because `markdownlint` requires it below 2.10.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No rule changes, so this Change declares `skip_specs: true`.

## Impact

`package.json` (the override) and `package-lock.json`. No product behavior change; no changelog entry.

Non-goals: any parent package's upgrade; the Go modules, Mise tools, Actions and the ETHOS runtime, which
`supply-refresh-dec08` moved on 2026-12-08.
