## Context

`auxiliary-model-slots` (released in 0.14.0) wrote the requirement "The previous release keeps every auxiliary
setting as written" and a step of the published-predecessor journey that holds it: the candidate writes Claude
Code's `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` and Hermes's three slots, a configuration without `auxiliary` is
restored, the program rolls back, and the previous release's synchronization must leave the settings as written.
The previous release then was 0.13.1, which knows no auxiliary setting and keeps a record entry that it does not
know.

The full proof does not run that journey; only the candidate acceptance of a release does, against the published
predecessor that it downloads. 0.14.0's acceptance ran it against 0.13.1 and passed. 0.14.1's acceptance, the first
against 0.14.0, failed at the step (2026-12-01 20:05 CST): Claude Code's settings held no auxiliary variable after
0.14.0's synchronization. 0.14.0 reads the record entries as its own and, as the configuration declares no auxiliary
family, returns the settings to what they held before, which the requirement "Claude Code runs its background work
on the auxiliary model" asks of any release that owns them.

## Goals / Non-Goals

Goals: the rollback requirement and the journey state what the previous release does from now on, and the step still
checks the records across versions. Non-goals: any product change; a branch for a predecessor without auxiliary
settings.

## Decisions

### D1: Replace the requirement; no branch for an older predecessor

- **Rests on:** the published predecessor of every release from 0.14.1 on is 0.14.0 or later, which owns the
  auxiliary settings; 0.13.1 will not be a predecessor again.
- **Considered:** a journey that reads the predecessor's version and expects either behavior; replacing the
  requirement and the expectation.
- **Chosen because:** a branch for 0.13.1 would be compatibility code that no run can reach. The requirement is
  renamed because its name states the old behavior; OpenSpec renames a requirement by removing it and adding the
  successor.
- **Applies to:** `auxiliary-models` and the journey's rollback step.

### D2: Keep the step; it still crosses versions

- **Rests on:** the step makes the previous release read records that the newer program wrote. A newer program
  that changed the form of an auxiliary entry would leave the previous release unable to return the settings, and
  the step would fail.
- **Considered:** removing the step, since the auxiliary settings are no longer newly owned; keeping it.
- **Chosen because:** the general requirement "A record that the previous release reads keeps its shape" asks for a
  rollback with every newly owned setting written, but says nothing of settings both releases own; this step is the
  only one that rolls back over auxiliary records. It costs one synchronization.
- **Applies to:** `tools/release/published_predecessor_test.go`.

### D3: Assert only what was observed

- **Rests on:** the failed run showed the variable absent after 0.14.0's synchronization. 0.14.0's own acceptance
  showed that its synchronization returns both Claude Code's variable and Hermes's slots when the configuration
  declares no auxiliary family (`requireNoAuxiliarySettings` after its update).
- **Chosen because:** the step can run only in a release's candidate acceptance, so a wrong expectation costs a
  candidate. The journey requires that neither client holds AIGW's auxiliary model, as its other steps already do,
  and makes no new claim about the records' entries.
- **Applies to:** the journey's two assertions after the rollback.

## Risks / Trade-offs

- The changed step is exercised only by the next release's candidate acceptance against 0.14.0; the proof of this
  Change compiles it and runs the journeys that do not need a published predecessor.
- A journey step that names a predecessor's behavior must hold for the next predecessor too. This one did not, and
  it surfaced only when a release crossed it; its successor names the behavior of a release that owns the settings.
