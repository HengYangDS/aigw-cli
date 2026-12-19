# secret-storage Specification

## Purpose

Define secure, deterministic storage of provider Tokens and balance credentials
that remains usable across supported operating systems without making a native
credential service a continuous runtime prerequisite.

## Requirements

### Requirement: File persistence is owner-only and atomic

The file backend SHALL use a verified owning directory and regular Token
files, with guarded same-directory replacement, and SHALL enforce current-user
ownership, owner-only modes and link-count restrictions.

#### Scenario: Fresh file store

- **WHEN** AIGW first persists a Token in the file backend
- **THEN** AIGW SHALL require directory mode `0700` and Token file mode `0600`

#### Scenario: Unsafe storage object

- **WHEN** the file backend detects an invalid root, a nonregular Token
  file or a path-identity change
- **THEN** AIGW SHALL fail before returning or changing Token material
- **AND** AIGW SHALL also reject symbolic or multiply linked files,
  unsafe modes and foreign ownership

### Requirement: Credential availability is observable without disclosure

AIGW SHALL observe whether a provider's Token or balance credential is present
without retrieving its secret value. The observation SHALL distinguish present,
absent, and backend failure; it SHALL NOT report a backend failure as absence.
One command SHALL ask the credential backend for each fact of a credential's
availability once, and again only after the command itself changes that
credential.

#### Scenario: Read-only journey observes a present credential

- **WHEN** status, setup, sync, local checks, provider and model listings, or
  client configuration logic needs only credential availability
- **THEN** AIGW queries credential metadata without retrieving the value
- **AND** does not initiate authentication or credential mutation

#### Scenario: Credential backend observation fails

- **WHEN** the selected credential backend cannot determine availability
- **THEN** AIGW reports the backend failure
- **AND** does not describe the credential as missing

#### Scenario: Authentication needs the credential value

- **WHEN** AIGW performs an explicit provider or client authentication action
- **THEN** it retrieves the credential value from the same selected backend
- **AND** no availability cache or alternate backend becomes authoritative

#### Scenario: One command needs a credential's availability more than once

- **WHEN** one command needs the availability of the same Token or the same
  balance credential for its admission, its preview, its change and its next
  step
- **THEN** it asks the credential backend for each fact once
- **AND** it asks again after the command itself stores or removes that
  credential
- **AND** naming the environment variables that the read-only environment
  backend sees set reads the process's own environment and is outside this
  rule.

#### Scenario: A command undoes the Token that it stored

- **WHEN** a command stores a Token, a later step fails, and the command
  removes that Token again
- **THEN** what the command reports afterwards rests on an observation made
  after the removal, on every credential backend
- **AND** `aigw use` states that the Token that was entered was not kept.

### Requirement: Explicit Token input is complete and scoped

Input that `--token-stdin` or `--balance-token-stdin` reads without a terminal
SHALL be one complete value through EOF within 64 KiB, preserving visible ASCII
except one terminal LF or CRLF. Malformed, incomplete, multiline, or ambiguous
input SHALL fail before credential, configuration, or network effects. Each
operation SHALL resolve the one provider that receives the value before reading
it and use it as given; a one-time Token SHALL never be stored.

#### Scenario: Complete Token arrives in multiple pipe writes

- **WHEN** the Token arrives in fragments and the producer later closes stdin
- **THEN** the operation uses the complete Token only after EOF
- **AND** a read failure after a first line fails rather than admitting that line.

#### Scenario: Input contains an extra line or injected header

- **WHEN** input contains embedded CR, LF, NUL, whitespace, non-ASCII characters,
  more than one final line ending, or exceeds the byte budget
- **THEN** the operation rejects it before using the credential or making HTTP
  requests and does not expose the input in its diagnostic.

#### Scenario: Endpoint test consumes an explicitly supplied Token

- **WHEN** `aigw check` receives a one-time Token through `--token-stdin`, as
  "Checking a named model leaves every selection unchanged" in
  `model-selection` admits it
- **THEN** AIGW SHALL use that Token only for that check
- **AND** it SHALL neither read the stored Token nor store the one-time Token.

#### Scenario: Ephemeral input lacks an unambiguous credential owner

- **WHEN** a `--token-stdin` operation does not resolve exactly one provider
  whose Token AIGW would send, such as a check of a client that uses its own
  authentication
- **THEN** it fails before stdin consumption, credential access or HTTP.

#### Scenario: A native broker returns macOS storage bytes

- **WHEN** standard input carries a Token in the go-keyring-base64 storage
  envelope that a native broker returned
- **THEN** AIGW uses those bytes as the raw Token and never decodes them, so a
  broker that reads the native store decodes its envelope itself
- **AND** no flag selects another input encoding.

### Requirement: Authenticated probes stay at the selected endpoint

Token validation, `aigw check` requests and balance probes SHALL share one
request execution boundary that does not follow HTTP redirects or mutate the
caller's native HTTP client. A redirect SHALL NOT establish successful
authentication or a healthy balance result.

#### Scenario: An authenticated endpoint redirects to another origin

- **WHEN** the selected endpoint returns an HTTP redirect
- **THEN** the probe returns that response without contacting its destination
- **AND** the result reports the redirect rather than success at another origin.

#### Scenario: Provider-account JSON observation is incomplete

- **WHEN** a balance response exceeds its byte budget, contains extra JSON
  content, or fails while reading or closing
- **THEN** the balance probe fails without reporting a balance
- **AND** original read and close failures remain inspectable.

#### Scenario: Provider-account pagination exhausts its budget

- **WHEN** every permitted search page remains full
- **THEN** the balance probe reports an incomplete search
- **AND** does not claim the selected Token is absent.

### Requirement: Credential backend state is explicit and portable

AIGW SHALL expose backend selection, availability, mutability, persistence, and
recovery without reading secrets. Interface capability SHALL NOT prove host
authorization. Automatic selection SHALL be deterministic and never cross-read
a backend. Observation and reads SHALL NOT persist a new selection; the first
mutation SHALL persist it before credential effects, and later mutations SHALL
revalidate it. Inspection SHALL use current metadata; conflicts SHALL NOT
silently switch backend.

#### Scenario: Native credential storage is usable

- **WHEN** an unrecorded automatic selection admits a native backend through
  non-interactive metadata observation and a credential mutation is requested
- **THEN** automatic selection records that native backend before changing the
  credential
- **AND** later commands reuse it without opening an access prompt merely to
  test presence.

#### Scenario: Native credential storage is unavailable

- **WHEN** automatic selection proves the native service unavailable during a
  credential mutation
- **THEN** AIGW records the declared platform-safe fallback before changing the
  credential, or reports that no writable backend is available
- **AND** the result names the exact recovery action without repeated prompts.

#### Scenario: Read-only access resolves an unrecorded backend

- **WHEN** a read-only command or credential read resolves an automatic backend
  that has not yet been persisted
- **THEN** it may use that backend for the current invocation
- **AND** the backend-selection state remains absent.

#### Scenario: Environment credentials are selected

- **WHEN** the operator explicitly selects environment-backed credentials
- **THEN** setup, sync, check, and client helpers read the documented variables
  consistently
- **AND** every credential mutation reports that the backend is read-only.

#### Scenario: Selection metadata changes after inspection

- **WHEN** an invocation inspects again after another writer adds, removes or
  changes its persisted backend choice
- **THEN** a matching choice is reported as persisted and an absent choice as
  deferred; a different or invalid choice produces an unavailable result
- **AND** inspection preserves that metadata, does not probe another backend
  and does not read credential values.

#### Scenario: The backend choice changes after an earlier mutation

- **WHEN** an invocation has already written a credential and the persisted
  backend choice subsequently names a different or invalid backend
- **THEN** its next credential mutation stops before touching the credential
- **AND** preserves both the credential and the externally changed choice.

#### Scenario: The persisted choice is removed between mutations

- **WHEN** a later credential mutation finds the persisted backend choice absent
- **THEN** it persists the resolved backend again before changing the credential.

### Requirement: Credential compensation is postimage-guarded

A failed credential mutation that became externally visible SHALL restore the exact preimage only while compensation
observes AIGW's own postimage. If compensation observes another writer's state, AIGW SHALL preserve it and report that
compensation was not applied. Successful cleanup SHALL leave no owned temporary file or partial Token; cleanup failure
SHALL retain the exact owned resource and original failure without claiming restoration.

#### Scenario: Durable replacement or deletion fails

- **WHEN** AIGW changes a credential slot but cannot prove the change durable
- **THEN** it applies guarded restoration of the exact preimage and cleanup of
  files owned by that attempt
- **AND** successful recovery restores the preimage and leaves no owned staging
  residue; failure reports the unresolved resource and every retained cause.

#### Scenario: The credential changes before compensation

- **WHEN** the current slot no longer equals AIGW's own postimage
- **THEN** compensation refuses to overwrite or delete the newer state
- **AND** the error identifies both the failed operation and the incomplete
  compensation.

#### Scenario: The backend choice changes before compensation

- **WHEN** a replacement must compensate after another writer changes the backend
  choice
- **THEN** compensation restores its unchanged credential in the original backend
  and credential kind
- **AND** preserves the newer backend choice and reports its compensation conflict.

#### Scenario: The reader entrypoint write fails after it reached disk

- **WHEN** installing the credential reader or its receipt fails to flush the
  folder after the file reached disk
- **THEN** the install removes the installed file it knows is there and restores
  a receipt it removed, reporting the flush failure and any cleanup failure
- **AND** a receipt removal that reached disk is not restored; the installed
  reader is removed with it.

#### Scenario: The report of an incomplete rollback

- **WHEN** a command that stored a Token then fails to save its configuration
  and the credential rollback does not complete
- **THEN** the report SHALL say that the credential rollback did not complete
- **AND** SHALL NOT claim where the Token stays stored.

### Requirement: Explicit host credential policy survives client file writes

A client MAY select one trusted absolute `credential_command` using the existing
client-and-fingerprint contract. It SHALL change neither AIGW's native
credential implementation nor backend authority. Sync, update and
re-enablement SHALL preserve it; disable SHALL keep it dormant and uninstall
SHALL remove only its client policy. `aigw check` SHALL prove it only through a
bounded real client session.

#### Scenario: A trusted external reader supplies the client credential

- **GIVEN** an enabled client with an explicit absolute credential command
- **WHEN** `aigw sync`, a program update and `aigw check --depth client` run
- **THEN** sync and the update preserve the command and do not read a Token
- **AND** the `client` depth uses the synchronized native client, not a
  fallback reader, and the `endpoint` and `model` depths are skipped with
  their reason
- **AND** disabled policy remains disabled until `aigw client enable`
- **AND** an older program that cannot parse this policy is rejected before
  rollback.

### Requirement: Interactive Token input is never echoed

A prompt for a Token or balance token at an interactive terminal SHALL read it
with terminal echo disabled in every prompt mode, including the accessible mode
that `NO_COLOR` or `AIGW_ACCESSIBLE` selects, and SHALL NOT write it to the
prompt output. Such input that is not an interactive terminal SHALL be read
without being written to the prompt output.

#### Scenario: An accessible prompt reads a Token at a terminal

- **WHEN** `NO_COLOR` or `AIGW_ACCESSIBLE` selects accessible prompts and the
  operator types a Token at an interactive terminal
- **THEN** the terminal does not echo the Token
- **AND** the prompt output contains only the prompt label and a line ending.

#### Scenario: An accessible prompt reads a Token from a pipe

- **WHEN** accessible prompts read a Token from standard input that is not a
  terminal
- **THEN** the Token is read as one line
- **AND** the prompt output does not contain it.

#### Scenario: A balance token is prompted at a terminal

- **WHEN** `aigw provider edit <provider> --balance-user-id <id>` runs with
  `--balance-token-stdin` at an interactive terminal
- **THEN** it prompts for the balance token with terminal echo disabled
- **AND** the prompt output contains only the prompt label and a line ending.

#### Scenario: A hidden Token prompt keeps the input as typed

- **WHEN** the operator types a Token at a hidden prompt
- **THEN** the value SHALL be kept as typed without trimming
- **AND** an empty value SHALL be refused as an empty token, and a character
  outside visible ASCII SHALL be refused as a Token that must contain one
  visible ASCII value.

### Requirement: A Token is stored only after its provider accepts it

Every command that stores a Token, including `aigw provider add`,
`aigw provider rotate`, `aigw setup` and `aigw use`, SHALL store it only after
one authenticated model-free request to that provider accepts it. When the
provider rejects the Token or the request cannot complete, the command SHALL
store nothing for that provider and refuse, except where
`progressive-team-onboarding` lets `aigw setup --from` apply the rest. Output
SHALL NOT contain the Token.

#### Scenario: A provider is added with its Token

- **WHEN** `aigw provider add <provider> --endpoint <p>=<url> --token-stdin`
  reads a Token that the provider accepts
- **THEN** the Token SHALL be stored in that provider's Token slot of the
  selected backend
- **AND** human and JSON output SHALL report that it was validated and stored
  without containing it.

#### Scenario: The provider does not accept a new Token

- **WHEN** the provider rejects a Token that a command validates, or the
  request cannot complete
- **THEN** the command SHALL store nothing for that provider
- **AND** `aigw provider add` SHALL refuse and leave the provider unconfigured,
  `aigw provider rotate` SHALL refuse and keep the previous Token, and
  `aigw setup --from` SHALL keep a previous Token of that provider.

#### Scenario: A Token is requested without a terminal

- **WHEN** `aigw provider add` or `aigw provider rotate` runs without a
  terminal, or with `--json`, and without `--token-stdin`
- **THEN** it SHALL refuse before reading input or sending a request, naming
  `--token-stdin`
- **AND** it SHALL write nothing.

#### Scenario: The environment backend cannot replace a Token

- **WHEN** the environment backend is selected and `aigw provider rotate`
  would replace a Token
- **THEN** the command SHALL refuse before reading input, naming the
  environment variable that supplies the Token
- **AND** no configuration or credential SHALL change.

### Requirement: Provider commands manage balance credentials

`aigw provider edit` SHALL store a provider's balance credential from
`--balance-token-stdin`, with `--balance-user-id` when the provider's balance
probe reads a user ID and without it when the probe reads none, and delete it
with `--no-balance-token`, without changing the provider's Token. Output SHALL
NOT contain it. `aigw provider remove` deletes it as "Providers are
removed with their models and Tokens" in `product-control-plane` specifies.

#### Scenario: Balance credentials are stored and removed

- **WHEN** `aigw provider edit <provider>` reads a balance token through
  `--balance-token-stdin` with `--balance-user-id <id>`
- **THEN** the balance credential SHALL be stored in its own slot and the
  provider's Token SHALL stay unchanged
- **AND** at a terminal, `--balance-token-stdin` SHALL prompt for the balance
  token as "Interactive Token input is never echoed" requires
- **AND** `--no-balance-token` SHALL delete the balance credential and leave
  the Token unchanged.

#### Scenario: A balance probe reads no user ID

- **WHEN** `aigw provider edit aihubmix --balance-token-stdin` runs and the
  provider's balance probe reads no user ID
- **THEN** the balance token SHALL be stored alone
- **AND** `--balance-user-id` SHALL be refused before any input is read, as
  `--balance-token-stdin` without it is for a probe that reads one, such as
  DMXAPI's.

#### Scenario: This build lacks the provider's balance probe

- **WHEN** `aigw provider edit <provider> --balance-token-stdin` runs for a
  provider whose balance probe kind this build does not include
- **THEN** the balance token SHALL be stored with or without
  `--balance-user-id`, since the build cannot tell whether the probe reads one.

#### Scenario: The environment backend cannot store a balance credential

- **WHEN** the environment backend is selected and a balance flag of
  `aigw provider edit` would store or delete the balance credential
- **THEN** the command SHALL refuse before reading input, naming the
  environment variables that supply it
- **AND** no configuration or credential SHALL change.

### Requirement: One backend owns Tokens and balance credentials

AIGW SHALL select exactly one credential backend for an invocation. The same
backend SHALL own Tokens and balance credentials in distinct typed slots, and
AIGW SHALL NOT read or write another backend as a compatibility fallback.

#### Scenario: Automatic selection remains stable

- **WHEN** an unrecorded automatic backend receives its first credential mutation
- **THEN** AIGW SHALL persist that selection before changing the credential
- **AND** subsequent invocations SHALL reuse it for every credential purpose
- **AND** read-only observation or retrieval SHALL not create selection state

#### Scenario: Credential purposes remain isolated

- **WHEN** one provider has a Token and a balance credential
- **THEN** each value is read, replaced, and deleted through its own typed slot
- **AND** an operation on one purpose SHALL NOT change the other
- **AND** `aigw provider rotate` and the balance flags of `aigw provider edit`
  SHALL each change only their own slot

#### Scenario: Environment storage is explicit and read-only

- **WHEN** the operator selects the environment backend
- **THEN** AIGW reads only documented provider credential environment variables
- **AND** refuses credential writes and deletes

#### Scenario: Environment provider names cannot collide

- **WHEN** two valid provider IDs differ by dot, dash, or underscore
- **THEN** AIGW derives distinct deterministic environment variable names
- **AND** the mapping identifies the original lowercase provider ID without an
  ambiguous normalization rule

#### Scenario: The environment names the balance credential

- **WHEN** the environment backend reads a provider's balance credential
- **THEN** AIGW SHALL read it from `AIGW_BALANCE_TOKEN_<PROVIDER>` and, when
  the provider's balance probe reads a user ID, `AIGW_BALANCE_USER_ID_<PROVIDER>`,
  and every fix SHALL name the variables that probe reads
- **AND** AIGW SHALL read no variable name that a release before 0.7.0 read
  for it.

#### Scenario: A balance credential in the environment is incomplete

- **WHEN** only the balance user ID is present for a provider, or only the
  balance token for a provider whose balance probe reads a user ID
- **THEN** AIGW treats the balance credential as unavailable
- **AND** never substitutes the provider's Token or another backend

### Requirement: Token availability is scoped to active demand

Readiness SHALL require a provider's Token only for models that clients use, and a client that selects its own
`credential_command` SHALL need none. `aigw check` SHALL pass a client's `local` depth before reading its Token or
probing an endpoint, and an unobserved Token SHALL NOT be reported as absent. `aigw model search` and catalog checks
SHALL read a selected provider's Token when present, and so SHALL `aigw provider balance` for a provider whose balance
probe looks the Token up.

#### Scenario: A client's configuration files are not ready

- **WHEN** `aigw check` finds a missing program, missing target or invalid
  client configuration file for an enabled client
- **THEN** it reports that client's `local` failure and its fix
- **AND** the fix of a missing declared program SHALL name `aigw client edit <client> --program <path>`, never
  `aigw sync`
- **AND** it reads no Token value and makes no authenticated request for that
  client, even if its Token is missing or unreadable.

#### Scenario: A client's configuration files are ready

- **WHEN** the enabled client passes its `local` depth
- **THEN** a client that uses a provider Token reads it once before its
  `endpoint` depth, retaining credential failure details when the read fails
- **AND** a client that selects its own `credential_command` reads no AIGW credential and probes no endpoint.

#### Scenario: A team file contains unused providers

- **WHEN** a reviewed team file contains providers whose models no enabled
  client uses
- **THEN** their missing Tokens do not block setup, synchronization, status, or
  `aigw check` for the clients in use.

#### Scenario: A command reads a selected provider's Token

- **WHEN** `aigw model search`, a catalog check, or `aigw provider balance`
  for a provider whose balance probe looks its Token up, selects a provider,
  whether or not a client uses its models
- **THEN** it SHALL read that provider's Token when present
- **AND** a provider without a Token SHALL get its fix while the other selected
  providers still print, and the command SHALL exit 1, as for an unreadable
  catalog.

#### Scenario: A balance probe does not look the Token up

- **WHEN** `aigw provider balance` selects a provider whose balance probe does
  not look its Token up, such as AIHubMix's
- **THEN** it SHALL read no Token for that provider
- **AND** a provider without a Token SHALL still report its balance.

### Requirement: One connected provider is sufficient

Setup SHALL require a Token only for each provider it connects; other providers
in a team file SHALL remain optional.

#### Scenario: A team file has one available provider

- **WHEN** a team file declares several providers
- **AND** `aigw setup --from` connects only one of them, whose Token is in the
  selected backend or arrives through `--provider <id> --token-stdin`
- **THEN** setup completes without requesting Tokens for the other providers

### Requirement: A Token stays while a client file may still read it

When a command that stored a provider Token fails, it SHALL keep that Token,
the automatic backend choice that holds it and the credential entrypoint while
a client file that it could not restore may still call the entrypoint and the
configuration that the entrypoint reads names the Token's provider, and SHALL
say that it kept the Token. Any other failure SHALL remove the Token that the
command stored.

#### Scenario: A client file cannot be restored after a Token was stored

- **GIVEN** `aigw setup` or a client selection has stored a provider Token
- **WHEN** a client projection fails and that client's file cannot be restored
- **AND** the configuration after the failure names the Token's provider
- **THEN** the provider Token and the credential entrypoint SHALL both remain
- **AND** the error SHALL say that the Token was kept because a client file
  may still read it, and SHALL NOT say that credentials were rolled back.

#### Scenario: A failure leaves no client file that reads the Token

- **GIVEN** `aigw setup` or a client selection has stored a provider Token
- **WHEN** the command fails and every client file it touched was restored,
  none was written, or the configuration it restored does not name the
  Token's provider
- **THEN** the command SHALL remove the Token it stored.

### Requirement: The credential command writes no Token to a terminal

`aigw credential <client> <fingerprint>` SHALL write the Token only to a
standard output that is not an interactive terminal. On a terminal it SHALL
refuse before it reads the configuration or a Token, and SHALL name
`aigw check <client> --depth local` as the way to inspect the credential.

#### Scenario: A person runs the credential command in a terminal

- **WHEN** `aigw credential <client> <fingerprint>` runs with its standard
  output on an interactive terminal
- **THEN** it SHALL write no Token and exit non-zero
- **AND** its error SHALL name `aigw check <client> --depth local`
- **AND** it SHALL read neither the configuration nor a Token.

#### Scenario: A client reads the credential command through a pipe

- **WHEN** a client starts the credential command with its standard output on
  a pipe or a file
- **THEN** the command SHALL return the Token as `projection-format`'s
  "Credential commands match a provider endpoint" states.
