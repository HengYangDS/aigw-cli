# Tasks

## 1. Claude Code settings

- [ ] 1.1 `settingsChange.apply` resolves `change.path` with `platform.CanonicalPath` before its guarded write and
  returns a refusal unchanged. Done when the settings tests pass with a link at that path.

## 2. Claude Desktop

- [ ] 2.1 `Plan.Apply` resolves `change.path` before `WriteFileAtomicIfUnchanged`, the same way. Done when the
  desktop tests pass with a link at that path.

## 3. Configuration and its backup

- [ ] 3.1 `Store.Commit` resolves the configuration path before `writeConfigurationFileIfUnchanged`, which then
  covers `aigw.toml` and its `.bak`. Done when the store tests pass with a link at the configuration path.

## 4. Spec

- [ ] 4.1 The `file-writes` capability states the rule and its scenarios. Done when `openspec validate` passes for
  the Change.

## 5. Gates

- [ ] 5.1 The repository's checks pass on the Change's tree (`mise run check` under a host-admission ticket). Done
  when it reports no gaps.
- [ ] 5.2 An independent review of the whole Change answers its findings in code or in this design. Done when the
  review's findings are each answered.
