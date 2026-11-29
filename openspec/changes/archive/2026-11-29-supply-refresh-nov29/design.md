## Context

Sources, read on 2026-11-29 between 11:24 and 11:30 CST at dev `1186e29ce`:

- the repository's Renovate image 44.239.1 in two dry runs of its own policy (`--platform=local --dry-run=full`,
  read-only mount), at 11:24 and 11:26: no update past the release age; held were the Renovate images 44.264.1 and
  45.4.0, `jdx/mise-action` v5.4.0 and Hermes v0.23.5;
- `mise outdated --bump` at the declared 24 hours: no tool of the repository behind;
- the Go module proxy (`go list -m -u`): no direct requirement behind;
- npm's publish times of Codex, Claude Code and OpenSpec: the pinned 0.172.0, 2.1.332 and 2.2.0 are the newest;
- Hermes's releases: v0.23.5, published 2026-11-28 at 03:20:13Z. Its tag names commit
  `a428f5344f777ccafe389c79d5b09384abef1437`; its `scripts/install.sh` has the SHA-256 that v0.23.4's has, read the way
  that reproduces v0.23.4's pinned digest;
- a lock refresh of the npm tree in a copy, with the locked npm 12.2.3 and `--before` 24 hours earlier.

## Goals / Non-Goals

**Goals:**

- Every declared input at its latest stable release that the release age admits, except the two held below.
- One source for the native client pins, which the supply projection test reads.

**Non-Goals:**

- A change of a supply rule, including Renovate's buffer below.
- The host's installed Hermes, which its operator owns.

## Decisions

### Hermes v0.23.5 is taken by its release commit

- **Rests on:** the tag, commit and installer digest above. The release notes call it a patch release that rolls up
  338 merged pull requests since v0.23.4 and defer the curated notes to v0.24.0. The pin is the Hermes that the native
  client acceptance of a release installs (`inputs.native_clients`); that acceptance, not this lane's proof, runs it.
- **Considered:** wait for v0.24.0's notes; take v0.23.5 now.
- **Chosen because:** the release age admits it, and the next release's native acceptance exercises it with AIGW
  before anything is published; the missing notes change neither.
- **Applies to:** `nativeClients.hermes`.

### The lock refresh takes what the release age admits

- **Rests on:** the policy's lock maintenance, by which transitive releases move only with a lock refresh, and npm's own
  `min-release-age` in `.config/npm/npmrc`. `@inquirer/core` 12.1.0 asks for `mute-stream` `^4.0.0` and 12.1.1 for
  `^3.0.0`.
- **Considered:** hold `mute-stream` at 4.0.0 with an override; take the range that the dependent publishes.
- **Chosen because:** the supply rules allow an override only for a vulnerable pin, and none is published for
  `mute-stream` 3.0.0.
- **Applies to:** `package-lock.json`.

### The supply projection test reads the pins from the declaration

- **Rests on:** the repository owner's rule of 2026-11-18 that a test which repeats a configured value is hard-coding;
  `declaredValue` in the same package decodes one expression of the CI declaration for exactly this use.
- **Considered:** restate the new pins in the test; read them from `nativeClients`.
- **Chosen because:** one source changes in a refresh, and the test still requires an exact version for each npm
  client, a full commit and a SHA-256 for Hermes.
- **Applies to:** `TestNativeClientSupplyMatchesEachHostsJourneys`.

### The Renovate image and `jdx/mise-action` v5.4.0 are held

- **Rests on:** the policy requires a release timestamp (`minimumReleaseAgeBehaviour: "timestamp-required"`) and the
  docker datasource gives none; the host keeps one Renovate image for its repositories (the decision of 2026-11-18).
  `jdx/mise-action` v5.4.0 was published on 2026-11-28 at 17:53:11Z, under 24 hours before the sweep. Renovate adds its
  default `minimumReleaseAgeBuffer` of 30 minutes to the declared age, so both dry runs held Hermes v0.23.5 although 24
  hours had passed at 03:20:13Z; Renovate admits it from 2026-11-29 at 03:50:13Z.
- **Considered:** pin Renovate 44.264.1 or 45.4.0; hold both.
- **Chosen because:** the repository's own policy holds the image, and moving the host's one image is the host supply
  owner's change, not this lane's. `jdx/mise-action` v5.4.0 is not yet admitted.
- **Applies to:** `vars.renovate_image` and the `jdx/mise-action` steps. Owner: this session's next supply refresh;
  the buffer goes to the next Change that edits the release-age filler (`tools/ci release-age`).

## Risks / Trade-offs

- **Hermes v0.23.5 changes a journey that AIGW's acceptance covers** → the next release's native acceptance fails
  before publication, and the pin returns to v0.23.4.
- **A transitive release changes a check's output** → the lane runs the fast gates on each commit and the full proof
  on the archive head.
