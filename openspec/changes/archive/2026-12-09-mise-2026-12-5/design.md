## Context

AIGW's CI runs Mise three ways. GitLab's Linux jobs run the `miseImage`
container, pinned by index digest, and its tag also becomes `miseVersion`, the
release GitHub's jobs install through `jdx/mise-action`. GitLab's macOS ARM64
host runs Mise natively; since `mise-2026-11-7` (2026-11-13) each of AIGW's six
jobs there verifies AIGW's own executable, held since `mise-2026-11-14` in
`/opt/mise-aigw-cli/<release>/bin`.

That Change's recorded reason was that the host's shared Homebrew Mise is
another owner's and no job checks it: "Once the declaration moves, those jobs
would silently run another release than the one that every other Forge job
runs, which the supply-chain specification forbids."

On 2026-12-09 the host's shared Mise is 2026.12.5
(`/opt/homebrew/bin/mise -> ../Cellar/mise/2026.12.5/bin/mise`, `--version`
`2026.12.5 macos-arm64 (2026-12-07)`), the same release this Change declares,
and the host holds `2026.11.14` and `2026.12.2` beside nothing that consumes
them.

## Goals / Non-Goals

**Goals:**

- Every Forge job runs Mise 2026.12.5 and fails before the locked toolchain
  installs if it would run another release.
- The macOS host holds no AIGW-owned Mise copy and no stale release directory.

**Non-Goals:**

- Installing or removing Mise on the workstation or the host's shared Homebrew
  installation; other projects use both.
- Raising the repository Mise floor.
- Changing how Linux jobs or GitHub jobs obtain Mise.

## Decisions

### Verify the shared executable, do not own a copy

The guarantee the specification asks for is that a job runs the declared
release; it does not ask who installed the file. A digest and version check on
`/opt/homebrew/bin/mise` fails the job before any locked tool runs when the
shared installation moves, which is the same fail-closed behavior as a missing
runner-owned file.

Rejected: keep installing AIGW's copy per release. It buys control of the moment
the host changes, and pays for it with a host install, a directory, a removal
condition and a digest pin per release, plus the residue now on the host.

### The digest names Homebrew's build

Homebrew's `mise` is `639553db…`, not the release asset `77e95271…`: Homebrew
builds the formula rather than shipping the upstream binary. The pin therefore
names the Homebrew build, and the version check names the release string.
A Homebrew upgrade changes the digest and fails AIGW's macOS jobs until this pin
moves; that is the accepted cost of not owning a copy.

### The word `mise` runs the verified executable through one symlink

`/opt/homebrew/bin` holds many tools and the runner accounts' PATH does not
include it, so prepending it would change how other tools resolve. The preflight
creates `$TMPDIR/aigw-mise-bin` with one symlink to the verified executable and
prepends that directory, then checks `command -v mise` points at the symlink.

### One version literal stays

`miseVersion` keeps deriving from the image tag, so the image, GitHub's
mise-action installation and the macOS version check move together.

## Risks / Trade-offs

- Another owner upgrades the host's Mise and AIGW's macOS jobs fail until the pin
  moves. The failure is visible in the preflight line and blocks no other
  project; this is the intended fail-closed behavior.
- The pinned digest names a Homebrew build, so a formula revision that rebuilds
  the same release also fails the check until the pin moves.
- `shasum -a 256` on `/opt/homebrew/bin/mise` reads through the symlink, so the
  check names the Cellar file. A Homebrew relink that leaves the file unchanged
  does not fail it.

## Migration Plan

1. Land the declaration and projections; dev and main on both Forges.
2. Once `gitlab/dev` and `gitlab/main` contain the landing and no open merge
   request lacks it, delete `/opt/mise-aigw-cli` on the host. Retries of
   pipelines whose commit predates this Change still verify the old path and
   fail; the same was true of every earlier release move.
3. Read back on the next dev pipeline that each macOS job prints the verified
   shared release.
