## Context

Read at 2026-12-14 13:24Z. Each row is the newest stable release of its source
that had passed the 24-hour age.

| Input          | Locked  | Candidate | Published (UTC)      | Age    | Class                  | Acceptance                                  |
| -------------- | ------- | --------- | -------------------- | ------ | ---------------------- | ------------------------------------------- |
| Renovate image | 45.19.1 | 45.32.2   | 2026-12-13T09:48:44Z | 27.6 h | image                  | local dependency gates                      |
| Codex          | 0.175.0 | 0.177.4   | 2026-12-12T22:05:14Z | 39.3 h | native client, pre-1.0 | installed client, journey on both platforms |
| Claude Code    | 2.1.341 | 2.1.346   | 2026-12-11T18:45:41Z | 66.6 h | native client          | installed client, journey on both platforms |
| Hermes         | v1.0.0  | v1.0.3    | 2026-12-12T20:35:40Z | 40.8 h | native client          | installed client, journey on both platforms |

Inside the age: 45.34.3 is the newest Renovate release, published
2026-12-14T13:19:33Z, and is held until 2026-12-15T13:19:33Z. The candidate is
the newest release past the age, not the newest release.

Times are read from each source's own record: `gh api` on
`renovatebot/renovate` and `NousResearch/hermes-agent`, and `npm view` for the
two clients. The declared age is 24 hours.

## Goals / Non-Goals

**Goals:** the image and the three client pins name their candidates; the
repository's source gate and native acceptance pass on the moved tree; the
real-client journey records the versions it measured on both platforms.

**Non-Goals:** no product behavior change, no move of a release inside the
age, and no repeat of the rows the 2026-12-14 supply refresh moved.

## Decisions

**D1 — The candidates are computed here, not inherited.** The supply Change
read its table at 11:52Z and held these four; this lane reads them at 13:24Z
and takes the newest release past the age at that time. A later reading may
name a newer candidate, and the table then records both.

**D2 — The image is digest-pinned and cached.** The literal is
`ghcr.io/renovatebot/renovate:45.32.2@sha256:4947fcc4524d19633a8ba8f83429e9afa174b15b572b316b819900b645e41e69`,
the manifest-list digest GHCR reports for that tag. The dependency policy step
runs the image with `--pull=never`, so the local store must hold it before the
check runs.

**D3 — The client pins move together in CUE.** `nativeClients.codex` and
`nativeClients.claude` live in `.config/ci/pipeline.cue`, and the generated
GitHub verify jobs carry them. GitLab's native job runs from its own inputs and
does not install them, so these two pins act on GitHub. No generated file is
edited.

**D4 — Hermes moves its commit, not its installer.** The v1.0.3 tag
dereferences to `0d1146454c1f98757ec420f14ab480c29dc8367e`, and
`scripts/install.sh` at v1.0.0 and v1.0.3 hashes to the same
`834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39`, so the
installer digest stays and only the commit and its tag comment change.

**D5 — Each pin's acceptance is its own journey.** The native jobs install the
versions the pins name and run the real-client journeys; the check's client
step records the identity it measured. A client that fails its journey stops
the Change rather than being worked around, and a peer whose job does not run
is left unverified.

## Verification

- `mise run check` exits 0 on the head task 2.1 names, with its statement
  coverage; the dependency gate is a separate `mise run dependencies:check`
  that exits 0 on the same head.
- `mise run native` exits 0 on the head task 2.2 names. Its product journey
  runs against client fixtures, not the clients installed on this host; the
  pinned clients are measured by GitHub's `--clients` native jobs, which the lane's
  publication step reads.
- GitHub's native jobs, dispatched with `native_clients=true` and a non-empty
  `baseline_tag`, install the two pinned clients and pass their journeys;
  GitLab's native job reports its own result, which these pins do not govern.
- `mise run dependencies:check` and `mise run dependencies:inspect` pass with
  the image present in the local store.

## Risks / Trade-offs

- Codex 0.169 once returned a deprecated key as an error item and failed the
  client check; a later minor may change the catalogue shape. The check settles
  it, and a refusal is reported rather than worked around.
- Claude Code 2.1.346 may change its settings surface. AIGW projects only its
  documented user settings, so a change shows up in the client check.
- The image moves 13 minor lines. Renovate publishes many minors a day and they
  may change what the dependency proposals contain; the two local dependency
  gates are its proof, and no CI job in this repository runs it.
- Hermes v1.0.3 may change its model catalogue; the model projection is re-read
  by the Hermes client check.

## Migration

One commit moves the four pins and the CHANGELOG entry; the check runs on the
committed heads the tasks name, then the native acceptance and the hosted jobs.
