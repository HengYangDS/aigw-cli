## Context

See `proposal.md` - Why. `VERSION` and the first versioned heading of `CHANGELOG.md` are the release's single source:
`go run ./tools/release validate-changelog` and `validate-version-tag` read them, and the tag, the portable matrix and
the Homebrew cask take their version from them. The version is chosen by the code the release carries, not by the
size of its changelog text.

## Goals / Non-Goals

### Goals

- One heading names the release, its UTC day and the entries of the two Changes it delivers, and `VERSION` equals it.

### Non-Goals

- Any product behavior, test or specification; they are in the archived Changes.
- The tag, its publication and the installed upgrade; they follow this archive and are not checkboxes here.

## Decisions

- **0.17.0, a minor release.** `aigw check`'s JSON document moves to `schema_version` 8, a change of a command-output
  contract, and the check's verdict changes for diagnostics AIGW does not own. The repository has released a schema
  move as a minor before (0.12.0 for `aigw.toml` version 9, 0.16.0 for the balance document's version 3).
  - _Why not 0.16.1_: a patch would carry a document-version move and a verdict change under a heading that promises
    neither.
- **Both Changes under one heading.** They are archived together and nothing separates their delivery.

## Risks / Trade-offs

- [A reader takes the minor number for a new feature] → The entry says `**Breaking:**` where the document and the
  verdict change, as 0.12.0 and 0.16.0 do.
- [The UTC day differs from the local day] → The heading carries the UTC day the preparation runs; the release notes
  of both peers take the same value.
