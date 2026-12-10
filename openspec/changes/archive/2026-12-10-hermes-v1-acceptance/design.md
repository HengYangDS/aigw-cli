# Design

## Context

- The pin: `.config/ci/pipeline.cue:411-413` names `hermes.commit` `a6d60eda2aa6d0bf59189a79647ca8e35600a141`
  // v0.23.6 and `hermes.installer` `8d965a52…` (read 2026-12-10).
- The candidate calculation on the accepted checkout at `198cbb82` (label `dv1210c`, 2026-12-10) lists
  `github-tags NousResearch/hermes-agent v0.23.6 → v1.0.0` among the updates it would take. The publisher's time for
  the release is 2026-12-08T12:23:18Z, past the declared 24-hour age.
- The supply (`tools/ci/native_clients.go`, `installHermes`) downloads `scripts/install.sh` at the pinned commit,
  fails closed unless its SHA-256 equals the pin, runs it with `--commit <pin> --non-interactive --skip-browser`, and
  then proves the checkout equals the pin both ways with a clean diff.

## Goals / Non-Goals

**Goals:**

- Move the pin to the vendor's stable line, and prove the Hermes journey passes on that release.

**Non-Goals:**

- Any v1.0.0 Desktop, Cloud, Inbox or plugin-catalog feature.
- Changing what AIGW projects into a Hermes home.
- The other candidates the 2026-12-10 calculation lists: the mise image, glab, the Go modules and the npm locks
  belong to the supply Change that follows.

## Decisions

### 1. v1.0.0 is taken in its own Change

The release needs the native journey of its own, and the other candidates have different owners (a CI image, a CLI
tool, module and lock versions). Rejected: folding the pin into the next supply refresh, which would make a major
release's acceptance depend on unrelated updates landing at the same time.

### 2. The installer checksum binds the same commit as the pin

The supply refuses a checksum mismatch before it runs anything, so the checksum is a second binding of the same fact:
a wrong value fails closed instead of installing a different release. The new value was computed by fetching
`https://raw.githubusercontent.com/NousResearch/hermes-agent/2e0157dd930767521e3f9ed1a7f61a7b59a0576d/scripts/install.sh`
and hashing it on 2026-12-10.

### 3. The upgrade notes touch no surface AIGW owns

Each note and the surface it would have to touch to matter here:

- Webhook signature V2: AIGW sends no webhook to Hermes and runs no Hermes gateway.
- Messaging platforms and memory backends moved to plugins: AIGW installs no plugin and writes no messaging settings.
- Slash commands consolidated: AIGW writes no slash command.
- Dashboard and `hermes serve` sessions in the profile's gateway: AIGW drives neither.
- Subagents have no step cap: no AIGW declaration sets one.
- New installs start at login: the journey's installer runs `--non-interactive`, which the note names as unchanged.
- Chromium no longer bundled: the journey passes `--skip-browser`.
- Scheduled jobs deliver to the Inbox: AIGW schedules nothing in Hermes.

A change in a surface the notes do not mention is not settled by them; the journey is the measurement that would show
it, and it runs before the pin lands.

### 4. The real-client journey is a landing gate, not a task

`mise run native` on this host runs the Go analysis gate and the `native_resource_acceptance` suite; it supplies no
client. The journey that installs the pinned release through the official installer, and runs AIGW's reads and writes
against it, is the hosted native job: `ci native-clients supply` with this pin, then
`tools/release accept-native … --clients`, on macOS and on Linux. That is a landing gate the Forge records, so the
Change's tasks hold the two local gates, `mise run native` and `mise run check`, and the design names the hosted
evidence the claim rests on.

## Risks / Trade-offs

- A major release can carry a break the notes omit. The journey installs the release and runs AIGW's own reads and
  writes against it; a break fails the journey and the Change stops before the pin lands.
- The installer runs `git` against the vendor's repository; its mutual-ancestry proof fails on a tag that moves
  under us, which is a stop, not a pass.
- Rollback is the previous pin (`a6d60eda…` / `8d965a52…`); the release stays available at its commit, so rollback
  needs no migration.
- The journey reaches the vendor's host for the installer and the release. An unreachable host leaves the acceptance
  unproved rather than passed.
