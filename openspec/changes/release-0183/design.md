## Context

Eighteen Changes are archived on `dev` after `v0.18.2` (`fc9b47092`, tagged 2026-12-10). Their entries under
Unreleased already state what each changed; the ones that touch the shipped program rather than tooling are the team
file and `derived-values-one-owner`.

- `team-refresh-2026-12-15`, archived as `b63db637`: the shipped team file moves GPT-6.2 Astra to GPT-6.3 Astra on
  DMXAPI, UCloud and AIHubMix (Suhe.AI keeps GPT-6.2 Astra until its catalog lists the successor) and DeepSeek V4.1
  Flash 1017 to 1214 on UCloud and AIHubMix (DMXAPI keeps 1017). Every new route passed Codex and Hermes
  qualification.
- `derived-values-one-owner`, archived as `ed52a6d0f`: three derived values gained one owner each. The one with
  user-visible effect is the auxiliary model: it was picked by the order of the model arrays, which DR-0012 declares
  to be display order, so reordering models changed which model did a client's background work. The Change recorded
  no changelog entry.
- The remaining Changes move supply rows, CI tooling, the ETHOS declaration, documentation layout and gates; their
  Unreleased entries each say whether the released program changes.

## Goals / Non-Goals

**Goals:**

- `VERSION` and the changelog name 0.18.3 for the UTC day of the preparation.
- The entries under Unreleased move into that section unchanged in meaning.
- The auxiliary-model rule reaches the release notes, which the landed Change left out.

**Non-Goals:**

- Any product, test or specification change.
- Rewriting an Unreleased entry's meaning; only its heading moves.
- Closing a supply item that the 24-hour release age still holds; those wait for a later Change.

## Decisions

1. **The missing auxiliary entry is added here rather than in a separate Change.** The record belongs to the release
   that carries the behavior, and a Change that only rewrites history would add a lane for one sentence.
2. **The entry states the rule and the failure it removes, not the refactor.** A person reads the release notes to
   know what differs for them; `Runtime.Equal` and `Provider.ID` changed no output, and the specification holds the
   mechanics.
3. **The date is the UTC day of the preparation**, which the release tooling requires and refuses if it lies after the
   current UTC day.

## Risks / Trade-offs

- The auxiliary rule changes which model serves a selection whose auxiliary family lists variants; a person who
  relied on the previous order-dependent choice sees a different model. The entry names the rule so that difference is
  expected rather than surprising.
- Release mechanics the tooling gates: the first published heading must equal `VERSION`, versions run in strict
  descending order, and the tag must name this Change's archive commit.

## Migration Plan

1. Land this Change on `dev`.
2. The release step publishes `main`, signs `v0.18.3` and builds the bundle; the release chain notarizes, publishes
   the GitHub Release, moves the tap and cuts over.
