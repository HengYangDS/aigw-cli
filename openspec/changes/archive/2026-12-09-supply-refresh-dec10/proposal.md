## Why

Node.js 26.15.0 is a security release: its release note fixes 17 CVEs, four of them rated High, and updates OpenSSL to
3.5.10. The repository runs Node for its npm tooling and, in CI, to install and run the native clients
(`nativeClientSupply` in `.config/ci/pipeline.cue`). The release was published on 2026-12-09 at 08:56:45Z, so the
24-hour release age ends on 2026-12-10 at 08:56:45Z. The accepted scenario `A security fix is younger than the declared
age` allows taking it sooner when the change says so; this Change says so, on the Node.js release note.

The owner chose on 2026-12-10 at about 06:45 CST to take the Node security release now, together with the two other
releases the age already admits, to land them on `dev` without a release, and to leave the remaining candidates of the
2026-12-10 sweep to the next refresh.

## What Changes

- Node 26.14.0 to 26.15.0 and glab 1.135.0 to 1.136.0 in `.config/mise/config.toml`, with `.config/mise/mise.lock`
  re-locked for the three platforms it declares.
- `golang.org/x/sys` v0.50.0 to v0.51.0 in `go.mod` and `go.sum`.
- Held for the next refresh, with the reason in the design: Codex 0.175.0, glab 1.137.0 and 1.138.0, the Mise image
  2026.12.6, golangci-lint v2.16.0, `golang.org/x/crypto` v0.61.0, `golang.org/x/term` v0.49.0, `tar` 8.1.6,
  `js-yaml` 5.6.0, the Renovate image 45.25.3 and Hermes v1.0.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.

## Impact

`.config/mise/config.toml`, `.config/mise/mise.lock`, `go.mod` and `go.sum`.

- **Authority boundary:** each pin stays with its one declared owner. Every job installs Node and glab from the Mise
  lock, so no host or runner carries a separate copy to move.
- **Non-goals:** a change of any supply rule; the held releases; a release of AIGW; the supply of
  openai-responses-proxy, which its own session owns.
- No product behavior changes, so no changelog entry: the released program embeds neither Node nor glab, and the
  seven commits of `golang.org/x/sys` v0.51.0 add constants and a CPU feature flag, let its Windows tests run without
  administrator rights, and fix three calls that AIGW's own code does not make (design.md).
