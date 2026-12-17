# Setup spends no inference quota, rolls back its Token, and uninstalls the link it reports

## Why

The audit of 2026-12-16 found three defects that are still present at dev `f48ca092f`.

- Guided `aigw setup` calls the `check` command's `RunE` directly, without parsing its flags. `opts.depth` stays empty,
  and `parseDepth` reads an empty depth as `model`, so every guided setup sends one inference request that may spend
  provider quota, and the person is not told. Setup's test registered a fake `check` without flags, so it could not
  observe the depth used.
- `stopWithoutClient` stores the Token of an added provider through `secret.Replace` and discards the undo function
  that the call returns. When the configuration commit then fails, the Token stays in the store while setup's
  transaction had written no client file that could read it. `aigw provider add` keeps its undo and restores the store
  on a failed save.
- `aigw self uninstall` decides `program_found` for its result with `os.Stat`, which follows a symbolic link, while
  its preview derives it from `program.PlanUninstall`, which uses `os.Lstat`. With a dangling symbolic link at
  `--path`, the preview reports the program found, and the run removes the link and reports `program_found: false`.

## What Changes

- Guided setup checks the configured client at the `endpoint` depth: one authenticated request without a model, so it
  spends no inference quota. An endpoint-depth pass of `aigw check` now names `aigw check <client>` as the deeper
  check and next step, the model depth that may use quota, as a skipped endpoint already does. Setup's saved message
  says the check proves the endpoint without an inference request, instead of saying that it tells whether the client
  works.
- When the provider commit in `stopWithoutClient` fails, setup removes the Token that it had stored, as `aigw provider
  add` does on a failed save, adds to the failure that nothing was saved and the Token was deleted again, and reports
  a failed undo.
- `aigw self uninstall` decides `program_found` and the removable files from one `program.PlanUninstall` call, for
  both the preview and the run. A dangling symbolic link at the program path is reported found and removed in both.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `progressive-team-onboarding`: "Guided setup reaches a working state and can run again" has setup check the client
  at the endpoint depth and spend no inference quota.
- `cli-readiness`: "Check climbs one ladder of evidence" names the model-depth check as the next step after an
  endpoint-depth pass.
- `program-lifecycle`: "Program commands preview their effect" counts a dangling symbolic link at the program path as
  the program file in the preview and in the run, and states that `program_found` reports it.

## Impact

- Code: `internal/cli/setup/guided.go` (`check`, `renderSaved`, `stopWithoutClient`), `internal/cli/check/ladder.go`
  (the healthy endpoint depth), and `internal/cli/self/uninstall.go` (`RunE`, `previewUninstall`).
- Tests beside each of them, and the script fixtures `cmd/aigw/testdata/script/check.txtar` and `setup.txtar`.
- No configuration format, client file format, dependency or credential store changes. A person who runs
  `aigw check --depth endpoint` now sees the model-depth check as its next step.
