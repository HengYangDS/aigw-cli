# Design: artifact values read from their source

## Context

See `proposal.md` — Why. The current `openspec/config.yaml` carries `rules` keyed by artifact id (proposal, specs,
design, tasks). The installed OpenSpec 2.4.1 also accepts an `operations` block with `apply` and `archive`, each an
array of `guidance` strings (read in the installed package on 2026-12-15 20:05 CST: `dist/core/project-config.js`,
`OPERATION_IDS = ['apply', 'archive']`). `openspec instructions apply --change <id>` loads the `apply` guidance into
its output (`dist/commands/workflow/instructions.js`); `openspec instructions --help` lists `apply` and `archive` as
artifacts. ETHOS's lane driver runs no `openspec instructions` command of its own (grep of `ethos-lane` at
2026-12-15 20:06 CST found none); agents reach the guidance through the `next` line that `new-change` prints.

## Goals / Non-Goals

- Goal: the rule reaches the writer at the moment values are written, and has one home.
- Non-goal: a mechanical gate that detects a plausible wrong value; no general check can tell a wrong count from a
  right one. The review step remains the enforcement point, and its brief belongs to the notes repository — a
  separate Change there, not this one.

## Decisions

1. **The rule lives in `operations.apply.guidance`, not in each artifact's `rules`.** One policy, one home: the four
   `rules` lists would each carry a copy, and the first three would still miss values written into tests and
   configuration files. Alternative: a rule under `rules.proposal` — rejected, it fires when the proposal is written,
   not when the test literals and the metadata are.
2. **No `operations.archive.guidance` item.** The lane's archive step reads no operations guidance (measured above),
   so an archive rule would be policy nothing reads. The self-read requirement therefore sits inside the apply rule
   and names the moment it must have run: before a reviewer is invited.
3. **The rule names four surfaces — artifact, test, configuration file, report.** The 2026-12-15 instances landed on
   all four: test literals, `.openspec.yaml`, statements about the release route, and a claim to the owner.
4. **`skip_specs: true`.** The config is policy for how artifacts are written, not product behavior; the proposal
   states it, as `rules.proposal` requires of a Change that skips specs.

## Risks / Trade-offs

- [Advisory text can be skipped like any instruction] → it is injected at the moment the current failures happened,
  and the review step, owned elsewhere, still refuses an unread claim when a reviewer asks for its source.
- [The rule can drift from the review brief] → the apply text states the rule; the brief states when a reviewer is
  invited, and names the rule instead of restating its wording.

## Migration Plan

None. The file is read at the next instructions call; rollback is removing the `operations` block.

## Open Questions

None.
