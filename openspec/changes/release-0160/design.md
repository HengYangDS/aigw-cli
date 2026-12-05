## Context

`VERSION` and the first heading of `CHANGELOG.md` are the product's version and release chronology
(`docs/governance/change-and-release-policy.md`). The product Changes are archived on `dev` before this one, so the
preparation is written under a Change of its own and archived last, the Change that the release steps bind to.

## Goals / Non-Goals

**Goals:**

- One commit that names 0.16.0 in both files, on which the release proof, the candidate and the tag are made.

**Non-Goals:**

- Any product change. The entries under the new heading were written by the Changes that made them.

## Decisions

### The release is 0.16.0

- **Rests on:** two entries change what a caller may rely on. `aigw provider balance --json` moves to `schema_version`
  3, where `token` is absent for a provider that reports no Token quota, and `aigw provider edit` refuses
  `--balance-user-id` for a probe that reads none and `--balance-token-stdin` alone for a probe that reads one. A
  script that passed `--balance-user-id` for AIHubMix or that reads `token` unconditionally breaks under the smaller
  version, which Semantic Versioning does not allow. The team file stays at version 9: AIHubMix's `balance` table uses
  a shape that 0.15.1 already reads, and a build without its probe reports that it has none instead of failing.
- **Considered:** 0.16.0; 0.15.2.
- **Chosen because:** the owner chose to release on 2026-12-05 and the changes break callers' expectations, so the
  minor version moves. No configuration that 0.15.1 accepts becomes unreadable.
- **Applies to:** `VERSION`, the changelog heading, the tag `v0.16.0`.

### The heading carries the UTC day of the preparation

- **Rests on:** the release policy's rule that an older heading needs its exact signed tag and date; the tag is made
  on or after the preparation's UTC day, and the proof refuses a heading dated after the current UTC day.
- **Considered:** the local day; the UTC day.
- **Chosen because:** every earlier heading is a UTC day.
- **Applies to:** `CHANGELOG.md`.

## Risks / Trade-offs

- The candidate is accepted before the tag (`candidate-with-supply`), as for 0.15.1; a failure holds the release and
  no tag exists yet.
- Notarization needs the owner's console unlocked; the release waits for it after the candidate is accepted.
- The installed team file is applied again after the cask upgrade, and then AIHubMix's live balance read is the only
  step that can settle the probe's real answer; it needs the owner's system access token and spends no model calls.
- `aigw check --depth client` runs through the installed release on each client; it spends the check's usual requests.
