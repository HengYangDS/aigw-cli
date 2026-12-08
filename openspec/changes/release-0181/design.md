## Context

`supply-refresh-dec08` landed on `dev` at `6321d51fa` on 2026-12-08. It moved three Mise tools, one npm package and
its license line, six Go modules, the two native clients and the Renovate image; it held the Mise image and
`jdx/mise-action`, each with its reason in that Change's design. No product behavior changed.

## Goals / Non-Goals

**Goals:**

- `VERSION` and the changelog name 0.18.1 for the day of the preparation, in UTC.

**Non-Goals:**

- Any product, test or specification change.
- Re-opening the held supply items; they belong to a later Change with the CI host step.

## Decisions

1. **The entry records the supply refresh as a repository-level change.** A user receives the same behavior; the
   history still states what moved, because the shipped binaries are built from it.
2. **The date is the UTC day of the preparation**, as the release tooling requires.

## Risks / Trade-offs

- None beyond the release mechanics the tooling already gates: the first versioned heading must equal `VERSION`, and
  the tag must name this Change's archive commit.

## Migration Plan

1. Land this Change on `dev`.
2. `release-step.zsh` publishes `main`, signs `v0.18.1` and builds the bundle; `release-chain.zsh` notarizes,
   publishes the GitHub Release, moves the tap and cuts over.
