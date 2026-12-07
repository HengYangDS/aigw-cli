Every command here is light.

## 1. The preamble

- [x] 1.1 In `CHANGELOG.md`, replace "This chronicle follows … and …" with the sentence ETHOS
      declares, keeping the opening sentence, the three rules after it and the links (design
      decisions 1 and 2). Done when the ETHOS 0.2.0-beta.14 checker
      `ethos.repository.release.changelog.preamble_errors` reads this file without an error.
- [x] 1.2 Confirm no released entry changed: the diff shows changes above the first entry heading
      only (design decision 3).

## 2. Check

- [x] 2.1 Run the repository's check `mise run check` on the lane's head, under a host ticket when
      it keeps more than two cores busy, and record the result here. Done when it passes.
      (2026-12-08: `mise run check` passed — every step exit 0, statement coverage 95.74% against
      the declared 95.00% floor.)
