## Context

Sources read on 2026-12-10 between 06:39 and 06:57 CST (2026-12-09 22:39 to 22:57Z) at `dev fc9b47092`. The 24-hour
floor at 22:56Z admits a release published at or before 2026-12-08T22:56Z.

- Renovate 45.19.1's dry run, 06:40 (`build/evidence/supply-chain-20261210/`, local): four updates found and eight held
  by the release age. Found: Node 26.15.0, glab v1.136.0, `golang.org/x/sys` v0.51.0 and Hermes v1.0.0.
- Node.js: the GitHub release `v26.15.0` was published at 2026-12-09T08:56:45Z, and nodejs.org serves its signed
  `SHASUMS256.txt.sig` with `last-modified` 08:24:33Z the same day. Its release note opens "This is a security
  release" and lists 17 CVEs, four rated High, twelve Medium and one Low, with OpenSSL updated to 3.5.10. One commit,
  the fix for CVE-2026-143947 in `tls`, is marked `SEMVER-MINOR`; none is marked `SEMVER-MAJOR`.
- glab: GitLab's release API gives `v1.136.0` `released_at` 2026-12-08T12:18:11Z. Its notes list features, fixes,
  documentation, maintenance and dependency updates, with no breaking or removed behavior. No file outside the Mise
  configuration and its lock names version 1.135.0.
- Go module proxy: `golang.org/x/sys` v0.51.0 at 2026-12-02T16:01:19Z. Its seven commits since v0.50.0 add Linux
  auxiliary-vector constants and an `X86.HasVPCLMULQDQ` flag, share WebAssembly CPU definitions, let Windows tests run
  without administrator rights, and fix `SetMemPolicy`'s `maxnode` argument, the path length of abstract Unix sockets
  and Android's use of `faccessat2`. AIGW's own code imports `golang.org/x/sys/unix` for file locks, clones and ordered
  sync, and calls none of the three fixed functions.
- npm dist-tags, 06:56: `@openai/codex` `latest` is 0.175.0, published 2026-12-09T02:00:04Z; `@anthropic-ai/claude-code`
  `latest` is 2.1.337, the current pin, while 2.1.340 and 2.1.341 carry only the `next` tag.

## Goals / Non-Goals

**Goals:**

- Take the Node security release now, and the two releases the floor already admits, onto `dev` of both peers.

**Non-Goals:**

- A release of AIGW; the next release carries these pins.
- A change of a supply rule, including the finding under Risks.
- The candidates of the same sweep that Decision 3 holds.
- The supply of openai-responses-proxy, which its own session owns.

## Decisions

1. **Node 26.15.0 is taken inside the release age.** It is a security release with four High CVEs in `tls`, `http2`
   and `crypto`, and the repository runs Node for its npm tooling and to install the native clients in CI. The accepted
   scenario `A security fix is younger than the declared age` allows this when the change says so; the evidence is
   the Node.js release note, read from the publisher.
2. **glab and `golang.org/x/sys` ride along.** Both are past the floor, touch no product behavior, and pass the same
   gates, so a separate lane for them would only repeat the proof.
3. **The other candidates wait for the next refresh**, by the owner's choice of 2026-12-10. Codex 0.175.0 passes the
   floor at 10:00 CST that day. glab 1.137.0 and 1.138.0, the Mise image 2026.12.6, golangci-lint v2.16.0,
   `golang.org/x/crypto` v0.61.0, `golang.org/x/term` v0.49.0, `tar` 8.1.6 and `js-yaml` 5.6.0 were all under the floor
   at the sweep; the Renovate image 45.25.3 has no release time in its registry, so the calculation holds it. OSV
   answered no vulnerability at 06:57 for the current `x/crypto`, `x/term`, `tar` and `js-yaml`, so none of their newer
   releases is a security fix that would justify the same exception. Hermes v1.0.0 is a major release; a Hermes move
   needs the native-client acceptance, which belongs in its own Change.
4. **No changelog entry.** The released program embeds neither Node nor glab, and the `x/sys` changes reach no call
   that AIGW makes.

## Risks / Trade-offs

- **Renovate's age check is not a 24-hour floor for Node.** Renovate counted Node 26.15.0 as past the release age,
  because the nodejs.org index dates it 2026-12-07 without a time, two days before its publication. The repository's
  supply rules assume Renovate's check enforces the floor; for Node it does not. This Change records the finding and
  changes no rule; correcting the candidate calculation for Node belongs in its own Change.
- Node's `SEMVER-MINOR` change in `tls` hardens session resumption; the npm tooling and the native clients use TLS
  only as clients to their registries and endpoints. `mise run check`, the native journeys and the proof are the gate.

## Migration Plan

1. Node and glab re-lock in `.config/mise/mise.lock`; every lane and job installs them through `mise install --locked`.
2. `golang.org/x/sys` moves in `go.mod` and `go.sum`; no consumer action.
3. The next AIGW release carries the three pins; no host, runner or installed program changes before it.
