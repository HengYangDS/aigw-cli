## Context

The release gate's changelog parser (`tools/release/identity/changelog.go`) set two flags while it read the file: one
for a line that contains `https://keepachangelog.com/en/1.1.0/` and one for `https://semver.org/`. The owner's shared
paradigm of 2026-12-03 names both conventions without a version, as the Data Department work guidelines do.

## Goals / Non-Goals

Goal: this repository's changelog, release gate and specification name Keep a Changelog and Semantic Versioning
without a version of either, so a new edition of a convention needs no change here. Non-goals: a shared introduction
sentence for every repository (ETHOS's to write), any reorganization of the file under 2.0.0's section guidance, and
any change to a command, flag, file format or output of `aigw`.

## Decisions

### D1. The gate reads the introduction by target URL and refuses a versioned page

The rule applies to the introduction alone, the text above the first release section. A link counts when its target
URL appears in that text, so a titled inline link and a bare URL read the same as the bracketed form. Two rules then
decide: both `https://keepachangelog.com/` and `https://semver.org/` must appear, and no versioned page of either may
appear, matched as an edition segment in any language path (`keepachangelog.com/en/1.1.0/`,
`keepachangelog.com/zh-CN/2.0.0/`) or as a specification page (`semver.org/spec/v2.0.0.html`). The second rule is not
covered by the first: a statement that links both unversioned pages and also cites a pinned edition satisfies the
first and would pass alone. The refusal names the versioned page it found, so the fix is visible from the error.

The rule lives in `ValidateChangelog`, not in the shared `parseChangelog`: the construction path's release-epoch
lookup (`LookupReleaseEpoch`, used by `release build`) parses the file too, and a checkout of an older release, whose
preamble pinned 1.1.0, must still answer its epoch. The specification asks the release gate to fail before
construction or publication, not the epoch lookup.

Alternative rejected: accept either form. It would leave every repository free to pin again, which is what the
paradigm removes.

### D2. Fixtures keep their own text

The seven fixtures write a whole valid changelog as test input. Each changes its two links; no shared constant is
introduced for them, because the gate's accepted form is fixed by D1 and a fixture that drifts from it fails at once.

## Risks / Trade-offs

- The unversioned link makes the file say less about which edition it follows. The trade is deliberate: the owner's
  paradigm of 2026-12-03 asks for it, and a pinned edition goes stale in every repository at once.
- A repository that later needs a specific edition can state it in prose; the gate still passes, because it judges
  the links only.
