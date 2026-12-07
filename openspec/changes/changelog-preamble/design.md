# Design

## Context

ETHOS declares one changelog preamble sentence in its repository paradigm and reports
`changelog-preamble` when a governed changelog's opening does not carry it. The check compares the
declared sentence as words, so a paraphrase in the repository's own voice does not satisfy it. The
obligation reports and does not block: the accepted requirement in `repository-paradigm` keeps a
changelog report-only, so rewording one is the repository's own act. See `proposal.md` for why.

## Goals / Non-Goals

**Goals:**

- The preamble carries the sentence ETHOS declares, so the report names no `changelog-preamble` gap.
- The repository's own statements about headings, tags, the publication peer and publication proof
  stay in the preamble.
- The links stay unversioned.

**Non-Goals:**

- Changing the format version the repository follows. The paradigm owns it.
- Changing any entry, the CLI, its tests or its CI.
- Touching any other governed repository's preamble.

## Decisions

### 1. Put the declared sentence in place of the paraphrase

"All notable, user-relevant changes are recorded here." stays. "This chronicle follows [Keep a
Changelog](…) and [Semantic Versioning](…)." becomes the declared sentence. The three sentences that
follow — the pending-release rule, the tags rule and the publication-proof rule — stay as they are.

Alternative considered: keep the paraphrase and add the declared sentence after it. Rejected: two
sentences stating the same convention, one of them versionless and in another voice, read as a
repetition and leave a reader wondering which one binds.

### 2. Keep the links where they are

The preamble already links the unversioned sites. Replacing the sentence keeps those addresses, so
no link definition or inline target changes.

### 3. Leave released entries as written

`preamble_errors` reads the opening alone. `[0.17.0]` and the older entries are history and stay as
written.

## Risks / Trade-offs

- A wrong word in the sentence keeps the gap → the paradigm repair names the sentence ETHOS
  declares, so the next edit copies it from there.
- The repository loses the word "chronicle" from the convention sentence → it keeps it in "All
  notable, user-relevant changes are recorded here.", and the rest of the paragraph is unchanged.

## Migration Plan

One commit changes `CHANGELOG.md`. No step reads the version from the preamble at build time, so no
rollback beyond `git revert` is needed.

## Open Questions

None.
