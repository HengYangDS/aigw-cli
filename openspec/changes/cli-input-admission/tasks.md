# Tasks

## 1. Flags and inputs

- [x] 1.1 One pair of helpers reads a given text flag and counts an action flag only when it is true; `check`,
      `client edit`, `model edit` and `provider edit` use them, and `check` refuses an explicitly empty `--depth` or
      `--model`. Done: `TestGivenTextAndActionGivenReadTheParsedFlags`,
      `TestCheckRefusesAnExplicitlyEmptyDepthOrModel`, `TestEditRefusesABooleanFlagThatIsOnlyFalse` and the edit
      table cases pass.
- [x] 1.2 `--json` follows the last valid setting before `--`, `--token-stdin` is read by value, `--from` is kept as
      given, a hidden Token prompt keeps visible ASCII untrimmed, and enabling a client admits its declared targets.
      Done: `TestJSONRequestedFollowsTheLastSettingBeforeTheSeparator`, `TestTeamSetupKeepsTheFromPathAsGiven`,
      `TestReadHiddenTokenFlowAndFailures` pass.
- [x] 1.3 `findCredentialKey` walks map keys in sorted order. Done:
      `TestCredentialDetectionNamesTheSameKeyEveryRun` passes.

## 2. Output and admission

- [x] 2.1 Status, team setup, sync preview, unused-token guidance, client list problem, rollback protocol and
      credential rollback wording state what was observed; `client list` and `config rollback` JSON are
      `schema_version` 4. Done: `TestCheckUnusedTokensOnTheEnvironmentBackendNameTheVariable`,
      `TestListReportsAProgramThatCannotBeInspected`, `TestRestoredSelectionsReportAProtocolChange` and the updated
      wording tests pass.
- [x] 2.2 `provider remove` observes both credential slots once, and `aigw use --protocol` narrows interactive
      choices. Done: provider removal and `use` tests pass.

## 3. Specifications and verification

- [x] 3.1 Delta specs modify `command-line`, `command-output`, `cli-readiness`, `model-selection`, `secret-storage`, `client-programs`, `client-chosen-model` and `progressive-team-onboarding`; `openspec validate cli-input-admission --strict` passes.
- [x] 3.2 `mise run check` passes on 4451fc1a (statement coverage 95.10%); the full proof runs on the archived head.
