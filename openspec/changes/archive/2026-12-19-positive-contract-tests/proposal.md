# Positive Contract Tests and Declared Release Source

## Why

The owner's global rule of 2026-12-19 forbids reverse-patch tests and requires positive contracts: an exact closed
set, a positive equality or an allowlist. A full-repository scan found tests, script goldens and specification
scenarios that pin retired names as absent or refused item by item, and a release-source check written as a list of
retired GitLab variables instead of the set of variables it admits. Those tests state what no longer exists rather
than what the product accepts, so the accepted contract is not written down anywhere they run.

## What Changes

- The release source environment becomes a declared allowlist, `AIGW_GITHUB_RELEASE_ORIGIN` and
  `AIGW_GITHUB_RELEASE_REPOSITORY`. A build or a run that sets any other `AIGW_<provider>_RELEASE_ORIGIN` or
  `AIGW_<provider>_RELEASE_REPOSITORY` variable is refused by a
  boundary contract naming the variable to unset; `RetiredReleaseSourceVariables` is removed.
- The self commands' flag surface is tested as a closed set: `aigw self install` and `aigw self uninstall` declare
  exactly `--dry-run`, `--json` and `--path`, and an undeclared flag is refused before any read or write.
- Script goldens and unit tests drop the blocks that run former commands and former flags; the command tree is
  already pinned by equality, and generic unknown-command and unknown-flag refusal is covered by its own cases.
- Team manifest tests drop the loops that assert retired routes and families are absent; the derivation of
  `manifests/team.toml` from `manifests/curation.toml` and `manifests/team-observation.toml` owns that equality.
- The affected specifications state the accepted contract: the command tree, the declared flags, the program
  lifecycle commands, the release source variables and the team import flags. A `product-quality` requirement
  makes the positive-contract rule a repository obligation.
- Legitimate refusal, migration and positive-behavior tests named in the design stay unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `command-line`: the command tree and each command's declared flags are closed sets; an undeclared command or flag
  is refused generically.
- `client-programs`: the client program flags are `--program` and `--extensions`; the retired-flag scenario leaves
  the requirement.
- `program-lifecycle`: the program lifecycle is reachable only through the five `self` commands; the release source
  variables are a declared allowlist.
- `progressive-team-onboarding`: the team import flags are the command's declared flags; the retired-flag scenario
  leaves the requirement.
- `product-quality`: tests and specifications state the accepted contract positively, with refusal boundaries as
  their own contracts.

## Impact

Product behavior is unchanged for the declared commands, flags and the GitHub release source. A build or a run that
sets a release source variable outside the allowlist is now refused; before, only the two GitLab variable
names were refused and any other name was ignored. No data format, command, flag or client file changes. Tests and
specifications change; the guard over the product vocabulary in output stays as it is.

## Authority and Non-Goals

The owner's global rule of 2026-12-19 on positive contracts authorizes the conversions. Non-goals: changing the
command tree, the flag surface, the client adapters, the vocabulary guard in `command-output`, or the behavior of
the refusal boundaries kept as they are.
