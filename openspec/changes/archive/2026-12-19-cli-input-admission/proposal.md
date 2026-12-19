# CLI Input Admission

## Why

Flags and inputs are read from their parsed value or trimmed before use, so an explicit setting takes another path than
it names. `--json=false` after `--json`, and `--json` after `--json=false`, depend on the first match instead of the
last; `--token-stdin=false` still asks for piped input; an explicitly empty `--depth=` or `--model=` reads as an
absent flag; a boolean action flag set to false counts as an action on an edit; a team file path loses surrounding
space; a Token typed at a hidden prompt is trimmed. A client's program or extensions directory that cannot be
inspected is listed as missing, the environment credential backend names `aigw provider remove` for a Token it does
not hold, a sync preview hides that a waiting client's Token is the reason nothing changes, and a rollback names a
restored selection without the protocol when that protocol changed. Team-file credential lookup walks a Go map in
random order, so two runs can name different credential keys for the same file.

## What Changes

- One pair of flag readers in `internal/cli/invocation` tells an explicitly given text flag from an absent one and
  counts a boolean action flag only when it is true; `check`, `client edit`, `model edit`, `provider edit`, `setup`
  and `provider remove` use it.
- `--json` follows the last valid setting before `--`; a boolean flag set to false is not an action; an explicitly
  empty text value is refused at the boundary naming the command's help; `--from` keeps the path as given.
- `findCredentialKey` walks a team file's maps in sorted key order, so the same file names the same credential key
  every run.
- A hidden Token prompt keeps the input as typed and accepts only visible ASCII; the Token-pipe hint follows the
  boolean value of `--token-stdin`.
- Human and JSON output state the observed fact: status names what is missing, setup says no entries change, a sync
  preview names a waiting Token, an uninspectable program is reported as its problem (`problem` in JSON), a read-only
  credential backend names the environment variable to unset, rollback reports the restored and replaced protocol,
  and an incomplete credential rollback says so without claiming where the Token stays.
- `aigw client list` and `aigw config rollback` JSON documents increase `schema_version` to 4 for their new fields.
- `CHANGELOG.md` records the two `schema_version` 4 changes under `[Unreleased]`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `command-line`: explicit empty flag values, false-only action flags, `--from` as given, declared targets on enable,
  and the Token-pipe hint following `--token-stdin`.
- `command-output`: `--json` follows the last valid setting before `--`.
- `cli-readiness`: status names what is missing, and a read-only credential backend names the variable to unset.
- `model-selection`: the client list reports a program that cannot be inspected, and `--protocol` narrows interactive
  client and model choices.
- `secret-storage`: a hidden Token prompt keeps visible ASCII input untrimmed and rejects other characters.
- `client-programs`: enabling a client admits the targets it declares.
- `client-chosen-model`: a rollback names a changed protocol, and a waiting client's sync preview says why.
- `progressive-team-onboarding`: setup with nothing to change says so.

## Impact

Users see the setting they typed take effect: `--json=false` keeps human output, a false boolean flag is not an edit,
an empty filter is refused rather than ignored, and output names the action that works for the backend in use. JSON
consumers of `aigw client list` and `aigw config rollback` read `schema_version` 4 with `problem`, `protocol` and
`replaces_protocol`. No command, flag or stored format changes.
