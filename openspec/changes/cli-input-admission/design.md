# Design

## Context

Item T7 of the 2026-12-17 repository review plan covers CLI and domain input admission. Flags and inputs were read
from their parsed value or after trimming instead of from what the caller gave, team-file credential lookup walked a
Go map in random order, and several outputs stated something other than what was observed. Every change lands at an
existing owner in `internal/cli` or `internal/terminal`.

### Survey

`tool-survey "cli flag admission tri-state flags empty value validation cobra"` ran in this lane. It listed installed
Skills such as `config-doctor` and `cli-anything` and agent-native CLIs, none of which covers flag admission or
validation inside this repository. The repository already owns pflag parsing through `internal/cli/invocation`, so
the helpers extend that package.

## Goals / Non-Goals

**Goals:**

- A flag acts on what was given: `--json=false` is not JSON, a false boolean is not an action, an explicitly empty
  text value is refused at the boundary, and a path is used as given.
- `findCredentialKey` returns the same key for the same team file on every run.
- Output names what was observed: the missing step, the waiting Token, the uninspectable program, the read-only
  backend's variable, the changed protocol, the incomplete credential rollback.
- Every acceptance case named by the plan has a table or repeated-run test.

**Non-Goals:**

- Changing command flags, stored formats or the human output structure beyond the sentences named here.
- Re-fixing items that T3–T6 already addressed.

## Decisions

### One pair of flag readers for given text and action flags

Semantic owner: `internal/cli/invocation/flag.go`. `GivenText(cmd, name)` returns the string and whether the flag was
changed, so `--model=` and `--model " "` are distinguishable from an absent flag; `ActionGiven(cmd, names...)` counts
a boolean flag only when it is true and any other flag when it was changed. `check` refuses a given empty `--depth`
or `--model` naming `check --help`; `client edit`, `model edit` and `provider edit` use `ActionGiven` so
`--direct=false` and the other false booleans name nothing to change. Tests: `TestGivenTextAndActionGivenReadTheParsedFlags`,
`TestCheckRefusesAnExplicitlyEmptyDepthOrModel`, `TestEditRefusesABooleanFlagThatIsOnlyFalse`, and the new table rows
in `client/edit_test.go` and `provider/edit_test.go`.

### `--json` follows the last valid setting before `--`

Semantic owner: `internal/cli/app.go` (`jsonRequested`). The scan keeps the last valid `--json` or `--json=<bool>`
before `--`; an unparsable value leaves the previous setting, and arguments after `--` are not flags. Test:
`TestJSONRequestedFollowsTheLastSettingBeforeTheSeparator`.

### Credential key lookup walks sorted keys

Semantic owner: `internal/store/manifest.go` (`findCredentialKey`). Map keys are sorted before the depth-first walk,
so the same file names the same key every run. Test: `TestCredentialDetectionNamesTheSameKeyEveryRun` over 100
iterations.

### Inputs are kept as given

- `internal/cli/setup/setup.go` keeps `--from` as given and refuses a blank value. Test:
  `TestTeamSetupKeepsTheFromPathAsGiven`.
- `internal/terminal/password.go` reads a hidden Token without trimming and accepts only visible ASCII; an empty
  value is refused as an empty token. `readHiddenLine` keeps trimming for other prompts. Test:
  `TestReadHiddenTokenFlowAndFailures`.
- `internal/cli/invocation/failure.go` asks for a piped Token only when `--token-stdin` is true.
- `internal/cli/client/client.go` fills a missing `--target` from the client's declared targets before
  `admitEnablement`, so declared targets are admitted too.
- `internal/cli/invocation/catalog.go` returns the context's error after a catalog read is cancelled.

### Output states the observed fact

- `internal/cli/status/status_render.go`: a deferred status says that models are added but no client's endpoint or
  model has been checked, or that no models have been added.
- `internal/cli/setup/team_report.go`: a setup that changes nothing reports, as information, that there are no
  entries to add, change or prune.
- `internal/cli/sync/sync.go`: a preview with no plans and an enabled waiting client says that no client file changes
  until a waiting client's Token is stored.
- `internal/cli/check/unused.go`: the environment backend's removal action is `Unset AIGW_TOKEN_<ID> in aigw's
environment`, and the evidence says to unset each provider's variable. Test:
  `TestCheckUnusedTokensOnTheEnvironmentBackendNameTheVariable`.
- `internal/cli/client/list.go` and `documents.go`: an uninspectable program or extensions directory is reported as
  its problem, with JSON `problem` and `schema_version` 4. Test: `TestListReportsAProgramThatCannotBeInspected`.
- `internal/cli/config/rollback.go`: a restored selection carries `protocol` and `replaces_protocol` and human output
  names them when they differ; `schema_version` 4. Test: `TestRestoredSelectionsReportAProtocolChange`.
- `internal/cli/provider/add.go` and `internal/cli/setup/guided.go`: an incomplete credential rollback says the
  credential rollback did not complete, without claiming where the Token stays.
- `internal/cli/provider/remove.go`: the removal observes both credential slots once and reports their states, so
  `--dry-run` and the applied removal report what they observed.
- `internal/cli/use/resolve.go`: `--protocol` narrows the interactive client and model choices and names the protocol
  when none remains.

## Risks / Trade-offs

- A Token with surrounding whitespace is now refused at a hidden prompt rather than silently trimmed; this matches
  the visible-ASCII rule of `--token-stdin`.
- `aigw client list` and `aigw config rollback` consumers read `schema_version` 4; the new fields are additive.
