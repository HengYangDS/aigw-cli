# Tasks

## 1. Builders

- [x] 1.1 `selectionFix` in `internal/cli/check/local.go` renders `aigw use <client> <provider/model>`
  through `platform.AIGWCommand` and returns `aigw use <client> <provider/model>` with the placeholder when
  a word would need quoting. Done: a recommended model whose ID contains `$` yields no `next_action` and a
  `next_detail` with the placeholder.
- [x] 1.2 `unresolvedClientStatus` in `internal/app/status.go` and `NextActionAfterProviderConnection` in
  `internal/app/activation/activation.go` use `platform.AIGWCommand`, with `--protocol` included for a
  multi-protocol model and the placeholder fallback. Done: the same `$` case yields no `next_action` in
  both paths.
- [x] 1.3 `fixFor`'s `ModelUnresolved` branch in `internal/cli/check/ladder.go` uses
  `platform.AIGWCommand("model", "show", r.model)` and falls back to `aigw model show <provider/model>`.
  Done: a model whose name contains `$` yields no `next_action` and the placeholder in `next_detail`.

## 2. Gate

- [x] 2.1 `terminal.NextSteps` refuses a command string that contains a character a shell would interpret
  outside a plain word: `$ & | ( ) * ' " \`, newline or tab. Done: a table test finds
  `aigw use claude team/foo$(id)` and a string with a newline in `next_detail` with no `next_action`.

## 3. Spec

- [x] 3.1 The `command-output` delta adds the requirement and its scenarios. Done:
  `openspec validate --strict` passes for the Change.

## 4. Gates

- [x] 4.1 `mise run check` passes for the lane head. Done: `check` at 85ac13b2a, statement coverage 95.31%
  (22806/23928), above the 95.00% floor; the commit after it changes this Change's own files alone.

## 5. Review

- [ ] 5.1 An independent reviewer that did not write the change reads the whole range before the archive.
