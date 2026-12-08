## Context

See `proposal.md` - Why. The windows are not a product change: they are the data the shipped file carries, and both
`aigw check` and the team file's consumers read them. The values and their sources stay as the record of
`docs/research/provider-model-qualification.md` wrote them, which read each vendor's page on 2026-11-22 and again on
2026-12-04 for DaisyRose-27B.

## Goals / Non-Goals

### Goals

- The generated file declares the same nine windows over the same seven families that 0.17.0 shipped.
- A declaration that would lose a window, or that names a window without its source, fails the build.

### Non-Goals

- Reading windows from a provider catalog: the vendors document them and the catalogs mostly do not.
- Changing the qualification record; it already records the window of the definition it projects.

## Decisions

- **The window lives on the family, with its source.** The specification puts it there, the models of one family share
  the vendor's window, and `shipped-team-file` already holds that they declare the same window or none.
- **A window at or above the default is refused.** It would be indistinguishable from no declaration in the file and
  would put a vendor's rounded figure above the documented number.
- **A source is required with a window, and only with a window.** The source is what the next refresh checks against;
  the sentence that lost these values is the one that had no place to record it.

## Risks / Trade-offs

- [A vendor changes a window] → The source names the page, and the next observation or review corrects the number.
- [A family gains a provider] → Every model of the family carries the same window, which is what the file's own rule
  requires.
