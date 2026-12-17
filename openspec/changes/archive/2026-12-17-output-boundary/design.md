# Design

## Context

`platform.AIGWCommand(words...)` returns a command line only when every word matches `PlainWord`;
otherwise it returns `""`, because no one quoting runs in every shell of a platform. `terminal.NextSteps`
turns a Fix into `next_action` only when the string is `aigw` followed by words that `PlainWord` accepts
(a flag's leading hyphens aside) separated by single spaces, and does not ask a person. Builders that put
a model reference into a command bypassed `AIGWCommand`:

- `internal/cli/check/local.go` `selectionFix`: `"aigw use " + id + " " + model.Ref().String()`.
- `internal/app/status.go` `unresolvedClientStatus`: `"aigw use " + clientID + " " + suggested.String()`.
- `internal/app/activation/activation.go` `NextActionAfterProviderConnection`: `"aigw use " + spec.ID +
  " " + binding.Model.String()`, with `--protocol <name>` appended for a multi-protocol model.
- `internal/cli/check/ladder.go` `probeFailure`, `ModelUnresolved`: `"aigw model show " + r.model`.
- `internal/cli/check/model.go` `resolveNamed`: the fix was `platform.AIGWCommand("model", "show", ...)`
  alone, which is `""` when the model needs quoting.
- `internal/cli/model/edit.go`: the edit's `next` was `"aigw model show " + ref.String()`, and
  `keepSelectedProtocols` built `"aigw use " + client + " " + ref + " --protocol ..."` by hand.
- `internal/cli/model/add.go`: the add's `next` was `"aigw use <client> " + ref.String()`.
- `internal/cli/use/resolve.go` `askProtocol`: `"aigw use " + spec.ID + " " + ref + " --protocol ..."`.

`internal/domain/model_validation.go` accepts any non-blank model ID, so a model ID like `foo$(id)` is
valid configuration and reaches every string.

## Goals / Non-Goals

**Goals:**

- Every step that carries a model reference is produced by `platform.AIGWCommand`; when the model value
  would need quoting, the step replaces it with `<provider/model>` and stays in `next_detail`.
- The continuation gate admits only words that `platform.PlainWord` accepts, as a second boundary behind
  the builders.

**Non-Goals:**

- Restricting model IDs in the domain; existing team files and models keep working.
- Quoting words for a shell; AIGW keeps the rule that a command needing quoting is given in prose.
- Changing the text of steps that are already prose.

## Decisions

- **Reuse `platform.AIGWCommand` and `platform.PlainWord`; add no helper.** The prose fallback is the
  existing placeholder form: `aigw use <client> <provider/model>` for the use builders and
  `aigw model show <provider/model>` for the model-show steps.
- **Only the model value becomes a placeholder.** A builder renders the base command through
  `AIGWCommand`; when it returns `""`, the base is the placeholder form, and the flags that follow the
  model keep their place. `keepSelectedProtocols` and `askProtocol` therefore keep `--protocol` after
  `<provider/model>`; `NextActionAfterProviderConnection` appends `--protocol` only to a rendered command,
  because there the protocol is the user's choice.
- **The gate shares `PlainWord`.** `NextSteps` splits on single spaces, requires
  `strings.Join(words, " ") == next`, and checks every word after `aigw` with `platform.PlainWord` after
  trimming a flag's leading hyphens. This refuses every character that `PlainWord` refuses, including
  `[ ] { } ! ? #`, `\r` and a tilde after `=` or `:`, and keeps the punctuation that shells pass through
  unchanged (`= : @ + % ~ -`).

## Risks / Trade-offs

- A Fix string that contains a character `PlainWord` refuses and was previously `next_action` becomes
  `next_detail`. The text stays visible there.
- A model ID with a space or a metacharacter now yields the placeholder form instead of a broken command;
  the user types the command with their own quoting.
- A Fix string with a shell-active character is now refused even if a user could run it in their shell.
  That is the intended boundary: `next_action` is for scripts that run it as written.

## Migration Plan

None. The change acts within one run and keeps no persisted state.
