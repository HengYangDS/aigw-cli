# client-verification Specification

## Purpose

Define how a real client session proves a model at the client depth of `aigw check`: what a Hermes
verification owns, reuses and releases, what a Codex session must show, and which lines of a client count
as a warning.

## Requirements

### Requirement: Hermes verification excludes unrelated update services

When `aigw check` runs Hermes at the `client` depth, it SHALL invoke the native
client with Hermes's selected model without requiring the client's upstream
software-update service. The disposable verification environment SHALL
preserve the operator's Hermes configuration and credentials, and version-probe
failures SHALL be classified without exposing raw vendor output or private
paths.

#### Scenario: Vendor update service is unavailable

- **WHEN** the selected inference endpoint is healthy but the Hermes software
  update service is unavailable
- **THEN** AIGW can observe the native client version and complete one bounded
  request for the selected model without contacting the update service
- **AND** no user's Hermes configuration or credential is changed.

#### Scenario: Hermes version probe fails

- **WHEN** the native Hermes version probe times out or exits unsuccessfully
- **THEN** verification fails with the corresponding cause category
- **AND** it does not report successful inference, retry the probe, prompt for
  credentials, or disclose raw stderr, Token material, or private paths.

### Requirement: Hermes verification reuses installed dependency state

AIGW's disposable Hermes verification SHALL run the installed Hermes on a private copy of the dependency
environment that the configured installation selects, with a private named install-state folder, from a home
holding no link into the operator's native data roots. The probe SHALL NOT repair, install, synchronize,
rebuild, select, collect, or republish the operator's dependencies, tools, launchers, or boot records, nor
activate operator plugins or memory providers.

#### Scenario: Verification keeps the native dependency selection

- **WHEN** the configured installation records a selected dependency environment
- **THEN** the probe runs on a copy of exactly that environment, started with the command that the installed
  launcher reports for itself and that copy's interpreter
- **AND** the operator's environments, their selection record, leases and locks are unchanged afterwards, even
  when no operator process leases the selected environment.

#### Scenario: Hermes keeps installation state under its data root

- **WHEN** the installed Hermes resolves its committed dependency environment and managed tools from the data
  root of the configured Hermes home
- **THEN** AIGW observes the native client version and completes one bounded request from a disposable home
  outside the operator's native data roots
- **AND** Hermes keeps every lock, marker, and boot record of the probe in the named folder of the disposable
  home
- **AND** removing the disposable home leaves the operator's Hermes configuration, installation state, and
  launchers unchanged.

#### Scenario: Installation state cannot be shared

- **WHEN** the host refuses to copy the selected environment into the disposable home
- **THEN** verification fails before starting Hermes
- **AND** it does not provision another dependency environment, retry, or disclose private paths.

#### Scenario: Installed dependencies include native plugin members

- **WHEN** default or live named profiles contribute plugin or memory-provider members to the committed
  dependency environment
- **THEN** the copy carries those members as Hermes installed them, editable members still naming their
  sources, without copying credentials or profile configuration
- **AND** the inference probe disables plugin and memory-provider activation.

#### Scenario: Native launch effects cannot be isolated

- **WHEN** the installed launcher cannot report its runtime command, or reports one that is not a Hermes
  start-up command
- **THEN** AIGW refuses verification before starting the client
- **AND** it does not provision dependencies, modify client configuration, or claim readiness
- **AND** the refusal discloses no credential diagnostics.

#### Scenario: Required installation state is unavailable

- **WHEN** the configured installation records no selected environment, or records one that is missing or lies
  outside the installation, or two installations of one data root record the installed checkout
- **THEN** verification fails before starting Hermes and names Hermes's own repair as the remedy
- **AND** it does not repair, provision another dependency environment, retry, or disclose private paths.

#### Scenario: Start-up maintenance is owed to the operator

- **WHEN** the operator's checkout carries the marker of an unfinished dependency update or refresh, or the
  selected environment is older than a day and no operator process leases it
- **THEN** the probe neither repairs nor collects, and the marker, the environment, and its selection record are
  unchanged afterwards
- **AND** a checkout that a killed update left half-moved is restored only as every start of the installed
  Hermes restores it.

#### Scenario: The installed Hermes predates the named folder

- **WHEN** the checkout's install stamp records a release before the first that honours a named install-state
  folder, or records none
- **THEN** verification refuses before copying the environment and names Hermes's update as the remedy
- **AND** it starts no Hermes command but the launcher's report.

### Requirement: Hermes verification releases its gateway before deleting its home

Hermes verification SHALL bound the idle lifetime of the gateway its chat
starts, keep that gateway's host locks inside the verification home, and
delete the home only after observing that no process holds its gateway lock.
When the lock stays held after one native stop request, verification SHALL
retain the home, name it, and report incomplete verification.

#### Scenario: The verification gateway exits after the chat

- **WHEN** the verification chat returns and its gateway exits on idle
- **THEN** verification SHALL delete its home only after the gateway lock is
  free
- **AND** the operator's host lock directory SHALL remain untouched.

#### Scenario: The verification gateway outlives its idle bound

- **WHEN** the gateway lock is still held after the idle bound
- **THEN** verification SHALL request `hermes gateway stop` once with closed
  input for that home and wait again
- **AND** it SHALL send no signal to the gateway.

#### Scenario: The verification gateway keeps running

- **WHEN** the gateway lock is still held after the stop request
- **THEN** verification SHALL retain the home and name it in its error
- **AND** it SHALL NOT report completed verification.

### Requirement: Hermes verification waits for its gateway process to exit

Hermes verification SHALL delete its disposable home only after every gateway
that Hermes's own records place in it has ended: the free gateway lock, the
process that `gateway_state.json` records, and a launched gateway's lifecycle
record. A gateway that outlives the bound SHALL leave the home in place and
named in the error.

#### Scenario: The gateway releases its lock before it exits

- **WHEN** the gateway lock is free but the recorded gateway process still runs
- **THEN** verification SHALL wait for that process to exit before it deletes
  the home
- **AND** verification SHALL keep the home and name it in the error when the
  process outlives the bound.

#### Scenario: No gateway recorded a run

- **WHEN** the home has no gateway state file and no gateway launch log
- **THEN** the free gateway lock alone SHALL decide whether the home is deleted.

#### Scenario: A launched gateway is still starting

- **WHEN** verification ends while a gateway launched into its home has written
  its launch log but has not yet locked or recorded itself
- **THEN** verification SHALL keep the home until the gateway's lifecycle record
  shows it exited, or names a process that is gone
- **AND** if the bound passes first, verification SHALL retain the home and name
  it in an error that does not claim the gateway still runs.

### Requirement: A real Codex session proves the Codex client depth

At the `client` depth, AIGW SHALL check Codex by running Codex's program, as its declaration resolves, against one
synchronized Codex configuration that AIGW wrote. A direct HTTP request made by AIGW itself MUST NOT be accepted as
proof of the Codex client path.

#### Scenario: A synchronized Codex target is checked

- **WHEN** Codex is checked at the `client` depth with an available
  executable, a synchronized target and a usable provider Token
- **THEN** AIGW SHALL run that executable through its non-persistent execution
  surface with the selected target and model
- **AND** SHALL report the `client` depth only when the client's final
  response is exactly the bounded verification marker.

#### Scenario: Several synchronized Codex targets exist

- **WHEN** Codex has several synchronized targets
- **THEN** AIGW SHALL deterministically select one target for the live request
- **AND** SHALL NOT duplicate the quota-consuming request for equivalent
  targets.

#### Scenario: Codex verification identity is reported

- **WHEN** a Codex session succeeds
- **THEN** AIGW SHALL report the executable version and SHA-256 digest
  measured for that invocation
- **AND** SHALL NOT expose the provider's Token or model response content.

#### Scenario: Codex cannot run the selected model

- **WHEN** the executable is missing or incompatible, its client configuration
  is stale, authentication is unavailable, the request exceeds its bounded
  execution time, or the response marker is absent
- **THEN** the check SHALL fail with an actionable error scoped to that
  boundary
- **AND** a missing declared program SHALL stop the check at the `local` depth, before any request, with a repair
  that names `aigw client edit codex --program <path>`
- **AND** SHALL NOT write client configuration, operator sessions,
  conversation history, model metadata or external gateway state.

#### Scenario: Codex verification reclaims its owned resources

- **WHEN** the Codex client succeeds, fails, exits while its descendants run,
  is interrupted, or reaches its turn deadline
- **THEN** AIGW SHALL stop the client process tree it started and remove its
  verification workspace before returning
- **AND** SHALL leave unrelated processes and protected files unchanged.

### Requirement: Native warning symbols are diagnostics

A native diagnostic line whose first visible character is an explicit warning or error symbol, `⚠`, `✗`, `✖`, `✘` or
`❌`, SHALL count as a warning in every check that rejects explicit native warnings. Check marks, progress glyphs and
symbols inside a line SHALL NOT.

#### Scenario: Hermes reports an out-of-sync installation

- **WHEN** Hermes exits zero after printing a line that starts with `⚠`
- **THEN** the client-depth check SHALL report that line as a notice and SHALL NOT fail for it
- **AND** the verdict SHALL rest on the session's answer.

#### Scenario: A client prints ordinary progress

- **WHEN** a client prints `session_id:`, a `✓` result or a `↻` resume line
- **THEN** that line SHALL NOT be a warning.

### Requirement: Hermes verification proves the auxiliary slots that AIGW writes

When the selection has an auxiliary model, Hermes verification at the `client` depth SHALL make one bounded request
through Hermes's own auxiliary client for each auxiliary slot that AIGW writes, with the timeout that Hermes gives
that slot's task. It SHALL report the client depth only when each request reaches the route that AIGW wrote into its
slot, without falling back to another route, and returns the verification marker.

#### Scenario: Every written slot answers on its route

- **WHEN** AIGW writes the approval and compression slots and each route answers within its timeout
- **THEN** verification makes exactly one auxiliary request for each of those slots, after the chat probe and from
  its disposable home
- **AND** it reports the client depth with a scope that names the slots it proved.

#### Scenario: Hermes falls back to another route

- **WHEN** a written slot's route fails or exceeds Hermes's timeout for its task, and Hermes answers from another
  route
- **THEN** verification fails, naming the slot, the route that AIGW wrote, and that Hermes fell back
- **AND** it does not report the client depth.

#### Scenario: Hermes routes a slot elsewhere

- **WHEN** Hermes sends a written slot's request to a provider or model other than the one that AIGW wrote into it
- **THEN** verification fails, naming the slot, the route that AIGW wrote and the route that Hermes used.

#### Scenario: The auxiliary answer is missing or the request fails

- **WHEN** a written slot's request ends with an error on its own route, or its answer lacks the verification marker,
  or Hermes prints an explicit native warning while serving it
- **THEN** verification fails, naming the slot and the cause category, without the answer, the error text, the
  diagnostic, Token material or private paths.

#### Scenario: A slot's request outlives the verification bound

- **WHEN** a written slot's request does not end within verification's bound for one request
- **THEN** verification fails, naming the slot and the bound
- **AND** the disposable home is released as it is after the chat probe.

#### Scenario: The user set a slot

- **WHEN** the user set the title-generation slot and AIGW writes the other slots
- **THEN** verification makes no request for the title-generation slot
- **AND** its scope does not name that slot.

#### Scenario: No slot is AIGW's to prove

- **WHEN** the selection has no auxiliary model, or every slot is the user's or withheld
- **THEN** verification makes no auxiliary request
- **AND** its scope claims no auxiliary slot.

### Requirement: A client-depth check runs the client privately

A `client`-depth check SHALL run the real client privately, with a private
client configuration that reaches the operator's user-owned files without
copying or owning them.

#### Scenario: A client session leaves operator extensions out

- **WHEN** a `client`-depth check runs a real client
- **THEN** the client SHALL run in a private home or its native isolation mode
  without starting the operator's MCP servers, plugins, hooks, notifications or
  memory providers
- **AND** Codex's own memory work SHALL be off in that home, and each Codex
  turn SHALL run with approval disabled on its command line, so that an
  approval policy that asks a person does not decide the result, and no
  configuration file SHALL change
- **AND** an operator extension that cannot start or authorize there SHALL NOT
  decide the result
- **AND** for Hermes the private home SHALL name no MCP servers or shell hooks
  and carry no hook consent, and the operator's configuration SHALL stay
  unchanged.

#### Scenario: The operator's Codex catalog is not an absolute path

- **WHEN** the operator's own `model_catalog_json` is relative to the Codex
  configuration that names it
- **THEN** the private client configuration SHALL name that file by its
  absolute path, joined to the directory of that configuration
- **AND** the catalog and the operator's configuration SHALL stay unchanged,
  and AIGW SHALL NOT take ownership of the catalog.

#### Scenario: A client reports a warning or an error

- **WHEN** the session of Codex, Claude Code or Hermes succeeds but the client
  reports a warning or an error of its own
- **THEN** the check SHALL stop at the `client` depth with AIGW's own message,
  which SHALL carry none of the client's sentences
- **AND** for a configuration key that the client calls deprecated, written as
  a table in brackets and a name, the message SHALL name the key and the Fix
  SHALL be to remove it, unless the client also reports that it lacks the
  model's metadata, which the message then names instead
- **AND** with `--verbose` the text and the JSON output SHALL show the client's
  own lines: at most four, each of at most 300 characters, without the
  provider's Token and the known credential forms, in the text after AIGW's
  own lines
- **AND** without `--verbose` neither output SHALL carry them
- **AND** the Fix SHALL be one sentence and SHALL NOT be `aigw check`.

#### Scenario: AIGW does not accept a client's answer

- **WHEN** the client's answer lacks AIGW's marker or challenge, or a Hermes
  auxiliary probe reports a fallback, an exception, a route other than the one
  AIGW wrote, a missing marker, a native warning or no report
- **THEN** the check SHALL stop at the `client` depth with AIGW's own message,
  which SHALL carry none of the client's sentences
- **AND** with `--verbose` the text and the JSON output SHALL show the client's
  own lines under the same bounds and redaction as a client's warning, and
  without `--verbose` neither output SHALL carry them
- **AND** the answer, or the auxiliary probe's report line with the start of
  its answer and of an exception's text, SHALL come first, and only the
  client's lines SHALL carry that text.

#### Scenario: AIGW does not hold the session's credential

- **WHEN** such a client authenticates itself, or reads its Token through an
  external credential helper
- **THEN** neither output SHALL show the client's lines, with or without
  `--verbose`
- **AND** when AIGW names nothing to change, the Fix SHALL be to run the client
  itself with the same model.

### Requirement: A client's diagnostic fails only for configuration AIGW writes

The client-depth check SHALL fail on a native warning or error that names a configuration key AIGW writes for that
client, and SHALL NOT fail on any other. Each adapter SHALL declare the dotted configuration keys it writes,
computed from the structures that write them. Classification SHALL judge each diagnostic record on its own: an
owned key on any record fails, taking precedence over notices; the model-metadata warning fails only on a record
that names the selected model.

#### Scenario: A client deprecates a key AIGW does not write

- **WHEN** Codex reports `[features].multi_agent` as deprecated before a turn
- **THEN** the client-depth check SHALL NOT fail for it
- **AND** SHALL show the line as a notice with `--verbose`
- **AND** SHALL pass when the answer carries AIGW's marker.

#### Scenario: A client complains about a key AIGW writes

- **WHEN** a client's diagnostic names a key of the adapter's declaration
- **THEN** the client-depth check SHALL fail, naming that key and what to change
- **AND** AIGW's message SHALL carry none of the client's sentences.

#### Scenario: A diagnostic names something that is not a configuration key

- **WHEN** a diagnostic quotes a value, a sentence, or a provider's request field in backticks
- **THEN** it SHALL be a notice, not an owned-key failure.

#### Scenario: A diagnostic names another provider's table

- **WHEN** a diagnostic names a provider entry that AIGW does not write, such as `[model_providers.native].base_url`
- **THEN** it SHALL be a notice, not an owned-key failure
- **AND** the same SHALL hold for a field name alone, such as `base_url` or `wire_api`
- **AND** the declaration SHALL name each owned provider entry concretely, never with a wildcard.

#### Scenario: An adapter writes a key its declaration omits

- **WHEN** an adapter's projection writes a configuration key that its declaration does not name
- **THEN** that adapter's test SHALL fail.

#### Scenario: Another record names the selected model beside an unrelated warning

- **WHEN** one diagnostic record warns that metadata for another model fell back to fallback metadata, and a
  separate record names the selected model without the warning
- **THEN** the check SHALL classify the warning as a notice and SHALL NOT fail.

#### Scenario: An owned warning follows another model's warning

- **WHEN** a client warns about another model's metadata and then warns about a key AIGW writes
- **THEN** the check SHALL fail, naming that key.

#### Scenario: A diagnostic names a descendant of an owned key

- **WHEN** a diagnostic names `env.ANTHROPIC_BASE_URL.path` and the declaration holds `env.ANTHROPIC_BASE_URL`
- **THEN** the check SHALL fail and name `env.ANTHROPIC_BASE_URL`.

### Requirement: A diagnostic that names no owned key is a notice

A native warning or error that names no configuration key AIGW writes SHALL become a notice, and the verdict SHALL
rest on the session's answer. The notice SHALL be shown with `--verbose` and carried in the JSON document, bounded
and redacted as the report of a failed session is, with AIGW's own message naming none of the client's sentences.

#### Scenario: A reader asks for the notice

- **WHEN** a check passes with a notice and the reader runs it with `--verbose`
- **THEN** the output SHALL show the client's bounded, redacted lines
- **AND** the JSON document SHALL carry them in `clients[].notices`
- **AND** without `--verbose`, the text output SHALL omit them.

#### Scenario: A notice repeats every time

- **WHEN** a client prints the same warning on every session
- **THEN** the notice SHALL be reported on every check that runs one
- **AND** SHALL NOT change the verdict.
- **AND** the same warning printed more than once in one check SHALL be reported once.

#### Scenario: A session fails after it warned

- **WHEN** a client prints a notice and then its session fails
- **THEN** the check SHALL keep the notice beside the failure
- **AND** `--verbose` SHALL show the client's lines among the failing client's report.

#### Scenario: A client prints more warnings than a check keeps

- **WHEN** a client prints more distinct notices than the check keeps, one per turn
- **THEN** the check SHALL keep at most the number of lines a report may show, four
- **AND** SHALL NOT merge two different warnings into one.

### Requirement: Claude Code's primary check refuses a session that reports another model

A client-depth check of Claude Code on its primary route SHALL fail when the session reports a model other than the
selected upstream model, and SHALL pass that comparison when the session reports no model.

#### Scenario: The session reports the selected model

- **WHEN** Claude Code's session reports the selected upstream model
- **THEN** the check SHALL pass the model comparison.

#### Scenario: The session reports another model

- **WHEN** Claude Code's session reports a model other than the selected upstream model
- **THEN** the check SHALL fail, naming the reported model and the selected model.
