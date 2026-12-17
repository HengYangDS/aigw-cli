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
- [x] 1.3 `probeFailure`'s `ModelUnresolved` branch in `internal/cli/check/ladder.go` uses
  `platform.AIGWCommand("model", "show", r.model)` and falls back to `aigw model show <provider/model>`.
  Done: a model whose name contains `$` yields no `next_action` and the placeholder in `next_detail`.
- [x] 1.4 `resolveNamed` in `internal/cli/check/model.go`, `aigw model edit`'s continuation and
  `keepSelectedProtocols` fix, `aigw model add`'s continuation and `askProtocol` in
  `internal/cli/use/resolve.go` use `platform.AIGWCommand` with the `<provider/model>` placeholder, and
  keep the flags after the model. Done: a model ID containing `$` yields the placeholder in each path's
  `next_detail` or fix.

## 2. Gate

- [x] 2.1 `terminal.NextSteps` admits a command only when `aigw` is followed by words that
  `platform.PlainWord` accepts (a flag's leading hyphens aside), separated by single spaces. Done: a
  table test finds every refused character, including `$`, `[`, `{`, `!`, `?`, `#`, a tilde after `=` and
  a newline, in `next_detail` with no `next_action`, and keeps `= : @ + % ~ -` runnable.

## 3. Spec

- [x] 3.1 The `command-output` delta adds the requirement and its scenarios. Done:
  `openspec validate --strict` passes for the Change.

## 4. Gates

- [x] 4.1 `mise run check` passes for the lane head. Done: `check` at dd4fe8a64, statement coverage 95.32%
  (22828/23948), above the 95.00% floor; the commit after it changes this Change's own tasks alone.

## 5. Review

- [x] 5.1 An independent reviewer that did not write the change reads the whole range before the archive.
  Done: `ocr` (provider `ucloud-gpt`, model `gpt-6.3-astra`) reviewed `03667c633..dd4fe8a64` with no comments,
  and a fresh agent reader's findings — a model-bearing next step in `model edit`, `model add`, `check model`
  and `use resolve` that bypassed the plain-word builder — are answered in commit dd4fe8a64.
