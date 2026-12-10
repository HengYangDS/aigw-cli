## Context

ETHOS 0.2.0-beta.14, the release `ethos/runtime/CURRENT` selects, declares in its repository paradigm the paragraph
that every governed agent entry opens with, and names `AGENTS.md` as its carrier. The paradigm report reads the
entry's opening, the text between a leading title and the first section, with whitespace collapsed, and names the
obligation `agents-entry` when the paragraph is not in it. On 2026-12-10 the report on `dev` (`8a51b1ea8`) named it.
The obligation is advisory: it does not stop a proof, so earlier proofs passed with it open.

## Goals / Non-Goals

**Goals:**

- `AGENTS.md` carries the declared paragraph where the paradigm reads it.
- No sentence of `AGENTS.md` restates what the paragraph says.

**Non-Goals:**

- Changing the rest of `AGENTS.md`: its boundary, authority order and verification sections stay as they are.
- Adding a repository check for the paragraph: ETHOS's paradigm report owns that obligation.

## Decisions

1. **The paragraph goes first after the title, verbatim.** The paradigm says a repository prepends it and keeps its
   own heading and sections. Its words are copied unchanged and wrapped to the file's 80-column width; the report
   collapses whitespace, so the wrap does not change what it reads.
2. **"Governance entry" keeps only what is AIGW's own.** The paragraph now says to run `ethos status --json`,
   follow the guidance it reports and obtain a passing `ethos lane prewrite`. The section drops its own wording of
   those three rules and keeps which installation is the installed product, the quality policies in
   `.config/checks/`, and where local Skills and runtime assets live. Its former mention of the editor root goes
   with the prewrite sentence: the guidance ETHOS reports states the prewrite's exact inputs.

## Risks / Trade-offs

- A later ETHOS release may change the declared words. The report then names the obligation again, and a new
  Change copies the new words; nothing in this repository repeats them, so there is one place to change.
