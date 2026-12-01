## Context

`auxiliary-model-slots` (released in 0.14.0) wrote the requirement "The previous release keeps every auxiliary
setting as written" and a step of the published-predecessor journey that holds it: the candidate writes Claude
Code's `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` and Hermes's three slots, a configuration without `auxiliary` is
restored, the program rolls back, and the previous release's synchronization must leave the settings as written.
The previous release then was 0.13.1, which knows no auxiliary setting and keeps a record entry that it does not
know.

The full proof does not run that journey; only the candidate acceptance of a release does, against the published
predecessor that it downloads. 0.14.0's acceptance ran it against 0.13.1 and passed. 0.14.1's acceptance, the first
against 0.14.0, failed at the step: Claude Code's settings held no auxiliary variable after 0.14.0's
synchronization. 0.14.0 reads the record entries as its own and, as the configuration declares no auxiliary family,
returns the settings to what they held before. The requirements "Claude Code runs its background work on the
auxiliary model" and "Hermes runs approval, titles and compression on the auxiliary model" (scenario "AIGW withdraws
Hermes") ask that of any release that owns them; `TestASelectionWithoutAnAuxiliaryModelReturnsTheSlots` holds it
for Hermes.

The replaced requirement also said that the previous release reads the records' digests. That sentence's owner is
`client-adapters`'s "A record that the previous release reads keeps its shape", held by
`TestTheOwnershipRecordIsTheSameWithAndWithoutTheSlots`; this Change does not restate it.

## Goals / Non-Goals

Goals: the rollback requirement and the journey state what the previous release does from now on, and the step still
makes the previous release read auxiliary records that the newer program wrote. Non-goals: any product change; a
branch for a predecessor without auxiliary settings.

## Decisions

### D1: Rename and restate the requirement; no branch for an older predecessor

- **Rests on:** the published predecessor of every release from 0.14.1 on is 0.14.0 or later, which owns the
  auxiliary settings; 0.13.1 will not be a predecessor again.
- **Considered:** a journey that reads the predecessor's version and expects either behavior; renaming the
  requirement and restating it.
- **Chosen because:** a branch for 0.13.1 would be compatibility code that no run can reach. The old name states the
  old behavior, so the delta renames the requirement (RENAMED) and restates its body and scenarios (MODIFIED).
- **Applies to:** `auxiliary-models` and the journey's rollback step.

### D2: Keep the step, with a configuration without `auxiliary`

- **Rests on:** an entry's decision in `internal/adapter/owned_settings.go` returns a setting either because its
  value's digest equals the recorded digest of what AIGW wrote, or because it equals the recorded original. When the
  configuration declares no auxiliary model, only the digest makes a value that AIGW wrote the previous release's
  own. Restoring a configuration without `auxiliary` therefore makes the previous release decide by the newer
  program's recorded digests, and a change in how they are computed or stored fails the step.
- **Considered:** removing the step, since the auxiliary settings are no longer newly owned; keeping it.
- **Chosen because:** no other step rolls back over auxiliary records, and it costs one synchronization. The
  journey's files hold neither setting before the candidate writes them, so the step checks a return to absence; the
  return of an original that held a value is left to `TestASelectionWithoutAnAuxiliaryModelReturnsTheSlots`, which
  exercises the same release's code, not the previous release's.
- **Applies to:** `tools/release/published_predecessor_test.go` and `tools/release/auxiliary_rollback_test.go`.

### D3: Compare with what the settings held before; run the step before the release proof

- **Rests on:** the failed run showed the variable absent after 0.14.0's synchronization, and 0.14.0's own
  acceptance showed that its synchronization returns both Claude Code's variable and Hermes's slots when the
  configuration declares no auxiliary family. The journey refuses a predecessor whose version equals the candidate's
  (`predecessorVersion` in `tools/release/lifecycle_test.go`), and this Change's tree still names 0.14.0.
- **Considered:** requiring only that neither client holds AIGW's auxiliary model; comparing both clients' settings
  with a snapshot taken before the candidate writes them, and requiring that the record of owned settings no longer
  holds Claude Code's entry.
- **Chosen because:** the snapshot states the requirement itself, "what they held before", rather than one
  consequence of it, and the record check shows that the previous release finished the return rather than leaving
  an entry for a later run. The step cannot run in this Change's lane, so it runs from the source of the 0.14.1
  release lane, with `accept-native --baseline-tag v0.14.0`, before that lane's release proof; a wrong expectation
  then costs a run, not a candidate.
- **Applies to:** the journey's two assertions after the rollback.

## Risks / Trade-offs

- The proof of this Change compiles the step but does not run it; its first run is in the 0.14.1 release lane
  against 0.14.0, before the candidate is built.
- A journey step that names a predecessor's behavior must hold for the next predecessor too. This one did not, and it
  surfaced only when a release crossed it; its successor names the behavior of a release that owns the settings.
