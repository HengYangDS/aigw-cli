# Design: retire the GitLab peer

## Context

`aigw-cli` declares two publication peers in `.ethos/release.toml` (GitLab at lines 1–7, GitHub at 9–15). The
declaration reaches three places that never read the file itself:

- **CI.** `.config/ci/pipeline.cue` holds the semantic graph; `tools/ci/projection/reconcile.go:49-56` projects it,
  and the `ci-projection` quality gate (`tools/ci/quality.go:84`) byte-compares `.gitlab-ci.yml` with the CUE export.
- **Release tooling.** `tools/release` publishes to a peer per command (`upload-gitlab`, `publish-gitlab` in
  `tools/release/commands.go:136-186`) and derives peer names from git remotes in
  `tools/release/construction/git_metadata.go:40-55`.
- **Product runtime.** `internal/program` is not tooling: the `aigw` binary runs it. `source.go:27-31` gives every
  build two release sources, one of them GitLab, named at run time by `AIGW_GITLAB_RELEASE_ORIGIN` and
  `AIGW_GITLAB_RELEASE_REPOSITORY`; `gitlab.go` holds the client, and `update.go:36,206-208` and `preview.go:134-140`
  use it.

The accepted requirements already allow fewer than two peers: `release-distribution/spec.md:247-264` states "zero, one,
or two independent optional … peers", and ETHOS's own reference (`integration-and-release.md` in the runtime) says
"zero, one or many declared peers". Nothing in this repository requires two; the second peer was a choice.

## Goals / Non-Goals

- **Goal**: GitHub is the repository's only publication peer, and every lane step names one forge.
- **Goal**: no tracked file, CI graph, tool, test or document keeps a GitLab capability, command or procedure.
- **Non-goal**: `openai-responses-proxy`, which keeps its GitLab peer; the owner limited this change to `aigw-cli` on
  2026-12-16.
- **Non-goal**: GitHub's protection rules, required checks, workflow files and publication procedure.
- **Non-goal**: rewriting published history; `history-rebuild` keeps its own scope and narrows its peer list itself.

## Decisions

### The GitLab peer is removed, not disabled

Alternatives were to keep the runtime source behind a flag, or to drop only the CI surface. Both leave a capability
the owner removed on 2026-12-16, and either keeps a spec requirement and a test topology that no longer exists. The
product runtime is included because a build that does not support a forge should not carry its client.

### The retired run-time origin fails closed

An official build embedded one source and accepted a second only through the two GitLab variables. After removal,
`aigw self update` and release construction SHALL refuse when either variable is set, naming it, instead of silently
falling back to GitHub: an operator who still passes them is configuring a source that no longer exists, and the
existing requirement already refuses an unknown GitLab source at construction time. The refusal replaces the
"read that peer as well" behavior; it is a breaking change and the changelog says so.

### A requirement that names two peers is replaced, not edited

OpenSpec's strict validation requires a MODIFIED requirement to keep every scenario name the accepted spec has, and
it refuses one requirement name in both ADDED and REMOVED. A scenario named for GitLab, or for "both peers", cannot
stay true once one peer is gone, so a requirement whose own name or scenarios state two Forges is removed under its
old name and added under one that states the declared peer: nine in `ci-diagnostics`, `release-distribution`,
`supply-chain`, `product-quality` and `program-lifecycle`. Every other requirement that mentions the retired peer is
MODIFIED in place. No requirement text exceeds the archive's 500-character bound.

### The CUE graph loses the GitLab root as one unit

`pipeline.cue:429` reads `nativeArtifactToolchain.gitlab[platform]`, defined by the loop at `:215`; removing the loop
member alone makes every `cue export` fail, GitHub's included. The GitLab root object (`:775-935`), its job classes
(`:684, :748, :762`), `gitlabControlPlatform` (`:241`), `nativeEvidence.*.gitlab` (`:284-297`),
`gitlabVerificationCondition` and `gitlabPipelineRules` (`:325-352`), the `gitlab` arms at `:128, :163, :195`, and
`nativeArtifactScope` (`:420-440`, consumed only by GitLab jobs at `:690, :755`) leave in one commit, so no
intermediate tree has an undefined field. The GitHub arms stay byte-identical; `go run ./tools/ci project` regenerates
the two GitHub workflows unchanged and `project --check` proves it.

### Two-peer tests are deleted, not weakened

`internal/program/acceptance/peers_test.go` and the GitLab acceptance files assert cross-peer agreement and fallback.
With one peer those properties have no subject; rewriting them into one-peer variants would keep a test that proves
nothing about agreement. They are removed, and the one-source behavior they protected is asserted where it now lives:
the embedded source, the retired-variable refusal, and tag/asset identity against the single declared peer.

### `glab` leaves with its last consumer

The `glab` pin (`.config/mise/config.toml:53`, `.config/mise/mise.lock:321-341`) and the peer tool lists exist for
GitLab jobs and the GitLab release commands. Both leave, so the pin leaves; the GitHub tool set is unchanged.

### The decision records are extended, not edited

`docs/decisions` is append-only. A new record (`dr-0014-one-forge`) states the retirement, its date, the owner's
reason and the clauses of `dr-0007` that it supersedes (the two-peer wording at `:27-38`); `dr-0008`, `dr-0010` and
`dr-0013` keep their text and gain no edit. `AGENTS.md:106-111` and the guides state the current policy.

## Authority boundaries

- `.ethos/release.toml` stays the single declaration of the peer set; nothing else gains a copy of it.
- GitHub's protection, required checks, workflow files and procedure do not change.
- ETHOS records, lane state and publication receipts are untouched; only the set of peers a publication names shrinks.
- The GitLab project itself is outside the repository: its deletion is an operator action after landing, recorded in
  the decision record, and not a task of this change.

## Risks / Trade-offs

- **A user's update path changes.** A portable install pointed at the GitLab peer stops updating and, with the
  variables set, refuses with their names. The changelog states it; nothing weakens GitHub's embedded source.
- **`release.toml` is validated by the pinned ETHOS binary**, not by this repository. A publish preview in the lane
  proves the one-peer file before the change is archived; the runtime's own reference documents zero-to-many peers.
- **Removing the `gitlab` remote changes a shared file**: `.git/config` is shared by every worktree, and the lane
  driver sets each lane branch's remote to `gitlab` (`lane.zsh` start step, outside this repository). The remote goes
  only after this change lands and its lane retires, and the driver's line is corrected in the same batch so the next
  lane does not set a dangling branch remote.
- **`openspec/changes/history-rebuild` still plans to re-create both peers.** That plan predates the owner's decision
  and is not executable while ETHOS has not run the rebuild; this change does not edit another change's artifacts.
  The decision record names the collision, and `history-rebuild` must narrow its peer list to GitHub before it runs.
- **A partially removed CI surface is worse than none.** If the CUE export or the projection check fails on the
  branch, the change stops: GitHub's graphs must stay reproducible throughout.

## Migration

1. Land the repository change; GitHub publication continues on the existing path.
2. Remove the `gitlab` remote in one batch with the lane retirement, verify `git remote -v` names `github` only, and
   correct the lane driver's branch-remote line in `agentic-workstation-notes`.
3. Delete the GitLab project (`id` 456, `f55db248497649a3f31d789e38f52ae8.283623f7ec7f8370b813f268a1ae5e14.private-peer.invalid`). Its refs are all present on
   GitHub (108 of 108 on 2026-12-16), its registry is empty; its 20 Releases, generic packages and merge requests are
   lost and are not recoverable from this repository.
