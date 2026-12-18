# projection-format Specification

## Purpose

Define how AIGW derives every client configuration file it writes from one
canonical configuration with a byte-stable text layout, and how it writes only
the native values that AIGW owns: conflicts are refused before any write, writes
are transactional and inspectable with matching provider Token delivery, and
recovery is verified.

## Requirements

### Requirement: Projected specifications follow canonical text layout

A projected OpenSpec specification SHALL end with exactly one newline and no
terminal blank line.

#### Scenario: Archive projection is verified

- **WHEN** an archived Change updates a canonical specification
- **THEN** the projected specification satisfies the repository text-layout rule

### Requirement: Generated projections have one canonical model

Generated client configuration, CI, release metadata, specifications, and other
reviewed text SHALL be deterministic projections of one named canonical model.
Repository validation SHALL regenerate or compare the projection and reject
semantic or byte-level drift.

#### Scenario: A generated projection is reviewed

- **WHEN** a projection differs from its canonical model
- **THEN** validation identifies the owning model and projection
- **AND** the projection is regenerated rather than independently patched.

#### Scenario: Equivalent output is rendered twice

- **WHEN** unchanged canonical input is rendered in the same supported toolchain
- **THEN** both outputs are byte-identical, end with one newline, contain no
  secret value, and use a stable readable ordering
- **AND** portable repository projections contain no operator-specific path
- **AND** a local client projection may contain the explicitly selected absolute
  executable or configuration path required by its native contract, without
  leaking that host input into the portable source.

### Requirement: Codex provider ownership follows TOML values

AIGW SHALL identify provider and authentication tables by their TOML values,
never by comment spans. One canonical rendering of complete owned values
SHALL define the projection hash; equivalent syntax SHALL preserve ownership,
while invalid, missing, unknown, or changed owned values fail before writing.
`requires_openai_auth` SHALL retain absent, true, or false identity until a
matching projection is reconciled to the selection; reading it SHALL NOT
enable it in a new projection.

#### Scenario: The native client edits another configuration table

- **WHEN** `codex mcp add` or `codex mcp remove` edits an isolated Codex Home
- **THEN** unchanged provider values remain valid without `aigw sync`
- **AND** synchronization and withdrawal preserve the client-owned MCP tables
- **AND** actual endpoint or authentication edits remain ownership conflicts.

#### Scenario: Upgrade retains a proven native authentication preference

- **WHEN** an installed predecessor left `requires_openai_auth` in its owned
  provider table
- **THEN** the current parser reconstructs the same recorded provider identity
- **AND** synchronization installs the current authentication projection
- **AND** a user change to that preference fails before any file is written.

### Requirement: Codex scheduler edits follow native table boundaries

AIGW SHALL identify scheduler tables and assignments by their TOML meaning.
Header-like text in strings and same-named keys in other tables SHALL
remain untouched. Quoted table and key names, comments, and supported integer
spellings SHALL resolve to the same scheduler values. Withdrawal SHALL restore
recorded scheduler values without removing ownership-like text elsewhere.

#### Scenario: User instructions contain example scheduler settings

- **WHEN** a multiline user string contains scheduler-looking tables and keys
- **THEN** projection changes only the real scheduler tables
- **AND** an independent native TOML decode observes the configured limits
- **AND** withdrawal preserves the instruction string and neighboring profiles.

#### Scenario: Equivalent table and integer spellings

- **WHEN** the user quotes table or key names, annotates a table header, or uses
  a supported signed, hexadecimal, or underscore-separated integer
- **THEN** capture records the actual scheduler value
- **AND** projection, validation, and withdrawal agree on that semantic scope.

### Requirement: Claude model preference and connection ownership are distinct

AIGW SHALL accept Claude Code's native model preference only when its sidecar
proves a model-only edit to an owned connection. Sync SHALL preserve it while
the selected model and credential scope are unchanged; otherwise it SHALL
reproject the selected model. External connection edits remain conflicts.
Inspection SHALL distinguish native preference from upstream model proof, and
compensation SHALL preserve observed bytes.

#### Scenario: A client rewrites equivalent JSON string escapes

- **WHEN** the client escapes slashes or Unicode without changing managed values
- **THEN** ownership verification accepts the unchanged values
- **AND** readiness remains valid and synchronization performs no writes to
  settings or ownership state merely to normalize JSON spelling
- **AND** a real projection change still compensates to the exact observed bytes.

#### Scenario: The user changes or removes the projected model

- **WHEN** the previous model reconstructs the recorded managed hash
- **THEN** synchronization of an unchanged connection performs no write and
  preserves the user's model preference, including absence
- **AND** preview reports an already converged client configuration file
  without writing any file
- **AND** withdrawal preserves the user's later model preference, including absence.

#### Scenario: AIGW changes only the credential helper executable

- **WHEN** the previous model reconstructs the recorded managed hash and the
  selected model and its provider and endpoint credential scope remain
  unchanged
- **THEN** AIGW projects the new helper without replacing the native model
- **AND** inspection still identifies the model as a native preference
- **AND** rollback restores the exact observed settings and
  sidecar bytes.

#### Scenario: AIGW changes the selected connection

- **WHEN** the selected model, its provider, or the endpoint changes
- **THEN** projection uses the selected model rather than carrying a native
  preference across a different credential scope.

#### Scenario: Read-only inspection sees a model-only preference

- **WHEN** the sidecar hash is reproduced by substituting only the previously
  selected model for the user's current top-level model
- **THEN** inspection accepts the AIGW-owned endpoint and credential helper
  without changing settings, sidecar bytes, or the user's model
- **AND** it identifies the model as a native preference rather than treating
  its spelling as a proven upstream wire model
- **AND** a changed selected model or credential scope reprojects the selected
  model.

#### Scenario: A model edit accompanies a connection or credential edit

- **WHEN** substituting only the previous model cannot reproduce the managed hash
- **THEN** synchronization rejects the conflict without adopting the changed fields.

#### Scenario: The first setup after an upgrade meets a model preference

- **WHEN** AIGW holds no earlier model for Claude Code and substituting the
  model of the new selection for the user's current top-level model, including
  its absence, reproduces the managed hash that an earlier release recorded
- **THEN** setup SHALL accept the edit as the user's model preference and
  project the connection
- **AND** it SHALL keep that preference only when the new selection keeps the
  provider and endpoint for which the earlier release projected the credential
  helper, and otherwise SHALL project the selected model
- **AND** any other change to the managed values SHALL stay a conflict.

### Requirement: Projection conflicts are rejected before configuration writes

The synchronization transaction SHALL preflight every participating client
before persisting configuration, backup, or verified snapshot changes. A
forwarding selection SHALL share the same configuration snapshot, backup,
verified snapshot and compensation boundary without changing what credential
readers decode. Failures after actual writes SHALL compensate only captured
owned postimages, never re-run an inverse reconciliation against the same
rejected state.

#### Scenario: Preflight finds a conflicting client projection

- **WHEN** a client rejects the planned transition
- **THEN** configuration and client files remain unchanged
- **AND** the result reports preflight rejection, not a rollback attempt.

#### Scenario: An applied transition is compensated

- **WHEN** a later write fails after a projection was applied
- **THEN** compensation restores the exact observed preimage, including user edits
- **AND** a concurrent edit to the postimage is preserved and reported as a conflict.

#### Scenario: One owned file conflicts during compensation

- **WHEN** an external writer changes one file after AIGW applied a transition
- **THEN** compensation preserves that file and restores every independent file
  that still matches AIGW's postimage
- **AND** configuration, backup, verified snapshot and client sidecar cleanup do
  not stop at the first conflict
- **AND** all encountered causes remain identifiable in the returned error.

#### Scenario: A retained credential reader observes forwarding

- **WHEN** the installed program selects a forwarding destination for a client
- **THEN** a retained credential reader SHALL still decode the configuration
  that it reads, including one restored from the verified snapshot, and
  resolve the same provider credential identity
- **AND** the destination SHALL follow that provider's own Responses endpoint.

#### Scenario: Forwarding changes during verification or commit

- **WHEN** forwarding state no longer matches the captured preimage
- **THEN** AIGW SHALL reject the stale commit or verified snapshot
- **AND** SHALL preserve the newer state and restore only the unchanged files
  that its failed attempt owns.

### Requirement: Transactional and inspectable projection

AIGW SHALL atomically prepare and validate selected client targets, mutate only
owned projections, compensate failures only while postimages remain
transaction-owned, and expose credential-free, side-effect-free dry runs. For a
Codex model whose family, not its ID, is in Codex's bundled table, it SHALL
derive an alias of that family's entry bound to client version and digest,
preserve the wire model ID, and update all three
atomically. Foreign or user-authored catalogs MUST remain untouched.

#### Scenario: Multi-target projection fails

- **WHEN** any selected target cannot be prepared or committed
- **THEN** AIGW SHALL report failure and restore only artifacts whose postimage
  still belongs to the failing transaction

#### Scenario: Inspect a dry run

- **WHEN** an operator runs synchronization in dry-run JSON mode
- **THEN** AIGW SHALL return the target and action plan without a credential or
  client-lifecycle side effect

#### Scenario: A provider prefixes a known Codex model

- **WHEN** the client's own bundled model table holds the selected model's
  family but not its ID
- **THEN** the table that AIGW projects SHALL hold an alias named with the
  model's ID, whose metadata is the family's entry apart from the two
  window fields and whose display name is the model's AIGW label without its
  provider
- **AND** no two entries of the projected table SHALL share a display name,
  ignoring case: a name that the table shows SHALL be followed by the model's
  ID in parentheses, and a table that shows that too SHALL get no alias
- **AND** AIGW SHALL NOT take metadata from a suffix or prefix of the model ID,
  so a model whose family is not in the table SHALL get no alias
- **AND** the provider SHALL continue receiving the original selected model ID.

#### Scenario: Client identity or catalog ownership is not provable

- **WHEN** the installed client changes, generation fails, the managed bytes
  drift, or a foreign catalog occupies the managed path
- **THEN** AIGW SHALL refuse unsafe reuse, adoption, overwrite, or deletion
- **AND** SHALL preserve user-owned state.

#### Scenario: A real client qualifies the projection

- **WHEN** a contributor runs the tracked catalog verification command
- **THEN** it SHALL use the client's public model-catalog command surface
- **AND** SHALL record the exact client version and executable digest
- **AND** SHALL prove that the entry which describes the model is present in
  the effective catalog
- **AND** SHALL prove that this entry's metadata, except `slug`, `display_name`
  and the two window fields, equals the bundled base metadata: the family's for
  an alias, the model's own for a model that is itself an entry
- **AND** SHALL take the declared context window as input, prove that the
  effective entry carries it in both window fields, and record the two numbers
  that it read
- **AND** for an alias SHALL take its display name as input, prove that no
  other entry of the effective catalog shows it, and prove that the bundled
  catalog did not already contain that alias
- **AND** SHALL prove that the effective catalog lists that entry and no other,
  and hides every entry that the projection hid
- **AND** SHALL prove an unrelated unknown entry remains absent
- **AND** SHALL send no model request and alter no persistent Codex home.

#### Scenario: The client no longer exposes a compatible catalog surface

- **WHEN** the installed client rejects the command or returns an invalid catalog
- **THEN** verification SHALL fail explicitly
- **AND** SHALL NOT substitute prompt shape, item counts, private debug settings,
  or a locally maintained model schema.

### Requirement: Client projection failure reports verified recovery state

A failed client projection or credential entrypoint finalization after a commit SHALL report whether the
configuration was restored and what became of each client file it touched. Human and JSON output SHALL share that
outcome and fix, naming only a failed client file as `~/…` or as configured outside the home directory and no other
path, credential or internal error. The configuration counts as restored when its file holds the recorded preimage,
even if its backup or checkpoint failed.

#### Scenario: Configuration was restored after projection failure

- **WHEN** a client file rejects the projection and the configuration snapshot is restored - **THEN** the error SHALL
  say that the configuration was restored and what became of each client file it touched - **AND** its fix SHALL act
  on the failed file's cause and then run the same command again.

#### Scenario: Configuration restoration is incomplete

- **WHEN** a client projection fails and restoring the configuration fails - **THEN** the error SHALL report
  incomplete restoration rather than claim a successful rollback - **AND** its fix SHALL be `aigw check --depth
local`, which inspects the configuration and client files without a request, not the same command again.

#### Scenario: Only the backup or verified checkpoint fails to restore

- **WHEN** a client projection fails, the configuration file itself is restored and the backup or verified checkpoint
  beside it is not - **THEN** the error SHALL report the configuration as restored and name the recovery file that was
  not restored - **AND** it SHALL NOT report a configuration holding its recorded preimage as un-restored.

#### Scenario: Credential entrypoint finalization fails after projection

- **WHEN** client projection succeeds but its credential entrypoint fails finalization and compensation is attempted -
  **THEN** the error SHALL report the observed configuration restoration result - **AND** failed client or entrypoint
  compensation SHALL not conceal that result - **AND** public output SHALL name the failed file only as the
  requirement allows.

### Requirement: Claude Desktop keeps its own profile settings

AIGW SHALL judge its Claude Desktop profile by its managed meaning: the
selected gateway, credential helper and arguments, models and tool search,
and AIGW's fixed Chat, Cowork, Code, model-discovery, credential-kind and
authentication settings. A managed setting that the profile omits SHALL take
Claude Desktop's documented default. Every other profile key SHALL belong to
Claude Desktop and SHALL survive AIGW projections.

#### Scenario: Claude Desktop re-saves the profile

- **WHEN** Claude Desktop saves the AIGW profile with its own encoding,
  without settings that equal its defaults, and with its own settings added
- **THEN** synchronization SHALL treat the profile as unchanged and keep its
  bytes
- **AND** status SHALL report Claude Desktop as ready.

#### Scenario: A projection changes AIGW's values

- **WHEN** a model or credential reader change projects new values into a
  profile that holds Claude Desktop's own settings
- **THEN** the managed settings SHALL take the new values
- **AND** Claude Desktop's own settings SHALL remain unchanged.

#### Scenario: A managed setting was changed outside AIGW

- **WHEN** the profile's managed meaning differs from AIGW's record
- **THEN** synchronization SHALL refuse without writing any file
- **AND** the refusal SHALL name each changed managed setting it can identify
  and how to restore AIGW's values.

#### Scenario: An earlier AIGW release reads the record

- **WHEN** this release has recorded ownership of an unchanged profile
- **THEN** an earlier release that reads the ownership record SHALL accept the
  profile.

### Requirement: An outside edit to managed client settings has one recovery action

When AIGW refuses because AIGW-managed settings of any client were changed
outside AIGW, other than a client's own model selection, which
`client-chosen-model` owns, every surface that reports the refusal, including
errors, `check` and `status`,
SHALL give the same next action: undo the outside edit, then run `aigw sync`,
or, before a configuration exists, the refused `aigw setup` again. AIGW SHALL
NOT advise a command that refuses on the same state, overwrite the edit, or
relax the guard.

#### Scenario: Retry budgets were edited outside AIGW

- **WHEN** the operator changed managed Codex retry budgets outside AIGW
- **THEN** `use --dry-run`, `client edit --dry-run`, `sync --dry-run`, `sync`,
  `check` and `status` SHALL report the same next action
- **AND** none of them SHALL advise `aigw check` or `aigw sync` alone
- **AND** client files and owned state SHALL stay unchanged.

#### Scenario: The outside edit is undone

- **WHEN** the operator restores AIGW's values and runs `aigw sync`
- **THEN** synchronization SHALL succeed and `check` SHALL report no drift.

#### Scenario: No configuration exists yet

- **WHEN** `aigw setup` refuses an outside edit in a home without `aigw.toml`
- **THEN** its next action SHALL be to undo the edit and run that `aigw setup`
  again, never `aigw sync`, which refuses without a configuration.

### Requirement: Credential commands match a provider endpoint

Codex SHALL receive one provider table, AIGW's own `aigw` provider, which SHALL authenticate through the absolute AIGW
command, whose fingerprint names its client, provider and endpoint. The command SHALL return the Token when that
fingerprint matches an enabled client, a configured provider and an endpoint of one of that provider's models, and
SHALL check no selection; `credential-continuity`'s frozen view owns this. AIGW SHALL neither invoke native login nor
change client credentials.

#### Scenario: A Codex provider uses a provider Token

- **WHEN** AIGW synchronizes Codex's provider table
- **THEN** the table SHALL be named `aigw` and declare `wire_api = "responses"`
- **AND** its auth command invokes the absolute AIGW executable with
  `credential codex <fingerprint>`
- **AND** no Token value is copied into client files.

#### Scenario: Return to the default provider

- **GIVEN** AIGW's record of a Codex configuration file names a provider table other than `aigw`, which an earlier
  release wrote for an explicit `model_provider`
- **WHEN** AIGW next synchronizes Codex
- **THEN** that table SHALL be removed in the same transaction that writes the `aigw` table
- **AND** Codex SHALL authenticate through the `aigw` table's credential command.

#### Scenario: A running session outlives its client's move

- **GIVEN** a running session holds the credential command of one provider
- **WHEN** its client selects a model of another provider, and the first
  provider still has a model on that endpoint
- **THEN** the command SHALL keep returning the first provider's Token.

#### Scenario: A retained command matches no provider endpoint

- **WHEN** a credential command's fingerprint matches no configured provider and
  endpoint of one of that provider's models
- **THEN** it returns a synchronization and reload instruction
- **AND** reads no Token and writes no credential bytes to standard output.

#### Scenario: Model or label changes without a credential-identity change

- **WHEN** only the selected model of the same provider and endpoint, or its
  label, changes
- **THEN** the existing fingerprint still matches
- **AND** the command reads the same provider's current Token
- **AND** naming and catalog selection SHALL NOT alter credential ownership.

#### Scenario: Multiple Codex homes use the same provider Token

- **WHEN** setup discovers multiple supported, AIGW-owned Codex targets
- **THEN** it writes the matching credential command into each target
- **AND** reads or stores only the selected provider's Token
- **AND** leaves client-owned credentials unchanged.

### Requirement: Previews name each client configuration file

Each client SHALL declare the identity of every configuration file that it
plans to write. A preview from `aigw sync --dry-run`, or from the `--dry-run`
of another command that writes client files, SHALL report each client
configuration file that the write would change, with that identity and any
credential reader that it would install, in human and JSON output, naming
models as `provider/model`.

#### Scenario: Preview sync for every supported client

- **WHEN** `aigw sync --dry-run --json` plans changes for Claude Code, Claude
  Desktop, Codex and Hermes
- **THEN** their `surface_id` values SHALL be `claude-settings`,
  `claude-desktop-config-library`, the identity of the Codex target's home and
  `hermes-home-default`
- **AND** no file SHALL report the identity of another client.

#### Scenario: Preview a selection

- **WHEN** `aigw use codex dmxapi/gpt-6.1-sol --dry-run` runs
- **THEN** its human output SHALL name Codex's configuration file and
  `dmxapi/gpt-6.1-sol`
- **AND** SHALL NOT name an Account, a Route, a projection or a binding.

### Requirement: Sync converges every enabled client

`aigw sync` SHALL be the one command that rediscovers installed clients and
converges each enabled client's configuration files with `aigw.toml`. It SHALL
write a client configuration file only when the file differs from what AIGW
would write, and its preview SHALL report the same changes without writing.

#### Scenario: A client is discovered after its selection

- **WHEN** a client with a selection was installed after the last `aigw sync`
- **THEN** `aigw sync` SHALL discover it and write AIGW's values into its
  configuration file
- **AND** `aigw sync --dry-run` SHALL report that change without writing.

#### Scenario: Every client configuration file already matches

- **WHEN** every client configuration file already holds what AIGW would write
- **THEN** `aigw sync` SHALL write no client configuration file
- **AND** its preview SHALL report no change to them.

### Requirement: Codex model choices respect TOML scope and literal identity

AIGW SHALL read Codex root model, provider, and catalog selections by their TOML
meaning. Projection and withdrawal SHALL preserve unrelated
bytes, including quoted, multiline, dotted, and named-profile keys and arrays
of tables. Replacement values SHALL be literal, never regex substitutions.
Invalid or ambiguous selections SHALL fail before writes. Root ownership SHALL
require the attributed sidecar and recorded semantic values; decorative
comments alone do not grant authority.

#### Scenario: Project and withdraw a literal model selection

- **WHEN** the original root selection uses quoted keys, multiline values, or
  comments and the selected model contains dollar signs, quotes, or backslashes
- **THEN** projection retains the exact selected value
- **AND** withdrawal restores the recorded original selection source
- **AND** named-profile settings remain unchanged through both operations.

#### Scenario: Root and named-profile catalogs coexist

- **WHEN** a named profile has its own catalog and the selected root model
  needs a proven catalog projection
- **THEN** AIGW projects only the root reference and its owned catalog
- **AND** withdrawal removes only those owned outputs.

#### Scenario: A selection cannot be represented safely

- **WHEN** a selection is malformed, ambiguous, invalid UTF-8, or contains an
  inadmissible control character
- **THEN** the operation reports the input error without normalizing it into a
  different model or applying configuration writes.

#### Scenario: The native client removes decorative ownership comments

- **GIVEN** the attributed sidecar, provider values, scheduler values, and
  catalog still match the last AIGW projection
- **WHEN** the native client rewrites the root provider and model assignments
  without their decorative ownership comments
- **THEN** inspection SHALL accept unchanged semantic values
- **AND** synchronization SHALL restore the canonical comments without changing
  unrelated client configuration.

#### Scenario: A root selection changes outside an explicit selection

- **WHEN** the root provider or model value no longer matches the attributed
  AIGW projection
- **THEN** a command that writes Codex's files, unless it follows a model-only
  change that `client-chosen-model` admits, SHALL reject the conflict before
  writing configuration, sidecar, catalog, or credential state
- **AND** `aigw check --depth client` MAY replace the values only in its
  private copy
- **AND** an explicit `aigw use` MAY replace the root values only after the
  provider block, scheduler, catalog, and sidecar still prove the existing
  AIGW projection.

### Requirement: A Hermes configuration keeps what AIGW does not own

When AIGW writes Hermes's configuration file, it SHALL change only the model selection, the providers that it owns and
the auxiliary slots that capability `auxiliary-models` gives it. Every other key, and anchors, aliases and merge keys
outside those values, SHALL round-trip unchanged with order and quoting, and no value SHALL wrap. A merge key or
anchor on a value AIGW must rewrite SHALL be refused with a reason naming it. The ownership record SHALL keep one form
across YAML library changes.

#### Scenario: The operator's file holds quoted strings, block scalars and long values

- **WHEN** AIGW projects its providers into a Hermes configuration whose other keys carry quoted strings, block
  scalars and values longer than 80 characters - **THEN** those keys keep their values, their order and their quoting
  - **AND** no value is wrapped onto a second line.

#### Scenario: A block scalar keeps its value

- **WHEN** AIGW projects its providers into a Hermes configuration that holds a folded block scalar which keeps its
  final line breaks, a folded block scalar with a more-indented line, or a literal block scalar with trailing spaces -
  **THEN** the scalar's value is unchanged after the projection and after its withdrawal.

#### Scenario: The ownership record is written by a later build

- **WHEN** a build of AIGW with another release of its YAML library writes the record of the model selection that it
  replaced - **THEN** the record has the bytes that the earlier build wrote for the same file - **AND** the earlier
  build reads it.

#### Scenario: An auxiliary block keeps the keys that AIGW does not write

- **WHEN** AIGW writes `provider` and `model` into an auxiliary block that also holds `timeout`, `extra_body` and
  `reasoning_effort` - **THEN** those keys keep their values, their order and their quoting.

#### Scenario: Anchors, aliases and merge keys in the Hermes file

- **WHEN** AIGW writes a Hermes configuration that defines an anchor, refers to it through an alias outside the values
  AIGW owns, and inherits keys through a merge key - **THEN** every value outside the values AIGW owns SHALL keep its
  value and every alias SHALL read what it read before - **AND** a merge key or anchor on a value AIGW must write
  SHALL be refused with a reason naming it.

### Requirement: Codex's model table carries the selected model's declared context window

In the model table that AIGW projects for Codex, the entry that describes each listed model, its alias or its own
entry, SHALL carry that model's declared context window as its `context_window` and `max_context_window`. Every other
field of a bundled entry except its visibility SHALL stay as the client's table has it. For each Codex target, `aigw check codex` SHALL report the window that Codex is given, or why AIGW gives it none.

#### Scenario: An alias carries the declared window

- **GIVEN** the client's bundled table holds the selected model's family but not its ID
- **WHEN** AIGW projects Codex's files
- **THEN** the alias that AIGW adds for the model SHALL carry the declared window in both fields
- **AND** the family's own entry SHALL keep the client's window fields.

#### Scenario: The selected model is an entry of the client's table

- **WHEN** the selected model's ID is itself an entry of the client's bundled table
- **THEN** that entry's two window fields SHALL be the model's declared context window
- **AND** no other field of the entry SHALL change.

#### Scenario: A check reports the window that Codex is given

- **GIVEN** the table that AIGW wrote for a Codex target holds an entry for the selected model
- **WHEN** `aigw check codex` runs
- **THEN** a check of its own SHALL pass and report that entry's context window
- **AND** it SHALL name the target as the other local checks of that target do.

#### Scenario: A check finds a window other than the declared one

- **GIVEN** the table that AIGW wrote for a Codex target holds an entry for the selected model whose
  `context_window` or `max_context_window` is not the model's declared context window
- **WHEN** `aigw check codex` runs
- **THEN** the check of its own SHALL fail and report both fields as the table carries them beside the declared window
- **AND** its repair SHALL be `aigw sync`, which writes the table again.

#### Scenario: The client's table does not hold the model's family

- **WHEN** the selected model's family is not in the client's bundled table
- **THEN** AIGW SHALL project the table without an entry for the model
- **AND** `aigw check codex` SHALL report, in a check of its own that passes, that Codex's table has no entry for the
  model's family, so Codex chooses the window itself whatever the model declares.

#### Scenario: AIGW writes no table for a Codex target

- **WHEN** a Codex target's configuration names a `model_catalog_json` that AIGW did not write
- **THEN** AIGW SHALL write no table for that target
- **AND** `aigw check codex` SHALL report, in a check of its own that passes, that Codex is not given the declared
  window, with that reason.

#### Scenario: The declared window of the selected model changes

- **WHEN** `aigw model edit` changes the declared window of the model that Codex selects
- **THEN** the command SHALL rewrite Codex's table with the new window
- **AND** `aigw sync --dry-run` afterwards SHALL plan no change.

### Requirement: Codex's model table names the program that produced it

AIGW's record of a Codex model table SHALL name the program that produced it: its path as resolved, the SHA-256 of its
file and the version that its package manifest declares, when one is readable. `aigw check --depth local` SHALL
compare that program with the one that Codex's declaration resolves to now by path, digest and manifest version,
running no program while they agree, and SHALL fail with repair `aigw sync` on any difference that a sync can repair.

#### Scenario: Sync records the producer

- **WHEN** `aigw sync` writes Codex's model table
- **THEN** AIGW's record SHALL name the resolved path, the SHA-256 and the package manifest's version of the program
  that produced the table.

#### Scenario: The program changes in place

- **GIVEN** a model table that Codex's program produced
- **WHEN** the file at the program's path is replaced by other bytes
- **THEN** `aigw check --depth local` SHALL fail, saying that the table came from another program, with repair
  `aigw sync`
- **AND** the check SHALL run no program but the read-only probes that tell whether a sync can produce a table.

#### Scenario: Another program is configured

- **WHEN** the path that Codex's declaration resolves to is not the one that AIGW's record names
- **THEN** `aigw check --depth local` SHALL fail with repair `aigw sync`.

#### Scenario: A launcher keeps its bytes while its package changes

- **GIVEN** the package manifest of Codex's program declared the version that AIGW's record holds
- **WHEN** the manifest declares another version while the program's file keeps its bytes
- **THEN** `aigw check --depth local` SHALL fail with repair `aigw sync`.

#### Scenario: A program without a manifest

- **WHEN** no package manifest of Codex's program is readable
- **THEN** `aigw check --depth local` SHALL compare the program by path and digest only.

#### Scenario: A record names no producer

- **WHEN** AIGW's record of a Codex model table names no producing program, as a record of an earlier release does
- **THEN** `aigw check --depth local` SHALL fail with repair `aigw sync`
- **AND** the next `aigw sync` SHALL write the producer into the record.

#### Scenario: The editor installs a newer version of Codex's extension

- **GIVEN** Codex declares `extensions`, and a sync wrote its model table with the program of the highest version then
  installed
- **WHEN** the editor installs a higher version
- **THEN** `aigw check --depth local` SHALL fail with repair `aigw sync`
- **AND** the next `aigw sync` SHALL write the table with the new version's program and name it in the record.
