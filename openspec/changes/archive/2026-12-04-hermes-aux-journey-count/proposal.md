## Why

The source journey against `v0.14.1`, run on 2026-12-04 at 12:21 from the lane's source (71a7338f), failed in
`TestNativeClientJourney/hermes-auxiliary-model` with four requests on the auxiliary model for three slots, although
the check it ran passed: it proved `auxiliary.approval`, `auxiliary.title_generation` and
`auxiliary.compression`, and the fixture answered. The step required exactly one auxiliary request per slot.

Hermes also titles a session through the same slot: `agent/turn_context.py:268` calls
`agent/title_generator.py`'s `generate_title`, which sends one `task="title_generation"` request
(`title_generator.py:650`) for the chat turn that the check itself makes. That request is Hermes's own, not the
check's, and its completion races the check, so the count is 3 or 4 by timing.

## What Changes

- `tools/release/clients_hermes_auxiliary_test.go` requires at least one request per slot that AIGW wrote instead of
  exactly one, and records why Hermes may send more.

Out of scope: the product. The check behaves as the Change `hermes-aux-verification` designed; only the journey's
expectation was wrong. This Change changes no shipped code, so it declares `skip_specs: true` and records no
changelog entry.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

One journey test under the `client_acceptance` build tag. Nothing ships.
