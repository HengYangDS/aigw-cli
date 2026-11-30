## Context

The proposal gives the owner's request and the scope. This design records the facts that the decisions rest on, the
decisions themselves and how the Change is verified.

### Claude Code: measured

Measured on 2026-11-30 with Claude Code 2.1.332 (`claude --version`):

- **Setup.** An isolated `CLAUDE_CONFIG_DIR` and a local stub of the Anthropic Messages API that logs each request's
  `model`. The settings were AIGW's projection: `model`, `modelOverrides` and an `apiKeyHelper`, with
  `ANTHROPIC_BASE_URL` pointing at the stub.
- **Inputs and logs.** The stub, the driver script, the settings of each case and the request logs are kept in the
  lane at `build/runtime/work/research/claude-code-background/`.

| Case | Mode                    | Settings                                                         | Requests (model, tools)                                             |
| ---- | ----------------------- | ---------------------------------------------------------------- | ------------------------------------------------------------------- |
| A    | `claude -p`             | `model` `claude-opus-5-5-cc`, map opus to it                     | `claude-opus-5-5-cc`, 12 tools                                      |
| B    | `claude -p`             | A plus `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` `claude-haiku-5-5-cc` | `claude-opus-5-5-cc`, 12 tools                                      |
| IA   | interactive, one prompt | as A                                                             | `claude-opus-5-5-cc`, 0 tools; then `claude-opus-5-5-cc`, 13 tools  |
| IB   | interactive, one prompt | as B                                                             | `claude-haiku-5-5-cc`, 0 tools; then `claude-opus-5-5-cc`, 13 tools |
| IC   | interactive, one prompt | `model` `claude-opus-5-5`, no map                                | `claude-opus-5-5`, 0 tools; then `claude-opus-5-5`, 13 tools        |

An interactive session sends a background request without tools before the turn. Behind a custom base URL, that
request uses the session's model, unless `ANTHROPIC_DEFAULT_HAIKU_MODEL` names another. Print mode sends no
background request.

Claude Code's documentation (model configuration, read 2026-11-30) says the following:

- `ANTHROPIC_DEFAULT_HAIKU_MODEL` is "the model to use for `haiku`, or background functionality".
- `ANTHROPIC_SMALL_FAST_MODEL` is deprecated in favor of `ANTHROPIC_DEFAULT_HAIKU_MODEL`.
- `CLAUDE_CODE_SUBAGENT_MODEL` sets the model of a subagent that no definition or invocation assigns.

The sub-agents page adds two facts:

- Explore, Plan and general-purpose run on the parent's model.
- `claude-code-guide` and `web-fetch` run on Haiku, so they follow the `haiku` alias.

### Hermes: read from source

Read from the installed Hermes 0.23.5 (`v0.23.5-2-ge7803cef6d`). The citations are in the lane's
`build/runtime/work/research/hermes-auxiliary.md`.

- **Explicit slot.** A task with an explicit `provider` and `model` uses the named `providers:` entry for its URL,
  its `key_cmd` and its transport. That entry's `models.<id>.context_length` sizes the task's model.
- **Provider without a model.** The task gets the main `model.default`, even when that model belongs to another
  provider. A slot therefore always needs both keys.
- **Privacy of the fallback.** A text task with an explicit provider never enters the discovery chain, which could
  reach a host that the user did not configure.
- **Window of the compression model.** A window below 64,000 tokens makes the session refuse to start. A window
  below the main compression threshold lowers that threshold.
- **Vision.** An explicit `auxiliary.vision` turns native image input off for every main model.
- **Single knob.** No key sets one model for every task. `prefer_fast_model` applies only to title generation on
  `auto`, and it picks from the endpoint's live model list, bypassing AIGW's catalog.
- **Rewrites.** Hermes does not rewrite these keys on start. Its picker, its dashboard and `hermes config set`
  write the same keys, and the picker names an entry as `custom:<key>`.
- **Live file.** The operator's file, read 2026-11-30, pins `vision` and `title_generation` to a local Ollama
  model, and leaves `compression`, `approval` and `mcp` on `auto`.

The tasks, all of which are classified before decision D3:

| Task                   | Calls                                                | Small fast model suitable (Hermes's own text)   |
| ---------------------- | ---------------------------------------------------- | ----------------------------------------------- |
| `approval`             | every flagged command, 16 output tokens              | yes: "a fast/cheap model is recommended"        |
| `title_generation`     | once per session, at most 1,000 characters in        | yes: "cheap tier, thinking off"                 |
| `compression`          | when the threshold is passed, up to the threshold in | yes, when its window holds the threshold        |
| `vision`               | each image not attached natively                     | only a model that takes images                  |
| `background_review`    | every 10 turns or tool iterations                    | Hermes keeps the main model for its warm cache  |
| `curator`              | weekly, only with `consolidate: true` (off)          | Hermes suggests a cheaper route; off by default |
| `mcp`                  | when a server asks for sampling                      | the server names its model                      |
| `memory_query_rewrite` | no caller in this tree                               | yes by shape                                    |

## Goals / Non-Goals

**Goals:**

- One declaration names the fast model, and it holds across providers and through `aigw use`.
- Claude Code's background requests and Hermes's approval, title and compression calls run on that model.
- A slot that the user set is never overwritten.
- The previous release keeps working after a rollback.

**Non-Goals:**

- Speech, image and video.
- Hermes vision.
- Subagent policy.
- A per-task model choice.
- Any client that has no auxiliary setting.

## Decisions

### D1: The family declares its auxiliary family

`[[families]]` gains `auxiliary = '<family id>'`. A selection's auxiliary model is the listed model of that family,
listed by the rule of Claude Code's model map: the first model of the family on the selected provider and protocol,
in configuration order.

Alternatives:

- **A per-client model reference, such as `clients.claude.auxiliary = 'dmxapi/claude-haiku-5-5'`.** It goes stale
  with every `aigw use` that changes the provider, and it repeats the provider that the selection already names.
- **A rule from names.** Taking the last family of a vendor's line would be a rule to remember. The family table is
  where curation already lives, and the owner prefers a declared item to a remembered rule.
- **Hermes's `prefer_fast_model`.** It picks from the endpoint's live list and bypasses the catalog.

The declaration must name another declared family. Naming the family itself, or an undeclared family, is refused
when the configuration is loaded, so a typing error cannot silently fall back to the main model.

Only a client whose specification takes an auxiliary model, Claude Code and Hermes, carries one in its resolved
selection. The selection decides whether a client's route changed, so a change of the auxiliary family is a route
change for those two clients alone, and Codex and Claude Desktop do not rewrite their files for it.

### D2: Claude Code receives `ANTHROPIC_DEFAULT_HAIKU_MODEL` and nothing else

The variable is the documented owner of background functionality, and measurement IB shows that it takes effect.
The deprecated `ANTHROPIC_SMALL_FAST_MODEL` stays in the check's list of variables removed from a parent session,
as it is today.

Subagents are left as they are. `CLAUDE_CODE_SUBAGENT_MODEL` would move every subagent without a model of its own
onto the fast model. That would make general-purpose work cheaper but weaker, and it is not background work. The
subagents that Claude Code itself runs on Haiku follow the `haiku` alias, and therefore this variable. This narrows
the owner's wording "fast and subagent models" and is listed for the owner's confirmation when the Change closes.

The client check reads the model that Claude Code requested from the `init` event of its `stream-json` output, which
also names `claude_code_version`. Against a local endpoint, Claude Code 2.1.332 on its `haiku` alias reported the
variable's value in `init`, sent it in the request and keyed `modelUsage` by it (2026-11-30). A parent session's
`ANTHROPIC_DEFAULT_*` variables take precedence over the settings' `env`; the check already removes them.

The check runs the alias only when the settings that the session reads name the auxiliary model. A value that the
user set (D4), or an earlier one of AIGW's that the next synchronization replaces (D6), is the inspection's to
report, and the check's scope says that the alias was not run. A check that failed there would ask for an `aigw
sync` that leaves the user's value as it is.

### D3: Hermes receives approval, title generation and compression

From the classification above:

- `approval`, `title_generation` and `compression` are auxiliary text work that Hermes itself recommends for a
  fast model.
- `vision` is excluded, because pinning it turns native image input off.
- `background_review` is excluded, because it uses the main model's warm cache.
- `curator` is off by default.
- `mcp` belongs to the server.
- `memory_query_rewrite` has no caller.

AIGW writes `provider` and `model` together. `provider` names AIGW's own entry for the auxiliary model's provider
and protocol, so the entry's `key_cmd`, transport and declared window apply. AIGW leaves `timeout`, `extra_body`,
`reasoning_effort` and the other keys of the block to the user.

Compression on the fast model is admitted only when the auxiliary model's declared window is at least the main
model's compression threshold, at the ratio in the file's `compression.threshold` or Hermes's default when the file
sets none. Otherwise AIGW leaves `compression` on `auto` and reports
why, because Hermes would lower the threshold for the whole session.
The threshold follows Hermes v0.23.5's `_derive_trigger` for the main model's window as AIGW declares it, including
the raised ratio of a small window and a positive `compression.threshold_tokens`. It does not read
`compression.model_thresholds` or Hermes's built-in ratios for particular models; where either applies, Hermes
compresses at another threshold than the one AIGW compares, and AIGW may write or withhold the slot on that basis.
Hermes also refuses a session whose compression model's window is below 64,000 tokens. No declared window is below
that: the domain refuses one (`domain.MinContextWindow`) when the configuration loads and again in the Hermes
projection, and the trigger's floor in the threshold is that constant.

Hermes's own resolution of the slots is proved in the real-client journey, not in `aigw check`. `hermes doctor`
reports it on one line, `auxiliary task routing resolves: approval→custom@<host>, …`, but it has no option to run
that check alone: it runs all of its static checks, among them npm and pnpm audits that reach the network for up to
30 seconds each, and took 11.4 seconds in a private home on 2026-11-30. The product check keeps its chat probe,
which resolves the same entry, since the auxiliary model is on the selected provider and protocol.

### D4: The user's slot wins

A slot that holds anything other than `auto`, or a provider or model that AIGW did not write, is the user's. AIGW
neither writes it nor records it, and it reports the slot as user-chosen. This covers the operator's Ollama pin
today. Whether a slot holds anything is Hermes's own test of a configured slot, `_aux_slot_explicit`
(`hermes_cli/kanban_diagnostics.py`:195-204, v0.23.5): a provider other than `auto`, or any of `model`, `base_url`
and `api_key` set. A slot on `auto` that names an address or a key is therefore the user's as well.

A slot that AIGW wrote and the user then changed is the user's from then on, as with a model chosen in the client
(capability `client-chosen-model`). The changed slot is not an outside edit, and its entry leaves the record. A
slot that the user returns to `auto` is AIGW's again at the next projection.

Claude Code's variable follows the same rule. A variable that AIGW wrote and the user then removed holds nothing of
AIGW's or the user's: its entry goes, and the same synchronization writes it again, with its absence as the
original. Until then status reports it as pending (D6). One function of the shared record, `ForgetVacated`, makes
this decision for both clients.

### D5: One record of newly owned settings, shared

Claude Code's record of newly owned keys (`.aigw-owned-keys.json`) already has the contract that the requirement
"A record that the previous release reads keeps its shape" asks for. It keeps an entry that the release does not
know, and it restores by a digest of the value. That record moves to `internal/adapter`, unchanged in format. Claude
Code's entry for `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` and Hermes's entries for `auxiliary.<task>` use it. Hermes's
existing record (version 2, strict reader) and its digest stay as they are. The auxiliary leaves lie outside that
digest, so the previous release reads and writes the file after a rollback and leaves the slots as they are.

Without a client's ownership record, the record of owned settings still covers the settings that it names. Claude
Code already withdraws those settings alone when only that record is left, and Hermes now does the same with its
slots, which is the case after a previous release withdrew Hermes. Every other setting of the file stays as the file
holds it. The acceptance matrix's rule that a file without AIGW's record keeps its bytes therefore leaves out the
settings that a record of owned settings beside the file covers.

### D6: Reporting

`auxiliary_model` is a per-client field in `aigw status`, `aigw check` and the selection previews. It is either the
model (`provider/model`) or absent, with `auxiliary_detail` saying why: no auxiliary family declared, no listed
model of it on the provider and protocol, a user-chosen slot, or the compression window. The text output says the
same in one line per client.

A setting of AIGW's that still holds an earlier value, such as a slot after a model chosen in Hermes, is pending:
`auxiliary_detail` names it until `aigw sync` replaces it, and it does not make the client unready. Capability
`client-chosen-model` requires that no command fail because a model was chosen in a client, and a slot that trails
the selection still names a listed model through AIGW's own entry. Claude Code's variable follows the same rule.

A client that is disabled, or whose files do not match the selection, holds no slot that AIGW writes. `aigw status`
and `aigw check` therefore omit its `auxiliary_model`, and `auxiliary_detail` names the model and the client's
issue.

A selection preview reports the model that the new selection resolves, before any file is read. Which slots hold a
user's value, and whether the compression window withholds a slot, is known only from the client's files, so
`aigw status` and `aigw check` report it and a preview does not.

### D7: The fresh review of `494462f8b`

- **Rests on:** a reviewer that had not seen the Change read `78c6e2473..494462f8b` on 2026-12-01. It reported four
  defects and three smaller findings:
  1. The client check failed on a user's or a pending Haiku variable, which `aigw sync` cannot repair.
  2. Claude Code's `ProjectionChanged` ignored the auxiliary model. `aigw config rollback` and a model edit
     therefore left the variable until a separate `aigw sync`.
  3. A removed variable took two synchronizations to come back, and status first called it the user's.
  4. Compression ignored Hermes's minimum window of 64,000 tokens.
  5. Status named an auxiliary model for a client whose files AIGW does not write.
  6. Two tests ignored the whole `auxiliary` section of Hermes's file.
  7. Withdrawal removes an empty `env` that the user had set.
- **Chosen because:** D2, D4 and D6 now answer findings 1, 3 and 5. For finding 2, a projection changes when the
  value that any setting of the record needs changes, so the record's settings decide it rather than a second
  list. For finding 6, the two tests now ignore only the slots' `provider` and `model`. Findings 1 to 3 each have a
  test that fails without its fix, and finding 5 has a test of the report of an unready client. The pending
  detail now reads ``waiting for `aigw sync`:``, because a removed variable holds no earlier value.
- **Found afterwards:** the lane's full check of `48cad0f29` failed one cell of Hermes's selection matrix. Hermes was
  disabled with its ownership record lost, and the slots went back, which the matrix's rule forbade. The behavior is
  D5's. The rule now leaves out the settings that the record of owned settings covers, and a test proves that the
  rest of the file keeps its content.
- **Left as it is:** finding 4 cannot arise, because no declared window is below Hermes's minimum (D3). Finding 7: an
  empty `env` sets no variable, and the withdrawal of AIGW's other settings already removes an `env` that holds
  nothing more. Keeping the user's empty object would need a record entry for the object itself.

## Risks / Trade-offs

- **[A fast model's real window is lower than its declared window]** Hermes would send too much to compression.
  Mitigation: windows are declared per model from vendor documents (team-file guide); D3 admits compression only
  against the declared window.
- **[The provider does not actually serve the auxiliary model on the protocol]** Background calls would fail where
  they worked on the main model. Mitigation: the auxiliary model must be a listed model, which passed the team
  file's qualification; `aigw check --depth client` runs Claude Code once on its `haiku` alias, and Hermes's
  real-client journey runs `hermes doctor`, which resolves every routed task through the entry point that the
  tasks use, before each release.
- **[Hermes's picker writes `custom:aigw-…`]** That is a user choice under D4, and AIGW follows it.
- **[Cost moves to another model's quota]** Deliberate; the owner asked for it.
- **[The previous release withdraws Hermes after a rollback]** It removes its `aigw-*` provider entries but does
  not know the slots, which then name an entry that is gone. Mitigation: the newer release, once active again, finds
  the slots its own when Hermes is enabled and synchronizes, and withdraws them when it disables Hermes; a person who
  leaves Hermes disabled across the return enables and disables it once with the newer release.
- **[Hermes follows a choice made in its picker]** Recording that choice moves the selection but not the slots,
  which keep the earlier family's auxiliary model until `aigw sync` moves them; that synchronization changes nothing
  else in the file. Meanwhile Hermes runs those tasks on a listed model through AIGW's own entry.

## Migration Plan

- Members apply the new team file after upgrading. Before that, no family declares an auxiliary family, and nothing
  changes.
- **Rollback to 0.13.x.** The previous release reads `aigw.toml` strictly (`decodeDocument`,
  `internal/store/file.go`), so it refuses a configuration in which a family declares `auxiliary`. This is the
  breaking note in the proposal, and it is the same as `context_window` in 0.11.0. `aigw self rollback` stops before
  it changes anything, and `aigw config rollback` restores a configuration without the field. The client files are
  different: the previous release leaves `ANTHROPIC_DEFAULT_HAIKU_MODEL` and the Hermes slots as written, because
  they lie outside its digests. Release acceptance rolls the program back with them written and with a
  configuration that declares no auxiliary family.
- A command that edits a family would join `internal/cli` beside `model`. None is built, since families come from
  the team file.

## Open Questions

- D2 and D3 narrow the owner's list of 2026-11-20: no subagent variable, no vision slot. The owner confirms them
  when the Change closes.
