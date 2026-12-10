## Why

AIGW pins the Hermes native client release in the CUE authority — commit `a6d60eda2aa6d0bf59189a79647ca8e35600a141`
// v0.23.6, read from `.config/ci/pipeline.cue` on 2026-12-10 — and its native journeys install exactly that release
through the vendor's own installer. Hermes published v1.0.0 "The Olympus Release" on 2026-12-08T12:23:18Z, neither
draft nor prerelease, and the repository's candidate calculation on 2026-12-10 reports it as an available update, so
the 24-hour release age admits it. The release the journeys exercise is one stable line behind the vendor's.

## What Changes

- Pin the release commit to `2e0157dd930767521e3f9ed1a7f61a7b59a0576d` (tag `v1.0.0`) and the installer checksum to
  `834210f073bf44b46d7831cb909287a5582de9dcad322c76e8fd7a70339faa39`, the SHA-256 of that commit's
  `scripts/install.sh`.
- Re-run the native Hermes journey on that release: the supply installs it from the official installer after the
  checksum matches and proves the checkout is the unmodified pinned commit; the journey records the client identity
  it measured.
- Record in the design which of v1.0.0's upgrade notes could touch a surface AIGW writes, and that none does.

No product behavior changes. The metadata sets `skip_specs: true`, and the accepted requirements that already state
the behavior are `supply-chain`'s "Each native host supplies its official clients" (the installer's pinned checksum
and the unmodified pinned checkout) and "Candidate calculation reads every pin" (scenario "A pinned client publishes
a newer stable release"). This Change changes a declared value those requirements read.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None. `supply-chain` states the behavior unchanged; only the pin's value moves.

## Impact

`.config/ci/pipeline.cue` and its generated projections, `CHANGELOG.md`, and the native supply the journey installs.
No client file, command output field or schema changes; rollback is the previous pin, with no migration.
