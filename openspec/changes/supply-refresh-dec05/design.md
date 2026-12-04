## Context

Sources, read on 2026-12-05 between 00:35 and 01:10 CST at dev `eb58cf319`:

- the repository's Renovate image 45.3.2 in a dry run of its own policy (`--platform=local --dry-run=full`,
  read-only mount, no warnings): fifteen updates, the moves of the proposal plus cross-spawn 8.0.0 and tar 8.1.0;
  held by the release age were gh 2.106.1 (published 2026-12-04 at 00:13:44Z), GoReleaser 2.20.4 (04:17:24Z) and the
  Renovate image 45.15.1;
- npm's publish times: Codex 0.173.0 at 2026-12-02 02:23:00Z, Claude Code 2.1.335 at 2026-12-02 21:54:01Z, OpenSpec
  2.3.0 at 2026-12-02 23:50:10Z, prettier 3.10.2 at 2026-12-03 08:35:33Z, tar 8.1.0, 8.1.1 and 8.1.2 at 2026-12-02
  20:15:17Z, 2026-12-03 16:43:17Z and 20:35:34Z; held by the release age were Codex 0.174.0 (2026-12-04 02:12:08Z)
  and Claude Code 2.1.336 (2026-12-03 18:09:26Z);
- the Go module proxy: sshsig v0.5.0 at 2026-12-03 10:30:02Z, v0.5.1 (held) at 2026-12-04 00:51:46Z;
- GitHub's advisory database: no advisory affects tar 8.0.4, tar 8.1.1 or sshsig v0.2.0;
- the Mise 2026.12.2 release, published 2026-12-03 at 06:36:19Z and not a prerelease, whose tag names commit
  `0fcd81954543`: the macOS ARM64 executable's line in `SHASUMS256.txt` and GitHub's digest of that asset are both
  `9acf9d2f2ffcaef48f49be45367e0651a40e87ace707694e2e0f3ac1ad3199e1`; the index of `jdxcode/mise:2026.12.2-debian`,
  read from Docker Hub's registry with an anonymous pull token, hashes to
  `sha256:815eaa02f9c410d44e212b5b7c12073283c14ffa176de3f91e13d5d4fa55e375` and lists linux/amd64 and linux/arm64;
- `jdx/mise-action` v5.5.0, published 2026-12-01 at 18:24:14Z: its tag names commit
  `7e2b3c3d1450331892809a84e22e30e3f52c1e92`, whose signature verifies;
- Hermes v0.23.6, published 2026-12-02 at 05:35:59Z: its annotated tag names commit
  `a6d60eda2aa6d0bf59189a79647ca8e35600a141`, whose `scripts/install.sh` hashes to
  `8d965a522cc93defb2690c3928591fb0a2a8b85e8ed727efe385cf868a89068a`;
- the release notes of each move, summarized under the decisions below.

The final sweep, read on 2026-12-05 between 04:37 and 04:41 CST at the lane head `049917cb0` (dev `3db646945`):

- the same Renovate dry run: two updates, Claude Code 2.1.336 and tar 8.1.2; held by the release age were Claude Code
  2.1.337, gh 2.106.1, GoReleaser 2.20.4, uv 0.13.13, sshsig v0.5.1, Codex 0.174.0, the Mise image 2026.12.3 and the
  Renovate image 45.15.1;
- npm's publish times: Claude Code 2.1.336's platform packages at 2026-12-03 18:11:25Z (darwin-arm64), 18:13:44Z
  (linux-arm64) and 18:14:53Z (linux-x64); Claude Code 2.1.337 at 2026-12-04 17:10:04Z;
- Hermes: the newest stable release is still v0.23.6; `mise outdated --bump` reports every Mise tool up to date;
- GitHub's advisory database: no advisory affects tar 8.1.2 or Claude Code 2.1.336.

## Goals / Non-Goals

**Goals:**

- Every declared input at its latest stable release that the release age admits, except those held below.

**Non-Goals:**

- A change of a supply rule.
- Installing or removing Mise on the CI hosts; the owner of the CI hosts does that (Migration Plan).
- Raising the repository's Mise floor.

## Decisions

### Mise moves to 2026.12.2, and the floor stays

- **Rests on:** the release age, which 2026.12.2 passed on 2026-12-04 at 06:36Z; the release-named directory of AIGW's
  macOS Mise, which lets the host hold 2026.12.2 beside 2026.11.14; 2026.12.0's breaking changes, which remove
  `env.mise.*`, `value` and `values` in `_.file`, `_.path` and `_.source` tables, and `shorthands_file`, none of which
  `.config/mise/config.toml` uses (its one `value` is the argument of a template filter); its monorepo task changes,
  which do not apply to a repository without a monorepo root.
- **Considered:** take 2026.12.2; hold Mise until 2026.12.3 (published 2026-12-04) passes the release age.
- **Chosen because:** 2026.12.2 is the newest release admitted. `min_version` stays 2026.10.25: it is the oldest Mise
  that may read the configuration, and no repository test asserts a diagnostic that 2026.11.15 to 2026.12.2
  introduced.
- **Applies to:** `miseImage`, `miseMacosArm64ExecutableSHA256`, the projections that derive the release from them, and
  the digest of the macOS preflight text in `.config/ci/retained-steps.toml`, whose only change is the release and its
  executable digest.

### mise-action v5.5.0 is taken by its release commit

- **Rests on:** its notes add a `min_version` input that AIGW leaves unset, since every workflow passes `version`,
  and a security policy; the inputs AIGW passes keep their meaning.
- **Chosen because:** it is admitted and changes nothing that AIGW uses.
- **Applies to:** `actions.mise`.

### Native clients move together

- **Rests on:** Codex 0.173.0's notes add status line layout, Markdown rendering, shared MCP connections and hook
  options; Claude Code 2.1.335's add commands and fix defects, and 2.1.336's add Enterprise Admin Console settings and
  search in `/help` and fix freezes and hangs, none in the settings or credential helper that AIGW projects; Hermes
  v0.23.6 rolls up the window since v0.23.5, moves Feishu, QQ Bot, DingTalk and Weixin into plugins (Feishu installed
  and idle until configured) and removes two memory providers that AIGW does not configure.
- **Considered:** take the admitted releases now; wait for Codex 0.174.0 and Claude Code 2.1.336.
- **Chosen because:** the admitted releases are the newest the rule allows now; the final sweep takes the later ones if
  they pass the release age before the proof. It took Claude Code 2.1.336; Codex 0.174.0 was still held.
- **Applies to:** `nativeClients`; the hosted native jobs are the evidence that each client still passes AIGW's
  journeys.

### Mise tools, npm and Go take their newest admitted releases

- **Rests on:** Node 26.14.0 is an LTS release of 2026-11-30; uv 0.13.11 and 0.13.12 change preview features and
  managed Python builds; glab 1.134.0 and 1.135.0 name no breaking change; ShellCheck 0.12.0 adds checks SC2336 to
  SC2341 and widens SC2114, SC2115, SC2236 and SC2237; typos 1.53.0 updates its dictionary; prettier 3.10.2 fixes
  Flow and JavaScript formatting; OpenSpec 2.3.0 adds lifecycle actions, which this repository's configuration does
  not declare; sshsig v0.3.0 to v0.5.0 require Go 1.26, refuse trailing data, malformed preambles and NUL bytes in a
  namespace, refuse key types that ssh-keygen refuses, and add allowed-signer, revocation and hybrid ML-DSA support.
- **Chosen because:** each is admitted. The new ShellCheck checks and typos words are covered by the repository's
  gates. sshsig v0.5.0 also refuses SHA-1 `ssh-rsa` signatures, DSA keys, RSA keys outside 1024 to 16384 bits and
  invalid certificates; every signer in AIGW's two release allowed-signers variables is an `ssh-ed25519` key (read on
  GitHub on 2026-12-05), which none of these touch, and the artifact package's tests pass with it.
- **Applies to:** `.config/mise/config.toml` and its lock, `package.json` and its lock, `go.mod` and `go.sum`.

### The npm overrides follow the override rule

- **Rests on:** the supply-chain requirement `A vulnerable exact transitive pin is overridden`. OpenSpec 2.3.0 pins
  cross-spawn 7.1.2 itself, so its scenario `The dependency adopts a fixed release` removes the cross-spawn override.
  OpenSpec 2.3.0 pins `skills` 1.9.0, which requires tar `^7.5.22`, inside the range that GHSA-25mm-r35j-6hgm calls
  vulnerable (`>= 7.5.22, < 8.0.0`), so the tar override stays.
- **Considered:** take tar 8.1.2, the highest fixed stable release, at once, past the release age; take it at the
  final sweep, after it passes the release age on 2026-12-05 at 04:35 CST; keep 8.0.4.
- **Chosen because:** the requirement keeps the override at the highest fixed stable release, and the maintenance guide
  lets only a security fix skip the release age (`docs/governance/dependency-maintenance.md`). 8.0.4 already fixes
  GHSA-25mm-r35j-6hgm and no advisory affects 8.0.4 or 8.1.1, so 8.1.2 is no security fix; npm's release age also
  refused it at 01:48. The lock carried 8.1.1 until the final sweep, which took 8.1.2 at 04:40, five minutes after it
  passed the release age; no advisory affects it. cross-spawn 8.0.0 is not taken: the override that would pin it leaves,
  and OpenSpec's own pin decides. The lock refresh also moves brace-expansion 5.1.0 to 5.1.2 (published 2026-11-30
  06:14Z), inside OpenSpec's `^5.0.12`.
- **Applies to:** `overrides` in `package.json`.

### The Renovate image is held

- **Rests on:** the owner's word of 2026-11-18 that the host keeps one Renovate image; openai-responses-proxy pins
  45.3.2.
- **Considered:** take 45.15.1 here alone; hold until both repositories move together.
- **Chosen because:** taking it here alone would give the host two images. The proxy's supply belongs to its own
  session, so both move together in a later refresh.
- **Applies to:** `vars.renovate_image`.

### The final sweep before the proof takes what has passed the release age by then

- **Rests on:** gh 2.106.1, GoReleaser 2.20.4, uv 0.13.13, Codex 0.174.0, Claude Code 2.1.336, tar 8.1.2 and sshsig
  v0.5.1 pass 24 hours between 02:09 and 23:28 CST on 2026-12-05; Mise 2026.12.3 is held, because the host's
  runner-owned executable is installed for 2026.12.2.
- **Chosen because:** the owner asked for the latest stable release, and the proof binds the head it proves; a release
  that becomes admissible after the proof waits for the next refresh. The sweep at 04:37 took Claude Code 2.1.336 and
  tar 8.1.2; the others were still under 24 hours old and wait for the next refresh. Mise stays at 2026.12.2 in this
  Change, since the host's installation is requested for that release.
- **Applies to:** every input except `miseImage`, `miseMacosArm64ExecutableSHA256` and `vars.renovate_image`.

## Risks / Trade-offs

- **Hermes v0.23.6 changes what the native journey sees** (its plugin installation at start) → the hosted native jobs
  run the journeys with the pinned release before `dev` moves; a failure holds Hermes at v0.23.5 in this Change.
- **ShellCheck 0.12.0 or typos 1.53.0 refuse a current file** → `mise run check` shows it before the archive; the file
  is corrected in this Change.
- **sshsig v0.5.0 refuses a signature that AIGW produced** → the artifact package's tests and the release journey's
  verification of signed artifacts show it; a refusal returns the module to v0.2.0.

## Migration Plan

1. Before the proposal's first GitLab pipeline, the owner of the CI hosts, the session `ETHOS 仓库纳管`, installs the
   verified executable as `/opt/mise-aigw-cli/2026.12.2/bin/mise` on the GitLab macOS ARM64 host, beside 2026.11.14,
   root-owned and not writable by the runner accounts, and reads back its digest and version under `ci-aigw-review`
   and `ci-aigw-protected`. This session asked for it on 2026-12-05 at 00:44; that session reported it done at
   about 01:16, with the digest and version read back as root and under both runner accounts and 2026.11.14 left in place.
2. After the landed commit is on `dev` and `main` of both Forges and no open proposal lacks it, the same owner removes
   `/opt/mise-aigw-cli/2026.11.14`. Until then a ref of the earlier declaration, such as an earlier tag, still runs.
