## Context

See `proposal.md` - Why. `VERSION` and the first versioned heading of `CHANGELOG.md` are the release's single source:
`go run ./tools/release validate-changelog` and `validate-version-tag` read them, and the tag, the portable matrix and
the Homebrew cask take their version from them. The version is chosen by what the release delivers, not by the size of
its changelog text.

## Goals / Non-Goals

### Goals

- One heading names the release, its UTC day and the entry of the Change it delivers, and `VERSION` equals it.

### Non-Goals

- Any product behavior, test or specification; they are in the archived Change.
- The tag, its publication and the installed upgrade; they follow this archive and are not checkboxes here.

## Decisions

- **0.18.0, a minor release.** The shipped team file's model set changes, so what `aigw setup --from` applies changes,
  and the source artifact gains `tools/team` with its two manifests. No product code changes.
  - _Why not 0.17.1_: a patch would carry a changed shipped data contract under a heading that promises no user-visible
    change. 0.15.1 was a patch because a model refresh changed entries, not which entries can exist.
- **`changelog-preamble` gets no entry.** It changes this file's own preamble, not the product or the data users
  receive; the heading records the Change that reaches users.

## Risks / Trade-offs

- [A reader takes the minor number for new features] → The entry says `**Breaking (repository only):**` and states that
  the command tree, the team file's schema and `aigw setup --from` are unchanged.
- [The UTC day differs from the local day] → The heading carries the UTC day the preparation runs; the release notes
  of both peers take the same value.
