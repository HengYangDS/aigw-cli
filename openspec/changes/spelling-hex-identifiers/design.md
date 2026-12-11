## Context

`typos-cli 1.53.0` checks every authored file through `.config/checks/spelling/policy.toml`. It reads `814a5ba49` as
one identifier and splits it into words, and the two letters after the `5` read to it as a misspelling of `by`. A
hexadecimal run of 32 characters or more already passes on its own; a run of 31 is refused the same way.

Measured on 2026-12-11 with the repository's own policy and the binary `mise install --locked` provides:

| Input                                                                                     | Current policy                                     | With the rule |
| ----------------------------------------------------------------------------------------- | -------------------------------------------------- | ------------- |
| `814a5ba49`, `814A5BA49`                                                                  | rc 2, two letters read as a misspelling of `by`    | rc 0          |
| The same head repeated to 31, then 32, 40 and 64 characters                               | rc 2 at 31; rc 0 from 32                           | rc 0          |
| Seven runs around the `embedded` misspelling, the only digit at each position from 0 to 6 | rc 2 for each                                      | rc 0 for each |
| A misspelling of `quick`                                                                  | rc 2                                               | rc 2          |
| Every string of 7, 8 or 9 letters from `a` to `f` (12,037,248 strings)                    | two refused: misspellings of `because`, `embedded` | the same two  |
| A six-character run holding a digit                                                       | rc 2                                               | rc 2          |

## Goals / Non-Goals

**Goals:** the gate accepts a hexadecimal head that stands as an identifier of its own, and still refuses every
misspelling written as a word that it refuses today.

**Non-Goals:** a word whitelist, a change to the file set, or any change beyond the one rule and its test.

## Decisions

1. **The rule lives in the policy file and matches the identifier.** `[default] extend-ignore-identifiers-re` is the
   tool's own extension point for an identifier that is not prose. The alternative, accepting the two-letter word
   under `[default.extend-words]`, would accept it everywhere, including as a real typo, and would have to be repeated
   for every word a hash happens to contain.
2. **Seven characters or more, with at least one digit, in either case.** Seven is Git's default abbreviation length;
   `core.abbrev` or `--short` can ask for fewer, and such a head is still checked as words. Runs of 32 or more already
   pass, so the open upper bound changes nothing there. `(?i)` matters because a head can be written in upper case.
   The digit is what separates a hash from a word: the enumeration above found that typos knows exactly two
   misspellings of 7 to 9 letters made only of `a` to `f`, and one of them, `embedded` without its `m`, is a typo a
   person can make. A rule without the digit would let both through.
3. **Seven entries, one per position of the digit.** The regex engine has no lookahead, so "at least one digit" is
   written as the digit's position: one entry for each of the first six positions, with enough characters after it to
   reach seven, and one for a digit after the sixth. Together they accept exactly the runs of seven or more
   hexadecimal characters that hold a digit. One entry joining the same seven alternatives would accept the same set;
   seven lines read more easily. The single entry `^(?i)[0-9a-f]*[0-9][0-9a-f]*$` is shorter but also passes runs
   under seven characters, so a short misspelling glued to a digit would no longer be refused.
4. **The cost, stated plainly.** A head with no digit is checked as words, as today, and is refused only when a piece
   of it is a misspelling typos knows: 2 of the 279,936 seven-letter strings of `a` to `f`, and none of the eight- or
   nine-letter ones. A misspelling glued to a digit inside one run of seven or more is no longer refused.
   Six-character runs are not covered.
5. **The test pins behaviour, not the rule's text.** `TestSpellingIgnoresHexIdentifiers` builds a temporary
   repository, copies the real policy and glossary, and runs `checkSpelling` with `systemRunner`. Lower- and
   upper-case heads pass, and so do seven runs that put their only digit at each position from 0 to 6 around the
   `embedded` misspelling; the misspelling alone, or another beside the heads, fails. Removing any one entry from
   the policy makes the test fail (measured on 2026-12-11 by removing each in turn), whatever the rule's text
   becomes. It builds each misspelling from bytes, as the existing spelling test does, so the gate does not refuse
   the test itself.
6. **No changelog entry.** The change reaches no released program.

## Risks / Trade-offs

- A head joined to other letters is one identifier and is still checked as words: the `git describe` form
  `v0.18.2-3-g` followed by the head, or a head joined by an underscore. Neither form appears in the repository
  today.
- Strings of ten or more letters from `a` to `f` were not enumerated (6^10 is about 60 million); the rule does not
  match them, so they are checked as today.
- A future typos release could change identifier splitting or its built-in hash handling; the test is what notices.

## Migration Plan

Nothing to migrate: the policy is read by the gate on every run, and no installed program carries it.
