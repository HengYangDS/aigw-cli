# Agent Entry Points

Use the installed ETHOS product. Run `ethos status --json` in the target
worktree and follow its current result; the version-matched guidance it reports
under `governance_context.agent_guidance.path` is the operating contract.
OpenSpec owns accepted Change intent and its task progress. Before changing
tracked files, obtain a passing current `ethos lane prewrite` decision for the
exact root and paths. This file grants no mutation authority, and no host state,
projection or visible Work Lane does.

This repository is **AIGW CLI**, a local control plane for providers,
Tokens, models, each client's selection, and native client
files.
It does not run a proxy, listen on a port, carry API traffic, or own Codex
conversation state.

## Governance entry

The installed ETHOS product is the immutable installation that
`ethos/runtime/CURRENT` in the Git common-dir selects, and shared governance
comes from it. AIGW's executable quality policies live in `.config/checks/`;
repository-specific constraints stay with their owning documents. Add a local
Skill under `.agents/skills/` only for a distinct repeated AIGW procedure, with
its references inside that Skill. Runtime assets belong to their consuming
package, not an unowned root `resources/`.

## Canonical Surfaces

- [Project overview and setup](README.md)
- [Contribution and verification workflow](CONTRIBUTING.md)
- [Documentation root](docs/README.md)
- [Authority and projection boundary](docs/architecture/authority-and-projection-boundary.md)
- [Change and release policy](docs/governance/change-and-release-policy.md)
- [Decision Records](docs/decisions/README.md)
- [DR-0001](docs/decisions/dr-0001-control-plane-data-plane-boundary.md)
- [Release history](CHANGELOG.md)

## Authority Order

1. Current user instruction and explicit lifecycle authorization.
2. Source code, tests, schemas, package metadata, and CI.
3. Canonical documents and decisions under `docs/`.
4. AIGW-owned marked projections and their sidecar state.
5. IDE caches, client runtime state, generated reports, and logs.

A projection is an owned, re-creatable output--not an independent source of
truth. Do not alter Codex JSONL, SQLite, archived conversations, model metadata,
or a local proxy deployment to make a configuration test pass.

## Boundary

- Codex Desktop owns the model chosen by each existing conversation and its
  transcripts.
- AIGW configures only explicitly enabled client surfaces; unrelated
  application settings and private runtime state remain outside its ownership.
- AIGW owns marked provider blocks, endpoint selection, credentials, and the
  guarded projection across configured Codex homes shared by CLI and Desktop.
  [Compensation](docs/decisions/dr-0006-transactional-client-projection.md)
  preserves newer edits; it does not provide atomic visibility across files.
- AIGW does not own Codex Desktop-only GUI settings.
- The source-level client registry contains Claude Code, Claude Desktop,
  Codex, and Hermes. Missing clients remain untouched. Claude Desktop uses its
  separate third-party inference library rather than Claude Code settings; its
  release support remains gated by mode-specific native evidence.
- External Responses compatibility services, when explicitly selected by an
  operator, own their transport and lifecycle. AIGW projects their explicit
  client-scoped forwarding destination without replacing the provider's upstream
  endpoint or identity. It must not install, start, stop, reload, or configure
  those services.

## Analyzer isolation

An analyzer may inspect `main` read-only. Write-capable analysis uses an owned
non-`main` worktree and a private per-operation `TMPDIR`. Follow
[output ownership and cleanup](CONTRIBUTING.md#output-ownership-and-cleanup)
for temporary files, verification output, and tool-native evidence. Before
retiring its worktree, establish that the owner has handed off or terminated
and no owning task remains live. Worktree visibility alone is not retirement
authority.

## Engineering quality

- The [coverage policy](.config/checks/coverage/policy.toml) is the coverage SSOT. Every canonical Go
  package participates, no source or package exclusion is permitted, and the
  policy owns the native Go statement floor, package-observation contract,
  comparison semantics, measurement, remediation, and review conditions.
  Declaration-only packages remain visible as not applicable after source
  inspection; a native zero-statement denominator is not a percentage. Do
  not infer unsupported metrics or add an unmaintained analyzer to manufacture
  a stronger-looking claim.
- Keep one semantic owner for each policy and behavior. Prefer cohesive domain
  packages, explicit dependency direction, and narrow interfaces; apply SSOT,
  DRY, MECE, and SOLID rather than duplicating policy across scripts or CI.
- Do not introduce source-level compatibility shims, forwarding wrappers,
  alias-only packages, or re-exports. Claude Code uses its official user
  settings projection and credential-helper contract; AIGW never intercepts
  the `claude` command or mutates shell profiles.
- Every commit reachable from a published branch tip must equal the locally
  constructed product object and verify against an explicit product trust
  input. Object signing and peer transport authentication are separate. A
  Forge may verify and host an object but must never rewrite identity, rebuild
  history, or re-sign a tag.
- Trusted CI changes and releases require native source evidence for the same
  product tree on macOS and Linux, the
  [supported platforms](docs/governance/change-and-release-policy.md#native-platform-evidence).
  Work is local first, and each Forge is an independent peer: GitHub runs
  macOS on `macos-latest` and Linux on `ubuntu-24.04`, GitLab runs them on its
  ARM64 macOS and Linux runners. Where the peers overlap, the one CUE graph is
  their one mirrored declaration and generates both pipelines; each peer
  executes and reports its own required matrix. Runner unavailability leaves
  that peer unverified rather than borrowing the other peer's result.
  Cross-compilation and package inspection cover additional CPU targets but do
  not replace native execution of the published portable artifact and its
  [installation lifecycle](docs/governance/change-and-release-policy.md#native-platform-evidence).
- A claim only a real client can settle must be evidenced by a tracked
  verification command that records the client identity it measured, never by a
  test that skips itself when the client is absent. The Codex model catalog
  projection is verified this way; see [CONTRIBUTING](CONTRIBUTING.md).

## Required verification

```bash
mise install --locked
mise run bootstrap
mise run check
mise run native
```

Verify the exact introduced commit range through
[Forge object verification](docs/operations/forge-operations.md#verify-local-objects).
Whole-history and release-tag audits are separate scopes, not ordinary change
admission.

Use `aigw sync --dry-run --json` before a configuration mutation where a target
is drifted or a multi-target projection needs review. It must remain credential-
free and must not restart any client.
