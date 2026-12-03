## Context

The release gate's changelog parser (`tools/release/identity/changelog.go`) sets two flags while it reads the file:
one for a line that contains `https://keepachangelog.com/en/1.1.0/` and one for `https://semver.org/`. The owner's
shared paradigm of 2026-12-03 names both conventions without a version, as the Data Department work guidelines do.

## Goals / Non-Goals

Goal: this repository's changelog, release gate and specification name Keep a Changelog and Semantic Versioning
without a version of either, so a new edition of a convention needs no change here. Non-goals: a shared introduction
sentence for every repository (ETHOS's to write), any reorganization of the file under 2.0.0's section guidance, and
any change to a command, flag, file format or output of `aigw`.

## Decisions

### D1. The gate matches the unversioned link targets

The parser looks for the Markdown link targets `](https://keepachangelog.com/)` and `](https://semver.org/)`. A
versioned page has a longer target (`/en/1.1.0/`, `/spec/v2.0.0.html`), so it does not match, and the gate's existing
refusal covers it without a second rule. The refusal message names the unversioned links, so a reader learns the fix
from it.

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
