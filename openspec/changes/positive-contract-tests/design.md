# Design

## Context

The owner's global rule of 2026-12-19 forbids reverse-patch tests: stacking per-item assertions that an old name,
file, configuration or behavior is absent or no longer accepted. A test or specification states the accepted
contract positively — an exact closed set, a precise allowlist, a positive equality or a declarative list — and a
refusal or security boundary is written as its own contract over the inputs it must refuse. The scan covered
`internal/`, `cmd/aigw/testdata/script/`, `tools/` and `openspec/specs/` in this repository.

### Survey

`tool-survey "positive contract tests"` ran in this lane; no installed Skill, CLI or library owns this
repository's test contracts, and the change introduces no new capability or file. Every conversion lands at the
existing test or production owner named below.

## Goals / Non-Goals

**Goals:**

- Each converted test asserts the accepted set by equality or allowlist and exercises refusal with an input outside
  it.
- The release source variables are a declared allowlist with one matcher shared by runtime update and release
  construction.
- The specifications state the accepted sets without naming retired commands, flags or routes.

**Non-Goals:**

- Changing the command tree, flags, client files or release artifacts.
- Converting tests whose subject is a refusal boundary, a migration or positive behavior; they are listed below.

## Decisions

### Release source variables are an allowlist with one matcher

Semantic owners: `internal/program/source.go` (`ReleaseSourceVariables`, `UndeclaredReleaseSourceVariable`) and its
two callers, `Updater.forgeSources` and `tools/release/construction/build.go` `validateSources`.

`ReleaseSourceVariables` lists exactly `AIGW_GITHUB_RELEASE_ORIGIN` and `AIGW_GITHUB_RELEASE_REPOSITORY`.
`IsReleaseSourceVariable(name)` matches exactly the `AIGW_<provider>_RELEASE_ORIGIN` and
`AIGW_<provider>_RELEASE_REPOSITORY` shapes; `AIGW_CHANGELOG_RELEASE_TAG`, `AIGW_TEST_RELEASE_IMAGE`,
`AIGW_RELEASE_EPOCH` and `AIGW_GITHUB_TOKEN` are not release sources. `UndeclaredReleaseSourceVariable(environ)` returns
the first non-empty release source variable not in that list. Both callers refuse
a non-empty result, naming the variable to unset, before any network or tool work. A variable set to an empty
string is unset. The previous `RetiredReleaseSourceVariables` list and its two callers are deleted.

Trade-off: a new provider's variables can no longer be added by extending a list of retired names; adding a release
source is an explicit edit to `ReleaseSourceVariables`, the provider constant and `withEnvironment`, which is the
intended boundary.

### The self commands' flag surface is a closed set

Semantic owner: `internal/cli/acceptance/preview_test.go`.

`TestSelfCommandsDeclareTheirFlagSurface` walks `cli.NewRoot` to `self install` and `self uninstall`, reads their
local flag names and compares them by equality with `--dry-run`, `--json`, `--path`; it then runs each command with
a synthetic undeclared flag (`--undeclared`) and checks the unknown-option refusal, the command help in its Fix,
and that no configuration or program file was written. `internal/cli/mutation_test.go` uses the same synthetic
flag for its unknown-flag row.

### Script goldens drop the former-command blocks

Semantic owners: `cmd/aigw/testdata/script/root.txtar` and `setup.txtar`.

`TestTheCommandTreeIsTheDesignedOne` in `internal/cli/app_test.go` already pins the top-level commands and leaves
by equality, and the specification states the closed tree; `root.txtar` already covers an unknown command
(`aigw nothing`) and an unknown flag (`--bogus`). The blocks that run former commands and `--prune` only repeated
those refusals for retired names, so they are deleted.

### Team manifest tests assert positive sets

Semantic owner: `internal/store/team_test.go`; the full file equality is owned by `tools/team/team_test.go`
`TestShippedTeamFileMatchesCuration`, which derives `manifests/team.toml` from `manifests/curation.toml` and
`manifests/team-observation.toml` byte for byte.

The Grok test asserts that the families starting with `grok` are exactly `grok-4.7` and the routes of that family
are the three providers; the MiMo test asserts that the routes of family `mimo-v2.6-pro` are exactly
`ucloud/mimo-v2.6-pro`. The loops over retired or superseded routes and the absent `grok-4.6` check are deleted.

### Specifications state the accepted sets

- `command-line`: the command tree is closed at twelve top-level commands and an undeclared command is refused
  generically; each command declares only its own flags, `self install` and `self uninstall` declare exactly
  `--dry-run`, `--json` and `--path`, and an undeclared flag is refused generically.
- `client-programs`: the requirement already states `--program` and `--extensions` as the only declarations; the
  retired-flag scenario is removed.
- `program-lifecycle`: the lifecycle is reachable only through the five `self` commands, and an undeclared command
  or flag is refused; the release source requirement states the two declared variables and the refusal of any
  other `AIGW_<provider>_RELEASE_ORIGIN` or `AIGW_<provider>_RELEASE_REPOSITORY` variable.
- `progressive-team-onboarding`: the import flags are the command's declared flags; the retired-flag scenario is
  removed, and the team merge requirement no longer names a `--prune` flag the command does not declare.
- `product-quality`: a new requirement makes the positive-contract rule a repository obligation.

## Classification of the Scan

### Converted to positive contracts

| Location                                                                                                                       | Previous form                                                | Positive contract                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------ | --------------------------------------------------------------------------------------------------- |
| `internal/cli/acceptance/preview_test.go` `TestRemovedSpellingsAreUnknownFlags`                                                | `--target` refused on `self install` and `self uninstall`    | `TestSelfCommandsDeclareTheirFlagSurface`: exact flag set plus a synthetic undeclared flag          |
| `internal/cli/mutation_test.go` `--executable` row                                                                             | former flag refused                                          | synthetic undeclared flag refused                                                                   |
| `cmd/aigw/testdata/script/root.txtar` lines 42-103                                                                             | 17 former commands refused                                   | deleted; closed tree owned by `TestTheCommandTreeIsTheDesignedOne`, generic refusal already covered |
| `cmd/aigw/testdata/script/setup.txtar` `--prune` block                                                                         | former flag refused                                          | deleted; generic unknown-flag refusal already covered                                               |
| `internal/program/source.go` `RetiredReleaseSourceVariables`                                                                   | list of retired names                                        | `ReleaseSourceVariables` allowlist and `UndeclaredReleaseSourceVariable`                            |
| `internal/program/source_test.go` `TestForgeSourcesRefuseRetiredGitLabVariables`                                               | retired names refused                                        | allowlist equality plus boundary refusal over undeclared names                                      |
| `internal/program/update_test.go` `TestRetiredReleaseSourceVariablesAreRefused`                                                | retired names refused                                        | boundary refusal over undeclared names                                                              |
| `tools/release/construction/build_test.go` `TestReleaseBuildRefusesAGitLabReleaseSource`, GitLab prefix check                  | retired names refused and absent from GoReleaser environment | boundary refusal over undeclared names; the positive GoReleaser entries stay                        |
| `tools/release/construction/boundary_test.go`, `build_identity_test.go`, `command_test.go`, `internal/program/preview_test.go` | cleared the two GitLab variables by name                     | clear every inherited release source variable through one helper that uses the shared matcher       |
| `internal/store/team_test.go`                                                                                                  | absent retired families and routes                           | exact family and route sets; derivation equality stays in `tools/team`                              |
| `openspec/specs/*` requirements named above                                                                                    | retired command, flag, variable and route names              | accepted sets stated positively                                                                     |

### Kept as refusal boundaries, migration or positive behavior

- `internal/cli/acceptance/deferred_token_removed_test.go` `TestShippedTeamManifestTokenRemovedBeforeClientInstallation`:
  positive behavior of deferred activation when a Token is missing after setup and before client installation.
- `internal/adapter/codex/record_location_test.go` `TestAnUnreadableOrUnexpectedLegacyRecordIsAnError` and
  `internal/adapter/codex/attribution_test.go` `TestReconcileConfigsRefusesADirectoryAtTheLegacyRecordPath`: refusal
  boundaries against data loss at a legacy record path.
- `internal/adapter/codex/scheduler_test.go` `TestCodexRejectsAReappearingRetiredAliasAfterProjection` and
  `TestCodexSchedulerBindsOneKeyOfTheAliasPairPerTable` with `scheduler_helpers_test.go`: a refusal boundary over a
  user-authored Codex table that carries both alias keys; production reports drift and never clears it.
- `internal/app/synchronization/retired_readers_test.go`: positive prune preview and failure behavior of uninstall.
- `internal/cli/provider/remove_test.go` `TestRemoveCallsAnIDUnknownOnlyWhenTheStoreReportsItAbsent`: positive
  contract on how an absent ID is classified.
- `internal/adapter/codex/parent_session_test.go`, `internal/adapter/hermes/parent_session_test.go`,
  `internal/adapter/claude/plan_test.go`: positive environment construction contract.
- `internal/store/store_test.go` and `internal/store/checkpoint_test.go`: closed-schema refusal over unknown fields.
- `internal/domain/model_test.go` `TestDeprecatedModelKeepsSelectionsAndRefusesRecommendations`,
  `internal/secret/entrypoint_prune_test.go`, `internal/adapter/claude/owned_keys_test.go`,
  `tools/gitfixture/gitfixture_test.go`, `internal/adapter/extensions_test.go`,
  `internal/cli/acceptance/root_test.go`, `internal/cli/client/client_test.go`: positive behavior or postconditions.
- `tools/forge/provenance_test.go` and `tools/ci/dependencies_test.go`: real checks over their own contracts.
- `cmd/aigw/vocabulary_test.go` and `internal/cli/provider/balance_test.go`
  `TestEveryBalanceFixSpeaksTheProductVocabulary`: the `command-output` requirement is a guard over free prose; its
  refused-word list is a small closed set beside the allowlist of product nouns, and an exhaustive accepted
  vocabulary is not expressible. The specification keeps the requirement.

## Risks / Trade-offs

The generalized release-source refusal now refuses any undeclared release source variable a developer or CI
job might set, where before only the two GitLab names were refused. This is the declared boundary and the error
names the variable to unset.
