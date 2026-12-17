# Tasks

## 1. Guided setup checks at the endpoint depth

- [x] 1.1 In `internal/cli/setup/guided.go`, set the `check` command's `depth` flag to `endpoint` before its `RunE`,
      and state in the saved message that the check below proves the endpoint without an inference request. Done when
      the fake `check` in `internal/cli/setup/guided_test.go` carries a `depth` flag, the guided test finds
      `endpoint` passed and the new message, and the package tests pass.
- [x] 1.2 In `internal/cli/check/ladder.go`, name the model-depth check after a healthy endpoint-depth pass through
      `deeperCheck`, and in `openspec/specs` follow the spec deltas. Done when a check at the endpoint depth of a
      healthy client reports `aigw check <client>` as its next step in text and JSON, the named-model one-time Token
      case keeps `--model` and `--token-stdin`, and `internal/cli/check` and the `check.txtar` and `setup.txtar`
      script tests pass with the updated goldens.

## 2. The stopped setup removes the Token when the provider commit fails

- [x] 2.1 In `stopWithoutClient` in `internal/cli/setup/guided.go`, keep the undo that `secret.Replace` returns, call
      it when the provider `Commit` fails, join `platform.FailedUndo`, and state in the impact that nothing was saved
      and the Token was deleted again. Done when a test that changes the configuration while the Token is typed finds
      the Token absent, the `configuration preimage changed` failure and that impact.

## 3. Uninstall reports a dangling link as the program file

- [x] 3.1 In `internal/cli/self/uninstall.go`, decide `program_found` and the removable files from one
      `program.PlanUninstall` call for the preview and the run. Done when a dangling symbolic link at `--path` reports
      `program_found: true` in both `--dry-run --json` and `--json`, the link is removed, and the self tests pass.

## 4. Documentation

- [x] 4.1 Record the three fixes under `CHANGELOG.md`'s Unreleased Fixed section, and state in `README.md` that
      guided setup checks the client at the endpoint depth without an inference request and names the model check.

## 5. Verification

- [x] 5.1 Run `mise exec --locked -- go run ./tools/ci fast` and the touched packages' tests. Done when both exit
      zero. Green before the first commit: `fast`, and `internal/cli/setup`, `internal/cli/check`,
      `internal/cli/self` and `cmd/aigw`.
- [x] 5.2 Run `mise run check` at the branch head. Done when it exits zero with coverage at or above the floor.
      Passed at `cf7ca3686`: statement coverage 95.32% (22770/23888), required > 95.00%.

## Workflow follow-up

- Independent review of the whole range, then archive, full proof, land, closeout, propose, PR, publish and retire.
