# Retire the GitLab peer

## Why

The repository declares two publication peers, and every lane publishes, unproposes and retires on both. The GitLab
instance is a private host that is regularly unreachable from this machine and from CI, so the second peer adds a
failure mode and a step to every release while holding nothing the public forge lacks: on 2026-12-16 its 108 refs were
all present on GitHub, and its registry was empty. The owner decided on 2026-12-16 to keep one forge.

## What Changes

- **BREAKING** `.ethos/release.toml` declares GitHub as its only publication peer. A release, a proposal and a
  retirement name one forge, and no step waits on, retries against or reports a second one.
- **BREAKING** The `gitlab` git remote is removed from the repository. The GitLab project (`id` 456,
  `f55db248497649a3f31d789e38f52ae8.283623f7ec7f8370b813f268a1ae5e14.private-peer.invalid`) is deleted once the change has landed, as the owner asked; its
  releases, packages and merge requests go with it and are not restorable from this repository.
- The GitLab CI surface leaves the repository: `.gitlab-ci.yml`, the GitLab arm of the pipeline generator in
  `.config/ci/pipeline.cue`, and the architecture and retention checks that name them.
- Code and tests that exist only to speak GitLab's API are removed, and the forge program keeps one implementation.
- The accepted requirements that state two named peers are modified so that peers stay optional and independent and
  the repository declares one. Peer independence, the zero-peer and one-peer arrangements, and the single-atomic-push
  rule keep their present meaning.
- Documentation, the repository's entry file and the decision records that describe the two-peer operation are
  updated, and a decision record states the retirement and its reason.

## Capabilities

### New Capabilities

None. The peer arrangement keeps its present requirements, with the declared peer set narrowed.

### Modified Capabilities

- `release-distribution`: requirements and scenarios that name GitLab and GitHub as the two selected peers now name
  the declared peer set and its single member.
- `repository-organization`: only if its peer scenario names the retired forge; checked while writing the delta.

## Impact

- Configuration: `.ethos/release.toml`, `.gitlab-ci.yml`, `.config/ci/pipeline.cue`,
  `.config/checks/architecture/policy.toml`, `.config/ci/retained-steps.toml`, `.config/mise/mise.lock` (the `glab`
  pin), and the hosted CI variables that select GitLab runners.
- Code: `internal/program` (its GitLab client, source and update paths, preview), the acceptance suite, and the
  release and forge tools that read the peer list.
- Documentation: `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `docs/governance/`, `docs/guides/forge-operations.md`,
  and the decision records that rest on two peers (`dr-0007`, `dr-0008`, `dr-0010`, `dr-0013`).
- The GitHub peer's behavior, protection rules and hosted checks are unchanged.
- Rollback within the repository is re-adding the remote and the peer declaration. The GitLab project itself is not
  recoverable from here after deletion.

## Out of scope

- `openai-responses-proxy`, which keeps its GitLab peer; the owner limited this change to `aigw-cli` on 2026-12-16.
- Any other GitLab instance or project.
- Changing GitHub's protection, check set or publication procedure.
