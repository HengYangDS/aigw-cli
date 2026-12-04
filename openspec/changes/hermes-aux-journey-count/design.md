## Context

`runHermesAuxiliaryModel` in `tools/release/clients_hermes_auxiliary_test.go` runs `aigw check hermes --depth
client` against the installed Hermes that CI pins, and the fixture answers the auxiliary model's requests with the
verification marker and records them. It asserted `len(served) == len(want)`.

## Goals / Non-Goals

**Goals:**

- The step fails when the check does not prove every slot that AIGW wrote through the auxiliary route.

**Non-Goals:**

- Counting Hermes's own auxiliary traffic. It is not the check's, and it is not deterministic.

## Decisions

### At least one request per slot, not exactly one

- **Rests on:** the failing run's log — three slots proved, four auxiliary-model requests — and Hermes's own code:
  the chat turn of the check triggers `maybe_auto_title` (`agent/turn_context.py:268`), which sends one
  `title_generation` request (`agent/title_generator.py:650`, `task="title_generation"`) through the same slot that
  AIGW wrote, in a background thread whose completion races the check.
- **Considered:** exactly one request per slot; at least one request per slot; ignoring the request count and
  relying on the check's printed scope alone.
- **Chosen because:** an exact count fails on Hermes's legitimate title request, as it did on 2026-12-04; dropping
  the count would pass if a probe never left the process, which is what the request record is for. A lower bound of
  one per slot fails on the case this Change exists for — a slot proved without a request — and passes otherwise.
- **Applies to:** `tools/release/clients_hermes_auxiliary_test.go`.

## Risks / Trade-offs

- A check that sends two requests for one slot and none for another still passes when the scope names every slot.
  The scope line is printed by the check only after it proves each slot, and the journey logs the requests, so the
  next review can see it.
