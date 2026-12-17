# Design

## Context

`platform.AIGWCommand(words...)` returns a command line only when every word matches `PlainWord`;
otherwise it returns `""`, because no one quoting runs in every shell of a platform. `terminal.NextSteps`
turns a Fix into `next_action` when it starts with `aigw` followed by a space, contains none of `<`, `>`,
`` ` ``, `;` or `,`, and does not ask a person. Four builders bypass `AIGWCommand`:

- `internal/cli/check/local.go` `selectionFix`: `"aigw use " + id + " " + model.Ref().String()`.
- `internal/app/status.go` `unresolvedClientStatus`: `"aigw use " + clientID + " " + suggested.String()`.
- `internal/app/activation/activation.go` `NextActionAfterProviderConnection`: `"aigw use " + spec.ID +
  " " + binding.Model.String()`, with `--protocol <name>` appended for a multi-protocol model.
- `internal/cli/check/ladder.go` `fixFor`, `ModelUnresolved`: `"aigw model show " + r.model`.

`internal/domain/model_validation.go` accepts any non-blank model ID, so a model ID like `foo$(id)` is
valid configuration and reaches all four strings.

## Goals / Non-Goals

**Goals:**

- Every `next_action` that carries a model reference is produced by `platform.AIGWCommand`; when a word
  would need quoting, the step is the prose placeholder form.
- The continuation gate refuses shell-active characters as a second boundary behind the builders.

**Non-Goals:**

- Restricting model IDs in the domain; existing team files and models keep working.
- Quoting words for a shell; AIGW keeps the rule that a command needing quoting is given in prose.
- Changing the text of steps that are already prose.

## Decisions

- **Reuse `platform.AIGWCommand`; add no helper.** The prose fallback is the existing placeholder form:
  `aigw use <client> <provider/model>` for the three use builders and `aigw model show <provider/model>`
  for the unresolved-model fix.
- **Activation renders the whole word list once.** The words are `use`, the client ID, the model
  reference and, for a multi-protocol model, `--protocol` and the protocol name. When `AIGWCommand`
  returns `""`, the step is `aigw use <client> <provider/model>`; the protocol stays the user's choice.
- **The gate refuses shell-active characters.** `NextSteps` adds `$`, `&`, `|`, `(`, `)`, `*`, `'`, `"`,
  `\`, newline and tab to its refused characters. Every command AIGW renders from plain words already
  avoids them, so the gate only rejects strings a builder did not render.

## Risks / Trade-offs

- A Fix string that contains a refused character and was previously `next_action` becomes `next_detail`.
  The text stays visible there, and no existing Fix string in the tree contains one.
- A model ID with a space or a metacharacter now yields the placeholder form instead of a broken command;
  the user types the command with their own quoting.
- A Fix string with a shell-active character is now refused even if a user could run it in their shell.
  That is the intended boundary: `next_action` is for scripts that run it as written.

## Migration Plan

None. The change acts within one run and keeps no persisted state.
