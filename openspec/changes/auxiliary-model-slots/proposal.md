## Why

On 2026-11-20 the owner asked how clients can use a fast, cheap model ("system one") for their auxiliary work. The
owner then accepted a plan that starts with the clients' auxiliary text-model slots and leaves speech and image to
a later Change. Today AIGW projects only the selected model, so every auxiliary request runs on the selected model.

- **Claude Code.** Measured with Claude Code 2.1.332 against a local stub on 2026-11-30, behind `ANTHROPIC_BASE_URL`
  and with AIGW's settings, the session's background request went to `claude-opus-5-5-cc`, the selected model. With
  `ANTHROPIC_DEFAULT_HAIKU_MODEL` set, the same request went to the model that the variable names. The design
  cites the measurement.
- **Hermes.** In Hermes 0.23.5 every auxiliary task whose `provider` is `auto` runs on the main model. Approval
  calls the model once for every flagged command, title generation once for each session, and compression with up
  to the threshold of the window.

The catalog has no field that names a fast model, so no client can be given one.

## What Changes

- A family in `aigw.toml` and in the team file may name its auxiliary family: `auxiliary = '<family id>'` under
  `[[families]]`. The named family must be another declared family; AIGW refuses the configuration otherwise.
- A client's auxiliary model is the listed model of that family. The listed models follow the rule that Claude
  Code's model map already uses: on the selected model's provider and protocol, the first model of the family in
  configuration order. When the selected family declares no auxiliary family, or when the provider does not serve
  that family on the protocol, the client has no auxiliary model. In that case AIGW writes nothing for it and the
  client keeps today's behavior.
- **Claude Code:** AIGW writes `ANTHROPIC_DEFAULT_HAIKU_MODEL` into the settings' `env`, set to the auxiliary
  model's ID. AIGW owns, records and withdraws this value as it does the model map. AIGW does not set
  `CLAUDE_CODE_SUBAGENT_MODEL`, so subagents keep the model that they are given or inherit.
- **Hermes:** AIGW points `auxiliary.compression`, `auxiliary.title_generation` and `auxiliary.approval` at the
  auxiliary model. In each slot it writes `provider`, naming its own provider entry that lists the model, and
  `model`, always both together. A slot that the user set to anything but `auto` stays as it is and is reported.
  A slot that the user changes after AIGW wrote it becomes the user's. Withdrawal restores what each slot held.
  The other tasks, vision among them, stay as the user has them.
- `aigw status`, `aigw check` and the selection previews name each client's auxiliary model, or say why there is
  none.
- The shipped team file declares an auxiliary family for each line that has a fast model.

**Breaking:** a configuration, team file or `aigw config export` in which a family declares `auxiliary` needs this
release or later. The schema stays `version = 9`. The previous release refuses the field, as it refuses any field
that it does not define, so `aigw self rollback` to it stops before it changes anything while a family declares
one. This is the same as `context_window` in 0.11.0. The owned client settings are recorded beside the existing
records, as the requirement "A record that the previous release reads keeps its shape" asks, so the previous
release still reads every client file.

A family's fields come from the team file, which `aigw setup --from` applies, as a family's label does today; no
command edits a family, and this Change adds none. A member who must roll back restores an earlier configuration
with `aigw config rollback`.

Authority: the new capability `auxiliary-models` owns what an auxiliary family means and which client slot receives
the auxiliary model. `projection-format` keeps byte-level ownership of client files, and its Hermes requirement now
counts the auxiliary slots among what AIGW owns. The clients keep their sessions, pickers and every slot that AIGW
does not own.

Reuse: the listing rule of Claude Code's model map; the record of newly owned settings, which moves from the Claude
Code adapter to the shared adapter package so that Hermes uses the same contract; the client-chosen-model rule,
applied to a slot.

Out of scope:

- Speech, image and video slots. Their protocols differ from AIGW's text protocols; they need their own research
  Change.
- Hermes's vision slot. Pinning it turns off native image input for a main model that can see.
- `background_review`, `curator` and `mcp`. Hermes keeps the main model or the server's choice for them by design.
- Codex and Claude Desktop, which have no auxiliary model setting that this Change found.
- Choosing a fast model per task.

## Capabilities

### New Capabilities

- `auxiliary-models`: a family's declared auxiliary family; which model each client receives for its auxiliary work,
  and in which of the client's settings; how a user's own setting of such a slot is kept.

### Modified Capabilities

- `projection-format`: the Hermes requirement counts the auxiliary slots that AIGW points at its own entries among
  the settings that AIGW owns.

## Impact

- Code:
  - `internal/domain`: the family field and the auxiliary model of a selection.
  - `internal/store`: the schema, validation and export.
  - `internal/adapter/claude` and `internal/adapter/hermes`.
  - The shared record of newly owned settings in `internal/adapter`.
  - Status, check and preview output.
- Documents: the team-file guide; `manifests/team.toml` declares the auxiliary families.
- JSON output: `aigw status`, `aigw check` and the previews add an `auxiliary_model` field per client. Each of
  these documents moves up one `schema_version`, and the release notes name the new field, as "Command JSON
  documents follow one contract" requires.
