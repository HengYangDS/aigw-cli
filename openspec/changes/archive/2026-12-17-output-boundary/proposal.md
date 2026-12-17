# Output Command Boundary

## Why

`next_action` is documented as a command that a script can run as it stands, and the continuation gate
admits any string that starts with `aigw` and a space and has none of `<`, `>`, `` ` ``, `;` or `,`. Several builders concatenate a model
reference by hand, and a model ID is validated only as non-blank, so a team file or `aigw model add` can
hold a model ID like `foo$(id)` or one with a newline. The resulting `next_action` is then executed by
the shell as something other than a model name. The rest of the CLI already renders commands through
`platform.AIGWCommand`, which refuses any word a shell would change.

## What Changes

- The builders that put a model reference into a command — the `aigw check` local selection fix, the
  `aigw status` unresolved-client action, the provider-connection activation action, the `aigw check`
  unresolved-model fix, the `aigw check --model` refusal, `aigw model edit`'s continuation and protocol
  fix, `aigw model add`'s continuation and `aigw use`'s protocol choice — render through
  `platform.AIGWCommand` and fall back to the prose form with `<provider/model>` when a word would need
  quoting.
- The continuation gate shares `platform.PlainWord`: a command is runnable only when every word is a
  plain word (a flag's leading hyphens aside), separated by single spaces.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The `command-output` capability gains one added requirement for a shell-safe `next_action`; no
accepted requirement changes.

## Impact

- `internal/cli/check/local.go`, `internal/cli/check/ladder.go`, `internal/cli/check/model.go`,
  `internal/app/status.go`, `internal/app/activation/activation.go`, `internal/cli/model/edit.go`,
  `internal/cli/model/add.go`, `internal/cli/use/resolve.go` and `internal/terminal/continuation.go`.
- Tests cover a model ID containing `$` through the check, status, activation, model edit, model add and
  use paths and a table case for every character the gate refuses.
- Out of scope: restricting model IDs in the domain, shell quoting (AIGW never quotes), and changing the
  text of steps that are already prose.
