## Context

`typos-cli 1.53.0` checks every authored file through `.config/checks/spelling/policy.toml`. It reads `814a5ba49` as
one identifier and splits it into words, and the two letters after the `5` read to it as a misspelling of `by`. It
already passes a 64-character hash on its own; shorter heads are what it refuses.

Measured on 2026-12-11 in `build/runtime/work/spelling-probe-20261211`, with the repository's own policy and the
binary `mise install --locked` provides:

| Input                                                                            | Current policy                                     | With the rule |
| -------------------------------------------------------------------------------- | -------------------------------------------------- | ------------- |
| `814a5ba49`, `814A5BA49`                                                         | rc 2, two letters read as a misspelling of `by`    | rc 0          |
| `ba5eba5eba5eba5e` (16 characters)                                               | rc 2                                               | rc 0          |
| One digit at each position of runs of 7 to 16 characters, both cases (230 lines) | 30 lines refused                                   | rc 0          |
| A misspelling of `quick`                                                         | rc 2                                               | rc 2          |
| Every string of 7, 8 or 9 letters from `a` to `f` (12,037,248 strings)           | two refused: misspellings of `because`, `embedded` | the same two  |
| The 16-character run above cut to its first six characters                       | rc 2                                               | rc 2          |

## Goals / Non-Goals

**Goals:** the gate accepts a hexadecimal head wherever evidence names one, and still refuses every misspelling
written as a word that it refuses today.

**Non-Goals:** a word whitelist, a change to the file set, or any change beyond the one rule and its test.

## Decisions

1. **The rule lives in the policy file and matches the identifier.** `[default] extend-ignore-identifiers-re` is the
   tool's own extension point for an identifier that is not prose. The alternative, accepting the two-letter word
   under `[default.extend-words]`, would accept it everywhere, including as a real typo, and would have to be repeated
   for every word a hash happens to contain.
2. **Seven characters or more, with at least one digit, in either case.** `{7,}` is Git's default short-hash length,
   so no abbreviated head is shorter, and the open upper bound covers the 16- and 40-character forms the evidence
   also quotes. `(?i)` matters because a head can be written in upper case. The digit is what separates a hash from
   a word: the enumeration above found that typos knows exactly two misspellings of 7 to 9 letters made only of `a`
   to `f`, and one of them, `embedded` without its `m`, is a typo a person can make. A rule without the digit would
   let both through.
3. **Seven entries instead of one pattern.** The regex engine has no lookahead, so "at least one digit" is written as
   the digit's position: one entry for each of the first six positions, with enough characters after it to reach
   seven, and one for a digit after the sixth. Each entry is read alone, and together they accept exactly the runs
   of seven or more hexadecimal characters that hold a digit.
4. **The cost, stated plainly.** A head with no digit is still refused; for a random head that is (6/16)^7 ≈ 0.10% of
   7-character heads and (6/16)^9 ≈ 0.015% of the 9-character heads this repository's evidence uses, and the writer
   then quotes a longer head. A misspelling glued to a digit inside one run is no longer refused. Six-character runs
   are not covered.
5. **The test pins behaviour, not the rule's text.** `TestSpellingIgnoresHexIdentifiers` builds a temporary
   repository, copies the real policy and glossary, and runs `checkSpelling` with `systemRunner`: lower- and
   upper-case heads pass, and the `embedded` misspelling alone or a misspelling beside the heads fails. It fails when
   the rule is removed from the policy it copies (measured on 2026-12-11), whatever the rule's text becomes. It builds
   each misspelling from bytes, as the existing spelling test does, so the gate does not refuse the test itself.
6. **No changelog entry.** The change reaches no released program.

## Risks / Trade-offs

- Strings of ten or more letters from `a` to `f` were not enumerated (6^10 is about 60 million); the rule does not
  match them, so they are checked as today.
- A future typos release could change identifier splitting or its built-in hash handling; the test is what notices.

## Migration Plan

Nothing to migrate: the policy is read by the gate on every run, and no installed program carries it.
