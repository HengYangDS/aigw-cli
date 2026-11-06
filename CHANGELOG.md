# Changelog

All notable, user-relevant changes are recorded here. This chronicle follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic
Versioning](https://semver.org/). The first versioned section may be the single
pending release named by `VERSION`. Prepared links show changes on `main`, not
a published edition. Older headings require published tags; local-only tags
are not release history, and their changes belong in the next release.
Version headings stay local. Explicit history links identify the peer they
open. A heading or link is not publication proof; artifact publication,
platform acceptance, signing, and GA status remain separate evidence.

## [Unreleased]

History: [GitLab][Unreleased-gitlab] · [GitHub][Unreleased-github]

### Fixed

- `aigw verify --for hermes` no longer starts the operator's Hermes MCP
  servers or shell hooks inside the verification turn. The private
  verification home now names none and carries no hook consent, as the
  verification contract already required. The operator's own Hermes
  configuration does not change.
- On Windows, a credential command or other child that AIGW starts no longer
  fails with "Access is denied" when it exits at once. The child now joins the
  Job Object that owns its cleanup before it runs any code, so the processes it
  starts itself are cleaned up with it.
- When `aigw verify --for hermes` ends while the Hermes gateway it launched is
  still starting, AIGW now keeps the private verification home until that
  gateway ends, or retains and names it once its time limits pass. Before,
  AIGW deleted the home, and the gateway re-created it and ran for ten minutes
  in a home that AIGW reported as reclaimed.
- `aigw sync --dry-run` and `aigw repair --dry-run` now check a configuration
  change as `aigw sync` and `aigw repair` do, so a preview refuses what its
  write refuses, with the same error and no plan. Before, `aigw sync --dry-run`
  printed a plan for a home without a configuration, which `aigw sync`
  refuses.

## [0.6.1] - 2026-11-05

History: [GitLab][0.6.1-gitlab] · [GitHub][0.6.1-github]

### Security

- A Token typed at an interactive terminal is no longer echoed when `NO_COLOR`
  or `AIGW_ACCESSIBLE` selects accessible prompts. `setup`, `rotate`, `use`,
  account diagnostics and manifest import now read it with echo disabled, as
  the default prompts always did. A Token piped to standard input is read as
  before.

## [0.6.0] - 2026-11-01

History: [GitLab][0.6.0-gitlab] · [GitHub][0.6.0-github]

### Changed

- A flag error now names the help of the command that refused the flag, such
  as `aigw status --help`, as its next action. An unknown flag named
  `aigw --help` before, and an unknown shorthand flag, a flag without its value
  or a value that does not parse named `aigw check`. When `--json` comes before
  the refused flag, the JSON failure document's `next_action` names the same
  help. `aigw help`, which help does not list, names `aigw --help`.

### Removed

- The earlier flag spellings that 0.5.0 kept hidden for one release are
  gone: `setup --model` and `add --model`, now `--upstream-model`, and
  `install --target` and `uninstall --target`, now `--path`. Each earlier
  spelling fails as an unknown flag, naming the command's help, before the
  command reads a Token or writes anything, and the warning on standard error
  that named the replacement goes with them.

## [0.5.0] - 2026-11-01

History: [GitLab][0.5.0-gitlab] · [GitHub][0.5.0-github]

### Added

- Every JSON document now starts with `schema_version`, the version of its
  command's document, and `ok`, whether the command did what it was asked;
  `check` and `doctor` keep their readiness verdict as `ok`. When the
  configuration cannot be loaded, the failure names its `stage`, such as
  `configuration_parse`, and a parse failure's `line` and `column`; `check`
  and `doctor` report the same fields, and `doctor` names the stage in text
  as the other commands do. The fields that change are listed under Changed.
- `--json` now covers every command that reports a result: `add`,
  `route add`, `route edit`, `route remove`, `account edit`,
  `account diagnostics enable` and `disable`, `client discover`, `enable`
  and `disable`, `rotate`, `rollback`, `config path`, `setup` without
  `--from`, `test`, `verify`, `models`, `balance`, `install`, `update` and
  `uninstall`. Each writes one document at `schema_version` 1, apart from
  `setup`, whose document moves to version 2 as Changed describes. With `--json`
  no command prompts, `use`, `account rename` and `route rename` included, so
  a secret then comes only from its standard-input flag, such as
  `--token-stdin`. `completion`, `config export` and `credential` write
  another program's format and refuse `--json`.
- `--dry-run` now covers every command that writes configuration, client
  files or the program: `setup`, `add`, `route add`, `route edit`,
  `route remove`, `account edit`, `client enable` and `disable`, `rollback`,
  `install`, `update` and `uninstall`. A preview writes nothing, reports what
  applying it would change, and says how to apply it. It reports the
  configuration, the client files and the credential reader, or the program
  file, its version and its rollback copy. The `setup` and `add` previews
  neither read nor check a Token, and `update --dry-run` reads only public
  release metadata.
- `--upstream-model` now spells the `--model` of `setup` and `add`, and
  `--path` the `--target` of `install` and `uninstall`. Both spellings work,
  and a command that receives both refuses.

### Changed

The command-line contract converges, so a script that reads the earlier JSON
documents or passes the earlier flag spellings changes once. These documents
move to `schema_version` 2: `status`, `check`, `doctor`, `use`, `sync`,
`repair`, `setup`, `config import`, `config migrate`, `account rename`,
`route rename` and the failure document. The others keep version 1.

| Before                                                         | Now                                                                       |
| -------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `setup --model` and `add --model`                              | `--upstream-model`; the old spelling is hidden and warns on stderr        |
| `install --target` and `uninstall --target`                    | `--path`; the old spelling is hidden and warns on stderr                  |
| `next_action` holding prose, a placeholder or a prompt         | `next_detail`; `next_action` is always an `aigw` command a script can run |
| doctor's `checks[].fix`                                        | `checks[].next_action` or `checks[].next_detail`                          |
| use's `route_id` and `account_id`                              | `route` and `account`                                                     |
| use's `model`, the ID that the endpoint serves                 | `upstream_model`                                                          |
| use's `canonical_model_id`                                     | `model`                                                                   |
| setup's `selected_bindings`                                    | `selections`                                                              |
| sync's and every preview's `targets`, repair's `surface_id`    | `projections[]` of `client`, `surface`, `target` and `action`             |
| an absolute projection `target`, and doctor's `~\…` on Windows | `~/…` relative to home on every platform; absent outside it               |
| check's `error`                                                | `problem`                                                                 |
| check's own document when the configuration cannot load        | the failure document with `stage`                                         |
| kebab-case actions and statuses, such as `already-converged`   | snake_case, such as `already_converged`                                   |
| `dry_run: false`, and rename previews without `dry_run`        | `dry_run: true` in every preview and absent elsewhere                     |
| setup's `projected_clients: null`                              | `[]`                                                                      |
| Claude Desktop's qualified modes and platform, such as `macOS` | `chat`, `cowork`, `code` and `macos`                                      |
| `catalog --json` on an empty home exits 0                      | exits 1 with the failure document, as human output does                   |
| a blocked rename preview writes `ok: true` and exits 0         | writes `ok: false` and exits 1                                            |
| bare `aigw config` exits 1                                     | shows the group's help and exits 0                                        |
| `aigw route bogus` shows the group's help and exits 0          | refuses, names the group's help and exits 1                               |
| `aigw help <command>` shows the help page; a bad topic exits 0 | shows that command's help; a bad topic exits 1                            |
| `test` without `--for` probes every client with a Route        | probes the enabled clients only                                           |

- `uninstall` refuses a directory at its program's path or at the program's
  rollback copy path before it withdraws any client. It used to withdraw the
  clients first, and then remove an empty directory or fail on any other.
  `update` refuses a directory at the rollback copy path before it downloads
  a release, where it used to fail after downloading and verifying it.
- Human output spells "catalog" everywhere, as the `aigw catalog` command
  does. For example, `aigw setup` reports "Configuration catalog imported"
  after importing a team manifest. JSON fields and commands do not change.

### Security

- Each release's vulnerability and license reports name the OSV-Scanner image
  that produced them: its locked version, platform, SHA-256 and scan
  arguments. The release provenance lists that locked asset, and release
  construction refuses a scanner whose digest or reported version differs
  from the Mise lock. Earlier releases' reports do not name their scanner.

## [0.4.18] - 2026-10-27

History: [GitLab][0.4.18-gitlab] · [GitHub][0.4.18-github]

### Changed

- The team catalogue moves to newer vendor models whose every listed Route
  passed bounded inference and the native Hermes file-tool and recall journey.
  GPT-6.1 Terra joins the GPT series on AIHubMix and DMXAPI's CDX channel;
  DeepSeek V4.1 Flash 1017, Kimi K3.1 Pro, Qwen 3.8 Max 0902, MiniMax M3.1
  Flash and Muse Wonder replace their predecessors; and Solar Pro 4 returns on
  AIHubMix. Qwen no longer has a UCloud Route, and Kimi K3.1 Pro uses Chat
  Completions on AIHubMix. Importing the manifest keeps explicit Client
  Bindings to earlier Routes.

### Fixed

- A forwarded client keeps the upstream it was selected with. An Account edit,
  an Account rename or a manifest import that would move that upstream is now
  refused before any file changes, and the refusal names
  `aigw use --for <client> <route> --direct`, with `--native-retries` when a
  retry policy is selected. Before, the edit silently sent the client's
  forwarded traffic to the edited Account.
- `aigw use --direct --forwarding-endpoint ""` is refused as a conflict between
  the two options, instead of advising the `--direct` that was already given.
- When settings that AIGW manages in Codex's configuration, such as the retry
  budgets in its provider table, were changed outside AIGW, `aigw use`,
  `aigw sync`, `aigw check`, `aigw status` and `aigw doctor` now give one next
  action: undo the outside edit, then run `aigw sync`. Before, the refused
  commands advised `aigw check`, and `aigw check` advised the `aigw sync` that
  had just refused. AIGW still never overwrites such an edit.
- On Windows, `aigw doctor` labels a Codex configuration on another drive or a
  network share as outside the home directory, instead of as an unnamed target.

## [0.4.17] - 2026-10-26

History: [GitLab][0.4.17-gitlab] · [GitHub][0.4.17-github]

### Added

- `aigw use --for codex <route>` declares Codex's native retry budgets for
  that connection with `--request-max-retries` and `--stream-max-retries`,
  where zero disables that retry, and `--native-retries` returns to Codex's
  defaults. A model-only change keeps the budgets; changing the Account,
  authentication, protocol or endpoint requires stating them again. AIGW writes
  the declaration into Codex's configuration; it does not retry requests itself
  or promise exactly-once inference.

### Changed

- `aigw route list`, `aigw catalog`, `aigw models` and the Route choices of
  `aigw use` group each Account's Routes by service (Anthropic, OpenAI
  Responses, then Chat Completions) before Model, and Claude Desktop and Hermes
  list their models in the same order.

### Fixed

- `aigw doctor` names each Codex configuration file that it checks by its path
  under your home directory, such as `~/.codex/config.toml`, instead of only
  its position. A file outside the home directory is still not named.
- A Codex provider table that conflicts with the fields AIGW manages is
  reported as a projection conflict instead of a TOML syntax error with a line
  and column.
- `aigw update --rollback` stops before it touches credentials when the
  retained program cannot read the current configuration, such as declared
  retry budgets, and says that the program and configuration are unchanged.

## [0.4.16] - 2026-10-25

History: [GitLab][0.4.16-gitlab] · [GitHub][0.4.16-github]

### Changed

- **Breaking:** `aigw config export` writes the declared recommendations as
  they are. Client bindings chosen with `aigw use` stay local and no longer
  become the exported primary recommendation, so a configuration that declares
  no recommendations now exports none.

### Fixed

- `aigw verify --for codex` resolves a relative `model_catalog_json` that you
  own from your Codex configuration, as Codex does, instead of failing before
  inference in its private copy.
- A failed `aigw verify --for <client> --route <route>`, and `aigw test --route`
  when it defers to `aigw verify`, name a retry that keeps `--route`.
- `aigw catalog` and `aigw models` treat a provider model list that is null, or
  that repeats the list or an item's identifier, as a failed observation instead
  of an empty or last-value listing; `aigw models` no longer reports such Routes
  as "Not listed".
- Root help keeps each start command, such as `aigw use --for <client> <route>`,
  on one line at narrow widths, so it can be copied whole.
- With the environment credential backend, `aigw check` answers a rejected Token
  with its `AIGW_TOKEN_<ACCOUNT>` variable instead of `aigw rotate`, and
  `aigw account balance` names both diagnostic variables instead of
  `aigw account diagnostics enable`; that backend refuses both commands.

## [0.4.15] - 2026-10-24

History: [GitLab][0.4.15-gitlab] · [GitHub][0.4.15-github]

### Added

- `aigw use --for hermes` and its preview say that existing Hermes sessions
  keep the route they started with and new sessions use the selection, when the
  Hermes projection changes. Hermes freezes a session's model and endpoint when
  it creates the session.

### Fixed

- `aigw verify --for hermes` deletes its disposable home only after the
  gateway process that the home records has exited, not as soon as its lock is
  free. Hermes releases the lock before it writes its exit records and logs into
  the home; a process that outlives the wait keeps the home, named in the error.

## [0.4.14] - 2026-10-24

History: [GitLab][0.4.14-gitlab] · [GitHub][0.4.14-github]

### Fixed

- Human output names every client by its label, such as `Claude Desktop`,
  where check, test, verify, migration, account and credential messages said
  `Claude-desktop` and the sync preview, route list and selection preview
  printed `claude-desktop`. Protocols appear as `OpenAI Responses` or
  `Anthropic Messages` instead of `openai_responses` or `anthropic`.
- `aigw check --help`, `aigw test --help` and `aigw verify --help` list the
  `--for` values the flag accepts, such as `claude-desktop`, instead of labels
  it refused.
- `aigw repair --dry-run` reports each projection's own surface:
  `claude-desktop-config-library` for Claude Desktop, `hermes-home-default`
  for Hermes and the full identity of an explicit Codex home, where it reported
  `claude-settings` for every projection that was not Codex's.
- The configuration migration preview shows Client Bindings and
  Recommendations in their own sections and counts native targets in words that
  agree with the number.
- `aigw verify --for hermes` keeps its disposable Hermes home until the
  gateway that its chat starts has exited. That gateway ends after 2 idle
  seconds and keeps its locks inside the home; if it outlives the wait,
  verification stops it once with `hermes gateway stop`, and a home whose
  gateway still runs is kept and named in the error.
- A client line that starts with a warning or error symbol, such as Hermes's
  `⚠ install out of sync`, counts as a native warning, so verification no
  longer passes over it.
- The Hermes release journey resumes its session with `--resume` and the stored
  session identifier instead of repeating options that Hermes fixes at
  creation, and stops its gateway before removing its home.

## [0.4.13] - 2026-10-23

History: [GitLab][0.4.13-gitlab] · [GitHub][0.4.13-github]

### Fixed

- Human output aligns each group of rows on one value column set by its
  longest label, so a long `aigw doctor` check label no longer pushes its value
  out of line. Wrapped values and details continue under that column, a group
  stacks as a whole only when the terminal leaves too little room, and notes
  keep one indentation whether output goes to a terminal or a pipe.
- Wrapped text breaks only at spaces, so identifiers such as `claude-desktop`
  stay whole; a wrapped success line continues under its text; and help options
  share the indentation of the other help sections.
- The `aigw sync --dry-run` preview gives a pending credential entrypoint, the
  Client Bindings and the projection targets their own sections, and
  `aigw use --dry-run` separates its selection from its targets. That preview
  and the configuration import preview end with a success line, as the other
  previews do, and `aigw verify` prints each client's details after its row.

## [0.4.12] - 2026-10-22

History: [GitLab][0.4.12-gitlab] · [GitHub][0.4.12-github]

### Fixed

- `aigw account list` and `aigw account list --json` list Accounts in their
  declared presentation `order`, such as DMXAPI, UCloud, then AIHubMix in the
  team manifest, as Route lists already do. Accounts without a rank still
  follow their identity order.

## [0.4.11] - 2026-10-22

History: [GitLab][0.4.11-gitlab] · [GitHub][0.4.11-github]

### Fixed

- When `aigw use` refuses a Route with more than one compatible protocol, the
  recommended action and JSON `next_action` now name the retry,
  `aigw use --for <client> --protocol <a|b> <route>`, instead of `aigw check`.
  Direct `aigw setup` with more than one endpoint URL names the compatible
  protocols and asks for the same command with `--protocol`.

## [0.4.10] - 2026-10-21

History: [GitLab][0.4.10-gitlab] · [GitHub][0.4.10-github]

### Security

- Build AIGW with Go 1.27.3, which fixes GO-2026-6809: `crypto/x509` now
  distrusts intermediate certificates whose private keys were compromised.
  AIGW programs built with Go 1.27.2, including 0.4.9, still trust them.

## [0.4.9] - 2026-10-21

History: [GitLab][0.4.9-gitlab] · [GitHub][0.4.9-github]

### Fixed

- Accept Claude Desktop's own saves of the AIGW profile. Claude Desktop's
  configuration editor drops settings that equal its defaults and adds its own
  settings, which made `aigw sync` refuse every client and status report
  Claude Desktop as invalid. AIGW now compares the profile by meaning, keeps
  Desktop's own settings when it projects new values, and names each managed
  setting that really changed. An earlier AIGW release still accepts the
  ownership record.

## [0.4.8] - 2026-10-20

History: [GitLab][0.4.8-gitlab] · [GitHub][0.4.8-github]

### Changed

- Name where a local failure stopped: a file error names its operation and
  the operating-system error, such as `open: permission denied`, and a
  configuration error names the read, parse or validate stage, with the line
  and column of a parse error and the running AIGW version for a validation
  error. Paths and configuration content stay out of the message.

## [0.4.7] - 2026-10-20

History: [GitLab][0.4.7-gitlab] · [GitHub][0.4.7-github]

### Changed

- Adopt a model chosen in Codex: when Codex's own model picker selects the
  upstream model of another Route of the same Account and nothing else that
  AIGW manages in Codex changed, `aigw sync` records that Route instead of
  refusing, keeps Codex's choice and reports the adopted Route. An unknown or
  ambiguous choice names `aigw use --for codex` commands, and a changed
  provider still refuses.

## [0.4.6] - 2026-10-20

History: [GitLab][0.4.6-gitlab] · [GitHub][0.4.6-github]

### Fixed

- Keep earlier credential readers working after a newer AIGW writes the
  configuration. Once a Route declared `tool_search`, as the 0.4.5 team
  manifest does, readers from AIGW 0.4.3 and earlier, which a client may still
  call, returned no Token. Route capabilities those readers do not know now
  live in `config.capabilities.toml`, which credential readers never read; the
  next `aigw sync` moves them out of `config.toml`. After a rollback, the
  earlier program does not see `tool_search` and turns Claude Desktop tool
  search off at its next sync.
- Name the reader's AIGW version and the failed stage when a credential reader
  cannot read, parse or validate the configuration, plus the file operation and
  error for a read failure, without the path.

## [0.4.5] - 2026-10-19

History: [GitLab][0.4.5-gitlab] · [GitHub][0.4.5-github]

### Changed

- Turn on Claude Desktop's host tool search on UCloud: the team manifest now
  declares `tool_search` on the UCloud Claude Opus 5.5, Sonnet 5.5 and Haiku
  5.5 Routes, which passed Desktop's tool-search journey. A Desktop profile on
  these Routes then loads MCP tool schemas on demand. After an earlier import,
  adopt them with `aigw config import <manifest> --replace-route <id>` for
  each Route; without it, the import reports them as conflicts and changes
  nothing.

## [0.4.4] - 2026-10-18

History: [GitLab][0.4.4-gitlab] · [GitHub][0.4.4-github]

### Added

- Turn on Claude Desktop's host tool search, which loads MCP tool schemas on
  demand, when every Route in AIGW's Desktop profile declares the new
  `tool_search` capability on its Anthropic interface. No shipped Route
  declares it yet. Elsewhere the setting stays off, and AIGW refuses to
  overwrite a profile where it was turned on by hand.

## [0.4.3] - 2026-10-16

History: [GitLab][0.4.3-gitlab] · [GitHub][0.4.3-github]

### Changed

- Offer Gemini 4 Argon, Google's flagship reasoning model, in place of Gemini
  3.8 Flash in the team manifest: on OpenAI Responses through AIHubMix and
  DMXAPI, and on OpenAI Chat Completions through UCloud. Importing the updated
  manifest keeps local Gemini 3.8 Flash Routes and their selections; retire an
  unselected one by importing with `--retire-route <id>`.

### Fixed

- Keep a disabled client from deciding readiness: while another client is
  enabled, `aigw status`, `aigw check` and `aigw doctor` no longer read the
  Account of a disabled Client Binding. A denied or unreadable credential there
  no longer reports that client as unavailable, recommends `aigw doctor` or
  fails doctor.
- Keep setup, sync and Route changes within their memory bound while they
  verify the running program and credential readers; 0.4.2 could exceed it
  slightly when its shared read buffers were exhausted.

## [0.4.2] - 2026-10-15

History: [GitLab][0.4.2-gitlab] · [GitHub][0.4.2-github]

### Changed

- Read the running program once per setup, sync or Route change with bounded
  memory, and verify each credential reader before and after client projection;
  installing a reader copies only program bytes whose digest matches that read.

### Fixed

- Keep a model chosen in Hermes from AIGW's catalogue: `aigw sync` now records
  the matching Route as Hermes' selection instead of refusing with "managed
  Hermes settings changed outside AIGW". Other edits to AIGW-owned Hermes
  settings are still refused, and an ambiguous choice names each
  `aigw use --for hermes` command. A choice made while its Account Token was
  missing converges once the Token returns.
- Keep a newly installed credential reader when a client's own rollback fails,
  because that client's configuration may still reference it.
- Refuse a blank line between change items of one CHANGELOG category, so each
  category stays one list.

## [0.4.1] - 2026-10-14

History: [GitLab][0.4.1-gitlab] · [GitHub][0.4.1-github]

### Security

- Authenticate online update checksum manifests against an independently
  embedded SSH release key before extracting or executing downloaded programs;
  reject missing, malformed or mismatched signatures without replacing the
  current program or rollback file.
- Upgrade the development math renderer to KaTeX 0.19.0, preventing inherited
  prototype properties from enabling trusted rendering; verify the Mermaid and
  Markdown math consumers without changing production credentials or runtime.
- Include the Go standard library in each release's vulnerability and license
  evidence, at the version every program in the release SBOM carries; earlier
  release evidence omitted it.

### Added

- Project each Account-Token client command to a content-addressed private
  reader, `<data>/credential/<sha256>/aigw`, that keeps answering while a
  package manager replaces the CLI; synchronization and uninstall retain readers
  that cached or rollback callers may still invoke.
- Choose a client's endpoint protocol with `aigw use --protocol` when a Route
  admits several, and forward any admitted client, not only Codex, through
  `--forwarding-endpoint` while its Account upstream stays unchanged.
- Retain local Account metadata with `aigw config import --keep-account`, retire
  absent unselected Routes with `--retire-route`, and preview the merge with
  `--dry-run --json`.

### Changed

- Ship the changes of the `v0.4.0` tag, which failed its GitHub release checks and
  has no release assets; 0.4.1 is the first published 0.4 release.
- Import a reviewed team manifest without contacting a provider; `aigw check`
  owns endpoint and inference observations.
- Name only continuations that the next command can complete: an environment
  Token needs `aigw sync`, a disabled selection resumes with `aigw use --for`,
  and an unreachable endpoint offers checking it or selecting another compatible
  Route.
- Distinguish a provider's hard quota from throttling in endpoint diagnostics.
- Report whether configuration was restored when a client projection fails
  after a configuration commit, including during `aigw rollback`.
- Qualify Hyperfine's native preparation and raw evidence before measuring a
  signed candidate; failed preflight stops before full performance sampling.
- Update the locked development runtime to Node 26.11.1 and typo checks to
  typos 1.51.1 without changing product runtime or credential ownership.
- Upgrade native performance measurement to Hyperfine 2.0, retaining explicit
  shell-free execution, wall-clock seconds, exit codes and original sample budgets.
- Observe native credential availability once per setup invocation, sharing it
  through activation, projection and result rendering while keeping Token reads
  and copied-reader authorization live.
- Prefer DMXAPI, then UCloud, for unselected team Clients; preserve explicit
  bindings and local endpoint overrides.
- Prepare the next pre-1.0 minor edition as 0.4.1. Route list/show JSON replaces
  `compatible_clients` with `protocol_clients`: protocol overlap permits selection,
  not native qualification. Update JSON consumers to the new field; configuration
  and recovery checkpoint formats are unchanged.
- Distinguish protocol-selectable clients from native qualification. Codex live
  verification requires a real file tool and exact-session recall in a disposable
  home; other clients disclose their actual probe scope without changing stored
  configuration or recovery checkpoint formats.
- Retire the plain AIHubMix MiniMax M3 team Route after its failed native tool
  continuation; retain the qualified CC channel, UCloud Route and existing user
  configuration without introducing a separate eligibility mechanism.
- Prepare Windows native client dependencies only for explicit client or
  diagnostic acceptance; signed-artifact performance checks retain their
  original trust inputs without installing unrelated clients.
- Avoid unrelated native credential probes for an explicit or persisted backend;
  verify selected Account access with one copied-reader operation, retaining
  initial automatic fallback, precise missing-item results and authorization
  failures.
- Run source-native lifecycle and resource acceptance once within canonical
  coverage; retain separate signed-artifact, predecessor, client and performance
  acceptance.
- Cover native Linux credential behavior in an isolated D-Bus session without
  closing another caller's shared connection; retain locked-store refusal and
  exact cleanup in one source journey.
- Keep native Git fixture paths compact on Windows and reclaim their exact
  owned directories after successful or failed tests.
- Verify retained credential executable digests with bounded memory and buffered
  native reads; reject empty readers while preserving independent source and
  retained-reader integrity checks.
- Rotate Linux native Tokens in place without replacing existing item metadata;
  reject ambiguous identities and make native Secret Service warnings fatal in CI.
- Keep version headings in this document and provide each declared Forge's
  own history, with web identity independent of Git transport.
- Withdraw the DMXAPI Claude Fable 5.1 CC channel from the reviewed team
  manifest after bounded inference and real-client requests failed to complete.
- Pin the installed Codex client's complete native catalog for an AIGW-managed
  custom Provider when no exact projection exists; preserve user-owned overrides
  and never synthesize metadata for an unknown model.
- Keep Codex catalog references valid when verifying an unselected Route in an
  isolated home, and remove failed Codex or Claude verification workspaces.
- Roll back owned client projections and configuration when credential-reader
  finalization fails after projection; unchanged-client reconciliation now
  checks the same post-apply invariant.
- Avoid reapplying converged client projections while retaining guarded
  configuration commits and late credential-reader integrity checks.
- Add the direct DMXAPI GPT-6.1 Sol Responses Route. Prefer the CDX channel for
  new Codex bindings and the direct Route for Hermes, followed by UCloud
  GPT-6.1 Sol; keep AIHubMix manual-only.
  Existing explicit bindings remain untouched by a team-manifest update.
- Make catalogue continuation use the actual `route add --protocol` contract;
  separate canonical `--model` from an optional exact provider
  `--upstream-model` without changing existing Model identities or selections.
- Allow `aigw check --for <client>` to probe one enabled client without reading
  unrelated Account credentials or contacting unrelated endpoints; omission
  retains the all-enabled check.
- Clarify the distinct `status`, `test`, `check`, and `verify` evidence scopes,
  quota and checkpoint effects, configuration versus program rollback, and
  portable uninstall ownership in CLI help and user guidance.
- Omit private configuration paths from `status --json` and `check --json`;
  classify Doctor configuration, credential, and client inspection failures
  without exposing raw backend errors or private paths.
- Report endpoint-check failures by classification and HTTP status instead of
  publishing untrusted provider response bodies or transport error text.
- Let manual GitHub and GitLab diagnostics verify the selected commit by
  default while retaining an explicit base for a longer introduced range.
- Route GitLab release-asset verification to its Linux container runner instead
  of the macOS Shell runner; macOS and Windows native checks remain required.
- Exclude fork-source merge requests from GitLab parent-project review jobs
  without dropping same-project developer checks.
- Classify local file read and write failures without disclosing private paths
  in human or JSON command errors.
- Refresh the locked CI Mise runtime, mise-action, and Renovate image to their
  current stable releases; bind OSV Scanner's SLSA signer for native provenance
  verification.
- Keep the automated three-day release-age gate for npm without imposing that
  npm-specific delay on checksummed Go or digest-pinned CI tools.

### Removed

- Retire GPT-6 Sol from the shipped team manifest in favor of the qualified
  GPT-6.1 Sol Routes.
- Remove the unqualified DMXAPI Claude Sonnet 5.5 continuation Route while
  preserving the explicit CC and SSVIP Routes.
- Withdraw the AIHubMix Solar Pro 4 Route and its unreferenced Model after the
  exact Chat Completions channel returned `no_available_channel`, despite its
  continued public catalogue listing.

### Fixed

- Keep macOS clients signed in across the upgrade from 0.3.5 or earlier. On first
  use, the installed AIGW program moves each Keychain Token saved by the earlier
  `/usr/bin/security` reader to its own reader, without asking to enter or
  authorize it again. Only that program moves a Token: versioned credential
  readers that clients call, an extracted release that prepares clients before
  the switch, and development builds read it in place, so an installed
  predecessor keeps reading it. Interrupted moves resume safely.
  `aigw update --rollback` returns the Tokens to the retained program's reader
  only after admitting the rollback, and takes them back if activation fails;
  on a Homebrew installation it returns them before Homebrew installs the
  earlier release, and moves none when it cannot read the configuration.
- Keep a team recommendation's protocol, model provider and client-native
  authentication with its own Account: selecting another Account's Route for an
  unbound client no longer inherits them and skips its Token.
- Run `aigw verify --for codex` without the operator's MCP servers, plugins,
  hooks, memories and notifications. Its private Codex home keeps every other
  setting, such as reasoning effort, so a stopped local MCP server or an
  unauthorized connector no longer fails verification.
- Classify Hermes version-probe timeout, interruption, and execution failure
  without exposing raw vendor output or private paths.
- Stop after one bounded endpoint diagnostic when a provider rejects the
  credential with HTTP 401 or 403; remove misleading authentication recovery
  output and repeated requests.
- Report malformed TOML values by document line and column, with correction
  guidance instead of internal implementation types or private paths.
- Include a top-level error in failed `check --json` results while retaining
  each enabled client's precise state and next action.
- Let `aigw catalog --all --json` return the complete JSON catalogue instead
  of rejecting two compatible output flags.

## [0.3.5] - 2026-10-12

History: [GitLab][0.3.5-gitlab] · [GitHub][0.3.5-github]

### Fixed

- Reuse the official Hermes launcher's committed dependencies and physical
  selection lock during verification, preserving effective plugin dependency
  profiles while keeping boot records and inference state isolated.
- Disable automatic dependency installation, update checks, plugin activation,
  and PATH publication during Hermes verification. Refuse native verification
  on Windows before starting a client when launcher isolation is unqualified.
- Exercise Account inventory ordering and reviewed Route recommendation
  replacement without changing unrelated selections or configuration.

## [0.3.4] - 2026-10-10

History: [GitLab][0.3.4-gitlab] · [GitHub][0.3.4-github]

### Fixed

- Preserve benchmark command diagnostics outside timed samples, with bounded
  stderr capture and discarded credential output.
- Use canonical temporary paths in native fixtures and configure Windows long
  paths before checkout.
- Exercise native Linux coverage with the isolated Secret Service and retain
  failed coverage evidence instead of masking incomplete acceptance.

## [0.3.3] - 2026-10-09

History: [GitLab][0.3.3-gitlab] · [GitHub][0.3.3-github]

### Added

- Preview an explicit Codex forwarding destination and its exact native target
  actions without reading credentials, sending requests or changing files.

### Fixed

- Keep Codex forwarding separate from Account endpoints, provider identity and
  the original credential reader; preserve other enabled clients and user settings.
- Restore forwarding, direct mode and last-change rollback through the existing
  guarded configuration, backup and verification checkpoint owners.
- Reject stale upstream bindings and target conflicts without overwriting newer
  edits; compensate independent owned files after partial write failure.

## [0.3.1] - 2026-09-25

History: [GitLab][0.3.1-gitlab] · [GitHub][0.3.1-github]

### Fixed

- Preserve a sidecar-proven Claude Code native model preference when the
  AIGW-managed connection is unchanged or only its credential executable moves;
  continue rejecting unrelated managed connection edits.
- Classify failed inference responses using structured provider error messages,
  including nested error fields.

## [0.3.0] - 2026-09-25

History: [GitLab][0.3.0-gitlab] · [GitHub][0.3.0-github]

### Added

- Curate 27 canonical models and 59 inference-checked Account Routes across
  AIHubMix, DMXAPI, and UCloud, including Meta Muse Spark, MiniMax M3,
  Xiaomi MiMo V2.6 Pro, Cohere Command A, and Poolside Laguna S 2.1.

### Changed

- Make `aigw check` send one capped inference request with the selected Route's
  exact upstream model by default. Use `--endpoint-only` for a model-free
  authentication check without an inference request.
- Treat a reviewed catalogue with no enabled Client Binding as deferred
  activation. `check` reports `ok: false` without probing, while setup, sync,
  status, and doctor provide an Account-aware continuation.
- Preserve a sidecar-proven Claude Code native model preference while reporting
  only endpoint evidence for that client and directing native model verification
  to `aigw verify --for claude`.

### Fixed

- Classify an HTTP 503 with no available model channel, including the Chinese
  distributor response, as a retryable model-unavailable result without
  repeating the inference request.
- Preserve an explicit Route protocol mapping when its capability list is empty,
  including UCloud GLM 5.3's Chat Completions mapping during configuration merge.

## [0.2.0] - 2026-09-24

History: [GitLab][0.2.0-gitlab] · [GitHub][0.2.0-github]

### Added

- Configure Hermes and Claude Desktop through independent Client Bindings,
  reporting qualified capabilities and platform limits for each client.

### Changed

- Replace public Profile selection with canonical Models, exact Account Routes,
  and client-scoped bindings. Existing 0.1.0 configuration requires an explicit,
  previewed migration.
- Recommend UCloud GPT-6 Sol over OpenAI Responses for Codex and Hermes,
  retaining reviewed alternatives without changing existing client selections.
- Bound native Keychain, Secret Service, and Credential Manager operations in an
  isolated subprocess while retaining explicit environment, file, and
  operator-owned credential-command modes.

### Fixed

- Reconcile AIGW-owned Codex provider and model projection after native clients
  remove decorative comments, while rejecting semantic drift and preserving
  unrelated settings and session state.
- Preserve selected Routes and retained credentials through published-predecessor
  upgrade, rollback, and forward recovery.

## [0.2.0-rc.3] - 2026-09-24

History: [GitLab][0.2.0-rc.3-gitlab] · [GitHub][0.2.0-rc.3-github]

### Fixed

- Migrate the published 0.1.0 configuration schema explicitly, preserving
  selected clients and exact predecessor bytes for rollback through unchanged
  synchronization and verification.
- Test published-predecessor upgrades separately from current-schema client
  journeys, using an input manifest the released executable can read.
- Prevent isolated Hermes verification from installing unrelated optional
  dependencies before it tests the selected inference route.

## [0.2.0-rc.2] - 2026-09-23

History: [GitLab][0.2.0-rc.2-gitlab] · [GitHub][0.2.0-rc.2-github]

### Fixed

- Isolate release-policy command tests from ambient Forge tag variables so the
  same source gate passes for accepted branches and signed release tags.

## [0.2.0-rc.1] - 2026-09-23

History: [GitLab][0.2.0-rc.1-gitlab] · [GitHub][0.2.0-rc.1-github]

### Changed

- Recover Codex projections when the native client removes only decorative
  ownership comments; preserve fail-closed behavior for semantic provider,
  model, scheduler, catalogue, and authentication drift, while explicit
  `use` and isolated `verify` retain their bounded Route-selection authority.
- Admit UCloud GPT-6 Sol and Luna as OpenAI Responses Routes; recommend Sol for
  Codex and Hermes, retain Astra and Luna as alternatives, and retire GPT-5.6
  from the team catalogue.
- Align the public CLI and configuration with the Account, Model, Route, Client
  Binding, and Adapter model; replace the superseded `profile` command, flags,
  and output fields with `route`, and move provider diagnostics to
  `aigw account diagnostics enable|disable`.
- Use one bounded native credential implementation across macOS Keychain, Linux
  Secret Service, and Windows Credential Manager while preserving explicit file,
  environment, and operator-owned credential-command modes.
- Reorganize product, test, release, and quality code around their semantic
  owners; remove obsolete forwarding packages and duplicate repository checks.
- Upgrade and lock the direct development, verification, and release toolchain;
  generate GitHub and GitLab pipelines from the same CUE model.
- Rebuild product and contributor guidance around the supported setup,
  synchronization, credential, extension, recovery, and distribution journeys.
- Bind `VERSION`, local product tags, and this Changelog as one release
  identity; reject fictional historical releases while retaining one explicit
  pending release train.
- Report the exact Claude Desktop modes and platforms qualified by the current
  product instead of implying broader client support from configuration alone.

### Fixed

- Stop treating an arbitrary Linux PATH executable named `claude-desktop` as
  the official Claude Desktop client; Linux now proves graceful absence while
  macOS and Windows retain their native application locations.
- Preserve precise client-scoped Route failures, external client edits, and
  guarded Account-rename recovery instead of collapsing them into generic
  readiness or rollback errors.
- Make clean-checkout bootstrap independent of ambient tools and sibling Work
  Lanes on macOS, Linux, and Windows.

## [0.1.0] - 2026-09-19

History: [GitLab][0.1.0-gitlab] · [GitHub][0.1.0-github]

### Added

- Prepare macOS distribution with Developer ID signing, resumable native
  notarization, and publication checks bound to Apple's accepted upload and
  both final executable architectures.
- Generate a Homebrew Cask from the release archive inventory without changing
  the signed executable or configuring clients during installation.

### Changed

- Separate strict semantic version parsing from product and distribution
  acceptance. Version syntax alone never admits publication.
- Delegate Homebrew-owned program updates and removal to Homebrew; retain
  explicit client withdrawal, user configuration, and credentials.
- This initial 0.x line does not promise 1.x API compatibility. A changelog
  entry is not publication evidence; verify the signed tag and release assets.
- Windows archives do not carry Authenticode signatures. Portable macOS
  executables cannot carry stapled notarization tickets and require online
  ticket discovery on a fresh machine.

## [0.1.0-rc.118] - 2026-09-19

History: [GitLab][0.1.0-rc.118-gitlab] · [GitHub][0.1.0-rc.118-github]

### Changed

- Refresh the locked Go, npm, mise, release, and dependency-automation toolchain
  to the latest stable compatible graph, including Renovate 44.103.1.
- Use the current GoReleaser archive timestamp contract directly and retain
  reproducible native artifacts without a redundant timestamp rewrite.

## [0.1.0-rc.117] - 2026-09-18

History: [GitLab][0.1.0-rc.117-gitlab] · [GitHub][0.1.0-rc.117-github]

### Changed

- Remove deprecated `whatwg-encoding` from the Mermaid validation graph while
  preserving the established syntax and semantic checks; reject deprecated
  packages in the committed npm graph.
- Add deterministic, secret-free JSON inventories for Accounts, Profiles and
  per-client Routes while preserving the existing human-readable views.

### Fixed

- Verify an explicitly named Profile through an isolated copy of the current
  client projection, preserving the selected Route and user configuration while
  resolving the matching Account Token by projection identity.

## [0.1.0-rc.116] - 2026-09-17

History: [GitLab][0.1.0-rc.116-gitlab] · [GitHub][0.1.0-rc.116-github]

### Fixed

- Preserve explicit host credential executables through synchronization, program
  updates and client disable/re-enable without changing AIGW's native store.
- Keep external credential readiness local and require real-client verification
  instead of a duplicate native Token; suppress unknown credential-bearing
  diagnostics and reject incompatible program-only rollback before replacement.

## [0.1.0-rc.115] - 2026-09-15

History: [GitLab][0.1.0-rc.115-gitlab] · [GitHub][0.1.0-rc.115-github]

### Fixed

- Keep enabled client integrations throughout a supported program rollback;
  align command help and rollout guidance with retained-state acceptance instead
  of requiring an unnecessary disable/re-enable cycle.
- Prepare the release output parent before reproducibility builds; reject an
  unusable parent before invoking the builder and preserve existing content.

## [0.1.0-rc.114] - 2026-09-14

History: [GitLab][0.1.0-rc.114-gitlab] · [GitHub][0.1.0-rc.114-github]

### Fixed

- Explain credential-helper failures on stderr while keeping stdout exclusively
  for credential delivery; redact raw backend and initialization errors.
- Preserve stale-projection rejection before any Account Token access and
  provide explicit configuration synchronization and reload guidance.
- Link shared documentation to tracked repository owners and primary sources;
  reject local link targets that exist only in an author's working environment.

## [0.1.0-rc.113] - 2026-09-14

History: [GitLab][0.1.0-rc.113-gitlab] · [GitHub][0.1.0-rc.113-github]

### Added

- Test one explicit endpoint using an ephemeral stdin Token and an absolute
  configuration path, without reading or changing stored credentials.
- Decode the current macOS go-keyring storage envelope only when explicitly
  selected for that endpoint test; raw input remains literal.

### Fixed

- Consume Token input through EOF and reject malformed or oversized input
  instead of silently accepting a first line or trimming secret bytes.
- Distinguish endpoint HTTP observation from model inference and native-client
  verification in connectivity-test output.

## [0.1.0-rc.112] - 2026-09-14

History: [GitLab][0.1.0-rc.112-gitlab] · [GitHub][0.1.0-rc.112-github]

### Added

- Inspect the installed program and retained rollback copy with
  `aigw installation`, including paths, versions, sizes and SHA-256 digests.
- Retain team recommendations separately from selected client Routes so a
  compatible Account or client can become available after setup.
- Verify published artifact bytes through the existing native lifecycle,
  including the shipped team manifest and real Codex and Claude clients.

### Changed

- Keep one explicit Route per client. Setup and synchronization preserve user
  choices and fill only unselected clients from usable Account capabilities.
- Align JSON results, errors, help and recovery actions with the same observable
  state used by human output.
- Refresh the locked development and release toolchain; use native Go statement
  coverage and complete package observation without an unsupported branch metric.
- Keep source integration independent from delivery completion. The same active
  OpenSpec Change tracks pending publication and installation before final archive.
- Generate both Forge pipelines from one CUE source while retaining native
  platform qualification and independent, exact-object publication.

### Fixed

- Permit team setup with no Tokens or clients, and activate compatible clients
  when any usable Account becomes available without requiring every provider.
- Check each enabled client's projection before reading its Token. Local
  configuration, endpoint diagnostics and real-client inference remain distinct.
- Preserve harmless Codex TOML and Claude JSON rewrites without mistaking
  equivalent values for ownership conflicts; keep unrelated user edits intact.
- Reconcile proven predecessor authentication fields without taking ownership
  of client-native credentials or weakening projection conflict checks.
- Validate predecessor configuration compatibility before program rollback;
  preserve the active program when the predecessor cannot read current state.
- Explain direct executable invocation after installation without assuming or
  changing the user's PATH.
- Admit command arguments before configuration locks, credentials or client
  discovery, and preserve original causes when guarded recovery also fails.
- Scope Account retirement and full verification to enabled clients rather than
  requiring an unrelated client installation.
- Preserve credential boundaries across release redirects and external asset
  links; permit native local GitLab publication without inventing a CI job.
- Apply one release-source address policy to embedded metadata and runtime
  overrides, including explicitly configured private-network peers.
- Bind the release SBOM to every native binary and dependency reports to the
  exact selected lockfiles. Preserve prior output on construction failure.
- Enforce observed remote tips even for fast-forward publication and stream the
  complete link inventory through the native cross-platform checker.

## [0.1.0-rc.110] - 2026-09-01

History: [GitLab][0.1.0-rc.110-gitlab] · [GitHub][0.1.0-rc.110-github]

### Added

- Verify a selected Codex route through the configured Codex executable and
  report the measured client identity without persisting a session.

### Fixed

- Direct setup without an installed supported client to install one and run
  `aigw sync`, while preserving `aigw check` for configured clients.
- Treat direct provider endpoints and independently operated gateways as
  equivalent Account endpoints without coupling AIGW to proxy lifecycle.
- Prove that an unavailable Linux Secret Service fails explicitly without
  reading secret values, choosing a fallback backend, or prompting the user.

## [0.1.0-rc.109] - 2026-09-01

History: [GitLab][0.1.0-rc.109-gitlab] · [GitHub][0.1.0-rc.109-github]

### Fixed

- Report credential availability without exposing secret values or treating
  an unavailable credential backend as an absent Account.

## [0.1.0-rc.108] - 2026-08-31

History: [GitLab][0.1.0-rc.108-gitlab] · [GitHub][0.1.0-rc.108-github]

### Fixed

- Present every compatible Account environment variable as an alternative
  during token-free setup, so any one available credential is sufficient.
- Re-evaluate available Accounts during `aigw sync`, activate compatible
  Routes, and project clients installed after initial setup.

## [0.1.0-rc.107] - 2026-08-31

History: [GitLab][0.1.0-rc.107-gitlab] · [GitHub][0.1.0-rc.107-github]

### Fixed

- Expose machine-readable readiness checks for configured client routes.
- Keep readiness failures structured and actionable for automation.

## [0.1.0-rc.106] - 2026-08-31

History: [GitLab][0.1.0-rc.106-gitlab] · [GitHub][0.1.0-rc.106-github]

### Fixed

- Converge a newly installed supported client when its Profile is selected,
  without requiring unrelated Accounts or clients.
- Direct deferred-client setup to `aigw sync`, the command that activates
  clients installed after initial setup.

## [0.1.0-rc.105] - 2026-08-31

History: [GitLab][0.1.0-rc.105-gitlab] · [GitHub][0.1.0-rc.105-github]

### Changed

- Define the stable extension boundary for provider Accounts, client adapters,
  and optional external Responses services without coupling AIGW to a proxy.

### Fixed

- Make progressive setup actionable when credentials or supported clients are
  intentionally deferred, while keeping `aigw check` a read-only verifier.

## [0.1.0-rc.104] - 2026-08-30

History: [GitLab][0.1.0-rc.104-gitlab] · [GitHub][0.1.0-rc.104-github]

### Changed

- Make each client Route the sole Profile-selection authority; connectivity
  commands now reject redundant profile/client selectors instead of reconciling
  parallel intent.
- Prove install, update, rollback, forward recovery, and uninstall through the
  shipped executable on macOS, Linux, and Windows while retaining user state.
- Reduce the locked Go module graph to its current, consumed dependency closure.

## [0.1.0-rc.103] - 2026-08-30

History: [GitLab][0.1.0-rc.103-gitlab] · [GitHub][0.1.0-rc.103-github]

### Fixed

- Derive each Route health request from its client protocol, including the
  protocol-specific model path and authentication headers used by Claude Code
  and Codex.

## [0.1.0-rc.102] - 2026-08-30

History: [GitLab][0.1.0-rc.102-gitlab] · [GitHub][0.1.0-rc.102-github]

### Changed

- Make each admitted client select exactly one compatible Profile through its
  own explicit Route, so Claude Code and Codex can be configured independently
  without a global default or cross-client inheritance.
- Make `aigw check` validate every enabled client's selected Route while
  treating a machine with no enabled clients as a healthy deferred-setup
  state.
- Upgrade team manifests to schema v4 and local configuration to schema v3,
  with one deterministic migration at the read boundary rather than parallel
  legacy behavior.

### Removed

- Remove `aigw use --all`, `aigw use --for`, Route reset, and implicit Profile
  fallback because they duplicate or contradict explicit client Route
  authority.

## [0.1.0-rc.101] - 2026-08-30

History: [GitLab][0.1.0-rc.101-gitlab] · [GitHub][0.1.0-rc.101-github]

### Fixed

- Make the projected Codex native-provider authentication command resolve the
  selected Route, Account, and Token through the same fail-closed credential
  authority used by Claude Code.

## [0.1.0-rc.100] - 2026-08-30

History: [GitLab][0.1.0-rc.100-gitlab] · [GitHub][0.1.0-rc.100-github]

### Fixed

- Make `aigw check` validate the selected Account Token for every enabled
  admitted-client Route before reporting the client or overall system ready.

## [0.1.0-rc.99] - 2026-08-29

History: [GitLab][0.1.0-rc.99-gitlab] · [GitHub][0.1.0-rc.99-github]

### Changed

- Remove obsolete OpenSpec summaries, scope carriers, and capability shells
  after their unique product semantics were absorbed by canonical sources.

### Fixed

- Give environment-backed Accounts the exact `AIGW_TOKEN_<ACCOUNT>` recovery
  action across setup, use, diagnostics, verification, and adapters.
- Reject environment-backed Token rotation before reading input, validating a
  replacement, opening a credential prompt, or attempting persistence.

## [0.1.0-rc.98] - 2026-08-29

History: [GitLab][0.1.0-rc.98-gitlab] · [GitHub][0.1.0-rc.98-github]

### Changed

- Refresh the locked stable Node, GoReleaser, Syft, editorconfig-checker,
  file-locking, terminal-component, and static-analysis toolchain.
- Rebuild the six-platform mise lock and retain only the minimal consumed Go
  dependency closure.

## [0.1.0-rc.97] - 2026-08-29

History: [GitLab][0.1.0-rc.97-gitlab] · [GitHub][0.1.0-rc.97-github]

### Changed

- Lock OpenSpec, Prettier, markdownlint, and their complete npm dependency
  graph with the standard npm lockfile while retaining mise as the sole owner
  of language runtimes and standalone tools.
- Upgrade OpenSpec to 1.11.0 and replace archived placeholder purposes with
  current product semantics.

### Fixed

- Make clean local, GitHub, and GitLab source verification install identical
  npm tool bytes, verify registry signatures, and avoid ambient command
  fallback on macOS, Linux, and Windows.

## [0.1.0-rc.96] - 2026-08-27

History: [GitLab][0.1.0-rc.96-gitlab] · [GitHub][0.1.0-rc.96-github]

### Added

- Verify the effective Codex model catalog through the installed client's
  public model inspection command, with exact client and catalog identity.

### Changed

- Use one portable, typed credential authority for API Tokens and provider
  diagnostic credentials across native keyrings, protected files, and the
  explicit read-only environment backend.
- Require canonical lowercase Account IDs so every credential slot has one
  collision-free environment projection.

### Fixed

- Allow team setup with any available provider, no installed clients, and
  deferred `aigw sync` after Claude Code or Codex is installed.

## [0.1.0-rc.95] - 2026-08-25

History: [GitLab][0.1.0-rc.95-gitlab] · [GitHub][0.1.0-rc.95-github]

### Added

- Preview every configured Claude Code and Codex projection in
  `aigw sync --dry-run --json`, without credentials, client restart, or target
  mutation.
- Protect the Windows fallback Token store with current-user DPAPI while
  retaining native keyring discovery and the explicit read-only environment
  backend.

### Fixed

- Preserve each Provider's recommended model when importing a team manifest,
  rather than allowing a later Provider to replace an earlier recommendation.
- Separate developer review, accepted publication, and protected-ref parity in
  the CUE-owned CI lifecycle, while enforcing canonical CUE formatting before
  projecting GitHub and GitLab workflows.

## [0.1.0-rc.94] - 2026-08-24

History: [GitLab][0.1.0-rc.94-gitlab] · [GitHub][0.1.0-rc.94-github]

### Added

- Allow a Codex-scoped Profile to select one explicit native
  `model_provider`, projected transactionally with command-backed AIGW Token
  retrieval while preserving the canonical `aigw` default.
- Persist Account Tokens in an owner-only local store on macOS or Linux when
  the native credential service is unavailable, while keeping Windows
  Credential Manager as the native default and environment Tokens read-only.

### Fixed

- Distinguish Codex configuration projection from native authentication in
  status output, using Codex's public read-only login status and recommending
  the explicit authentication command instead of reporting unproved readiness.

## [0.1.0-rc.93] - 2026-08-23

History: [GitLab][0.1.0-rc.93-gitlab] · [GitHub][0.1.0-rc.93-github]

### Fixed

- Diagnose credentials only for Accounts selected by active client Routes, so
  optional providers in the reviewed team catalogue can remain unconnected.

## [0.1.0-rc.92] - 2026-08-23

History: [GitLab][0.1.0-rc.92-gitlab] · [GitHub][0.1.0-rc.92-github]

### Fixed

- Derive reproducible release timestamps from repository history instead of an
  ambient or duplicated build value.
- Route hosted evidence by review, accepted-branch, and release lifecycle stage
  so one product revision does not run redundant copies of the same graph.
- Keep archived OpenSpec chronology and temporary Git policy fixtures isolated
  from host state, hooks, and signing configuration.

## [0.1.0-rc.91] - 2026-08-22

History: [GitLab][0.1.0-rc.91-gitlab] · [GitHub][0.1.0-rc.91-github]

### Added

- Support progressive team setup: import the credential-free catalogue first,
  activate any available provider independently, and adopt Claude Code or Codex
  later through synchronization without re-importing the manifest.
- Exercise the complete isolated setup, projection, diagnostics, installation,
  and removal journey on native macOS, Linux, and Windows, including each
  platform's system credential store.

### Changed

- Refresh the locked stable language, specification, CI, build, and
  supply-chain toolsets while keeping `mise.toml` and `mise.lock` authoritative.

### Fixed

- Execute Windows client shims through their native command boundary.
- Verify the exact signed product commit in Forge review pipelines and isolate
  release jobs from ambient lifecycle and credential state.

## [0.1.0-rc.90] - 2026-08-21

History: [GitLab][0.1.0-rc.90-gitlab] · [GitHub][0.1.0-rc.90-github]

### Fixed

- Use Claude Code's non-experimental compatibility mode for every AIGW-owned
  invocation, allowing admitted Anthropic-compatible providers to work without
  optional beta support while keeping the setting process-local.

## [0.1.0-rc.89] - 2026-08-19

History: [GitLab][0.1.0-rc.89-gitlab] · [GitHub][0.1.0-rc.89-github]

### Added

- Project provider-prefixed Codex model metadata from the installed client's
  complete bundled catalog, with exact client identity binding and a real-client
  verification command that makes no model request.

### Changed

- Make local Git the only signed commit and tag authority, with GitLab and
  GitHub as independent peers that receive the exact same product objects.
- Remove Forge-specific history replay, identity rewriting, tag namespaces,
  tree-only parity, and duplicate branch-lifecycle commands.
- Use aggregate statement and branch coverage as the quantitative release veto;
  keep every package present, executed, and visible with exact diagnostics.

### Fixed

- Make Windows and Linux hosted verification use host-native, deterministic
  fixtures without weakening executable-path or publication rejection checks.
- Keep Windows native acceptance focused on build, execution, installation, and
  uninstallation; aggregate coverage remains a single source-governance gate.
- Bind Claude Code credential lookup to the installed AIGW executable so GUI
  and service launches do not depend on shell `PATH`.

## [0.1.0-rc.88] - 2026-08-18

History: [GitLab][0.1.0-rc.88-gitlab] · [GitHub][0.1.0-rc.88-github]

### Fixed

- Isolate Forge test repositories from host Git signing and hook configuration
  so native macOS acceptance cannot wait on workstation Keychain state.

## [0.1.0-rc.87] - 2026-08-18

History: [GitLab][0.1.0-rc.87-gitlab] · [GitHub][0.1.0-rc.87-github]

### Fixed

- Align Codex scheduler projection with the current `max_threads` schema,
  retire the conflicting alias without losing user settings, and preserve the
  configured Codex executable during repair and rediscovery.

## [0.1.0-rc.86] - 2026-08-17

History: [GitLab][0.1.0-rc.86-gitlab] · [GitHub][0.1.0-rc.86-github]

### Changed

- Refresh the locked Go module graph to the current stable releases and rerun
  the complete cross-platform source, coverage, and release proof.

## [0.1.0-rc.85] - 2026-08-17

History: [GitLab][0.1.0-rc.85-gitlab] · [GitHub][0.1.0-rc.85-github]

### Changed

- Enforce statement and branch coverage strictly above 95 percent for both the
  complete module and every canonical Go package, using one machine-readable
  policy and complete raw evidence.

## [0.1.0-rc.84] - 2026-08-16

History: [GitLab][0.1.0-rc.84-gitlab] · [GitHub][0.1.0-rc.84-github]

### Fixed

- Normalize archive ownership metadata so independent GitLab and GitHub
  builders produce byte-identical portable release assets from the same source
  tree, epoch, toolchain, and release inputs.

## [0.1.0-rc.83] - 2026-08-16

History: [GitLab][0.1.0-rc.83-gitlab] · [GitHub][0.1.0-rc.83-github]

### Fixed

- Infer the target client from an explicitly selected single-client Profile,
  so `aigw test` and `aigw verify` no longer require a redundant `--for`
  argument. Unscoped Profiles still require an explicit client, and conflicting
  selections fail before network access.

## [0.1.0-rc.82] - 2026-08-15

History: [GitLab][0.1.0-rc.82-gitlab] · [GitHub][0.1.0-rc.82-github]

### Changed

- Confirm every direct Go dependency is current without pinning unneeded
  transitive modules, and replace generated OpenSpec purpose placeholders with
  concise product semantics.
- Upgrade the Go dependency graph and immutable GitHub Actions revisions to
  their current stable releases without retaining obsolete versions as
  compatibility targets.
- Remove AIGW's JetBrains Air, PyCharm, and Junie discovery, diagnosis,
  fallback, attestation, and recovery vertical slices. IDE configuration and
  lifecycle remain entirely with the owning client; AIGW now projects only to
  configured standalone Codex homes.
- Make the version 3 configuration manifest the only admitted manifest shape,
  retain one deliberately fictitious product-format example, and move real
  provider endpoints, models, and route recommendations to adopter-owned data.
- Organize client projection, process execution, launcher management, surface
  identity, release operations, and repository checks under their semantic
  owners, enforced by the repository architecture gate.

### Removed

- Remove the legacy version 2 manifest parser and the Air-specific route,
  recovery, attestation, and private-ledger command surface.

### Fixed

- Bind the selected GitHub release tag to the release builder's canonical
  `CI_COMMIT_TAG` input, so packaging follows native macOS, Linux, and Windows
  acceptance instead of failing at the publication boundary.
- Limit GitHub source verification to the exact locked tool closure used by its
  source and governance command.
- Isolate generic repository tests from ambient GitHub and GitLab release-tag
  variables while keeping dedicated provenance tests explicit, so the same
  native source suite passes locally and inside release jobs.
- Preserve the established cross-platform `config.toml` control-plane path so
  upgrading does not make an existing configuration appear absent.
- Let portable and automated installations explicitly avoid changing shell or
  user PATH configuration.
- Validate source-bound evidence by provider-neutral tree identity in each
  Forge's own signed history, without requiring a peer-Forge commit object.
- Build the Claude launcher diagnostic fixture from the test-owned executable
  instead of depending on the host Go toolchain path.
- Describe GitHub accurately as the public distribution peer while keeping
  signed, independently verified Forge provenance as the release authority.
- Materialize GitHub provenance trust content as a runner-temporary file and
  validate repository-relative policy paths identically on macOS, Linux, and
  Windows.
- Restore the actual `~/.codex/config.toml` projection target and model Codex
  CLI/Desktop as one shared Codex Home integration without claiming authority
  over conversations or Desktop-only GUI settings.
- Make the current client boundary explicit: setup configures only discoverable
  Claude or Codex integrations, while missing clients remain untouched and
  Hermes or future clients require independent Adapter admission.
- Project Codex's current per-session scheduler keys with a 16-thread limit and
  depth 1, leaving global transport capacity to the selected external service.

## [0.1.0-rc.77] - 2026-07-30

History: [GitLab][0.1.0-rc.77-gitlab] · [GitHub][0.1.0-rc.77-github]

### Changed

- Route every Codex Account in the deployment manifest through its own
  provider-scoped loopback Responses namespace, so switching providers retains
  one external replay-compatibility path.

### Removed

- Remove the three DMXAPI GPT-5.6 `-cdx` aliases from the maintained deployment
  profile matrix; native Luna, Sol, and Terra profiles remain available.

## [0.1.0-rc.76] - 2026-07-30

History: [GitLab][0.1.0-rc.76-gitlab] · [GitHub][0.1.0-rc.76-github]

### Fixed

- Let an Account declare that Codex Responses items require upstream storage,
  and project the bounded Codex provider identity needed to keep multi-turn
  `rs_...` and tool-call items valid with Codex 0.146.

## [0.1.0-rc.75] - 2026-07-30

History: [GitLab][0.1.0-rc.75-gitlab] · [GitHub][0.1.0-rc.75-github]

### Added

- Add Claude Fable 5, Opus 5, Sonnet 5 and GPT-5.6 Luna, Sol, Terra UCloud
  profiles to the ready-to-use team manifest, including UCloud's
  Anthropic-compatible endpoint.
- Add the regular DMXAPI Claude Opus 5 profile alongside its CC and SSVIP
  variants.
- Make DMXAPI Claude Opus 5 the recommended Claude route while retaining
  DMXAPI GPT-5.6 Terra as the default Codex route.

### Fixed

- Prune stale direct GitLab release tags from persistent CI workspaces without
  removing qualified GitHub provenance, and retain removed release chronology
  in the append-only retirement inventory.
- Align provider-native commit trust anchors with the currently registered
  GitLab and GitHub SSH signing keys.

## [0.1.0-rc.74] - 2026-07-29

History: [GitLab][0.1.0-rc.74-gitlab] · [GitHub][0.1.0-rc.74-github]

### Added

- Add a repository-wide Go statement-coverage gate that tests every package
  under `./...` and requires both every package and the aggregate to remain
  strictly above 95 percent.
- Add blocking native Linux and Windows verification alongside the existing
  macOS release runners, with Windows acceptance enforced on GitHub.

### Changed

- Replace the DMXAPI Qwen 3.7 Max team profile with a token-free UCloud
  Account placeholder at its mainland OpenAI-compatible endpoint while
  preserving all recommended routes.
- Make GitLab and GitHub commit email and SSH-signature verification
  mandatory, and change GitHub projection to signed, forward-only commits
  without a history-rewrite escape.

### Fixed

- Isolate Changelog regression fixtures from an outer tag workflow's selected
  release identity.
- Pass the selected provider root tag explicitly through GitHub verification
  and release jobs so cached qualified tags cannot alter release chronology.
- Keep native macOS, Linux, and Windows source verification blocking for RCs,
  while reserving rooted macOS package-lifecycle acceptance for GA credentials.
- Make Windows paths, file modes, archive names, recovery storage, deferred
  self-update, discovery, and launcher tests follow native platform semantics.
- Make transaction snapshots read bytes and metadata from one file handle, and
  remove timing-dependent Linux and Windows process/file race fixtures.
- Preserve signed, forward-only GitHub projection for merge branches forked
  from older canonical ancestors, including Keychain-backed signing.

## [0.1.0-rc.71] - 2026-07-27

History: [GitLab][0.1.0-rc.71-gitlab] · [GitHub][0.1.0-rc.71-github]

### Added

- Add first-time `aigw setup --from <team-profiles.toml>` for token-free team
  manifest v3, including reviewed route recommendations, per-Account hidden
  Token prompts, real Claude-client validation when discoverable, strict Codex
  endpoint probes, and bounded rollback.
- Add an offline forge synchronization contract that requires exact canonical
  commit identity on GitLab and complete ordered source-tree history in the
  identity-rewritten GitHub projection.

### Fixed

- Use protocol-specific authentication headers for direct Claude and Codex
  connectivity checks, so Anthropic-compatible endpoints no longer receive an
  OpenAI bearer header.
- Preserve qualified GitHub provenance tags while refreshing canonical GitLab
  tags, even when global Git fetch pruning is enabled, and record retired GitLab
  `rc.58` chronology so fresh CI checkouts do not depend on workstation refs.

## [0.1.0-rc.70] - 2026-07-24

History: [GitLab][0.1.0-rc.70-gitlab] · [GitHub][0.1.0-rc.70-github]

### Added

- Add `aigw profile rename [old] [new]` and `aigw account rename [old] [new]` commands with support for interactive selection, scripting-friendly arguments, and a safe two-phase account credential migration.

### Fixed

- Remove runtime and static exclusions for specific `gpt-5.6-*-cdx` profile and model IDs; model identity is now constrained only by general format, references, and client protocol capabilities.

## [0.1.0-rc.69] - 2026-07-21

History: [GitLab][0.1.0-rc.69-gitlab] · [GitHub][0.1.0-rc.69-github]

### Fixed

- Disable Go-cache save in self-hosted GitHub verification so a completed gate
  cannot remain in runner cleanup after its visible test steps finish.
- Remove the temporary GitHub-only release exception inventory after RC.67 and
  RC.68 gained independent GitLab provenance, CI, and release records; release
  chronology now admits only versions completed on both forge planes.
- Declare complete Git history in source-controlled GitLab CI, preventing a
  project-level shallow-clone setting from misclassifying published chronology.
- Require separate local GitLab, GitHub verification, and GitHub release
  runners; GitHub verification accepts only trusted `main`, tag, and manual
  workflows, while the release runner never executes verification code.
- Verify every GitHub provenance tag whose source tree is represented by the
  selected canonical branch before updating its identity projection.
- Require three bounded recovery observations before an initial HTTP 401 is
  treated as a persistent invalid Token; mixed results remain retry-only and
  never mutate credentials.
- Build the isolated GitHub identity projection from a detached temporary
  source ref, so clearing its branch namespace cannot turn the complete source
  tree into staged additions before the projection rewrite begins.
- Fail closed when a registered source worktree cannot be inspected during
  branch closeout, and require mandatory governance commands to remain in the
  enforcing GitHub Actions `run` block or GitLab `verify.script` block rather
  than inert environment data or non-blocking `after_script` configuration;
  conditional or non-blocking job and step settings cannot bypass those gates.
- Treat `.serena/` at any depth as disposable local developer-tool state, and
  keep GitHub Changelog chronology confined to its qualified provider tag
  namespace without admitting unscoped GitLab tags.
- Check and surface terminal-output, persistence, archive, HTTP, and process
  cleanup failures instead of silently discarding them, while retaining fluent
  command presentation and explicit recovery behavior.
- Run tracked Staticcheck and Errcheck checks in local and hosted verification,
  so unchecked errors and analysis regressions fail before a release candidate
  is prepared.

## [0.1.0-rc.68] - 2026-07-19

History: [GitLab][0.1.0-rc.68-gitlab] · [GitHub][0.1.0-rc.68-github]

### Fixed

- Preserve the exact provider/model order in Air host-mirror fingerprints and
  reject quoted, escaped, incomplete, or otherwise malformed protected TOML
  key/table aliases as foreign residue without rejecting valid dotted keys,
  while fuzzing malformed projection and router-log inputs, including a route
  path normalization edge case.
- Report bounded recovery-ledger and quarantine health from the existing
  read-only `route doctor` command even when Air is missing, without exposing
  private digests, case details, paths, or raw routes. Private recovery reads,
  writes, removals, and rollback are descriptor-bound and fail closed on
  symlink traversal, unsafe permissions, special files, or unexpected storage
  residue.
- Verify every byte of all 15 assets on an existing GitLab Release against the
  locally validated matrix, rejecting missing, extra, duplicate, or mismatched
  assets without updating the Release or forwarding its job token to a
  cross-host download redirect.
- Make `aigw route doctor` fail closed for unbound or foreign Air residue:
  human and JSON results state that no AIGW mutation is admitted and suggest
  only the read-only `aigw route doctor --json`, rather than repair, recovery,
  checks, or path-bearing actions that cannot change the JetBrains-owned route.
- Validate GitHub branch chronology against provider-native release trees when
  its projected commit identity differs from the canonical history.
- Prove source-branch closeout across canonical and identity-rewriting forge
  histories, including clean CI fixtures that do not inherit a runner identity.
- Reject credential-shaped literals in tracked source and test fixtures while
  retaining explicit, non-secret redaction sentinels.

## [0.1.0-rc.67] - 2026-07-19

History: [GitLab][0.1.0-rc.67-gitlab] · [GitHub][0.1.0-rc.67-github]

### Fixed

- Distinguish a reference-proven JetBrains-owned Air host mirror from a true
  exact AIGW orphan, and recover only the latter through a case-bound
  quarantine and settlement workflow.
- Add secret-free, read-only Air route attestation from bounded forwarding
  evidence without exposing raw routes, credentials, prompts, responses, or
  sessions.
- Preserve existing GitLab Releases by verifying them read-only instead of
  updating them after a publication conflict.

## [0.1.0-rc.66] - 2026-07-18

History: [GitLab][0.1.0-rc.66-gitlab] · [GitHub][0.1.0-rc.66-github]

### Fixed

- Keep `aigw route recover air --dry-run --json` idempotent and path-free when
  Air is already externally owned and no AIGW sidecar remains.
- Refuse to create an AIGW-managed Claude launcher from recognizable
  ephemeral Go source-run or compiler output, preventing a durable shim
  from pointing to a binary that disappears after the command exits.

## [0.1.0-rc.65] - 2026-07-18

History: [GitLab][0.1.0-rc.65-gitlab] · [GitHub][0.1.0-rc.65-github]

### Fixed

- Recover JetBrains Air only from a verified stale AIGW full-selection and
  fallback-sidecar mismatch, removing AIGW residue and explicit target
  membership without fabricating a JetBrains selection or touching sessions.

## [0.1.0-rc.64] - 2026-07-17

History: [GitLab][0.1.0-rc.64-gitlab] · [GitHub][0.1.0-rc.64-github]

### Fixed

- Keep successful provider CLI diagnostics on stderr out of updater protocol
  output, so GitLab release-asset discovery remains valid when `glab` emits
  local configuration warnings.
- Recover GitHub private prerelease discovery and asset retrieval through the
  local `gh` credential path when the official API intentionally returns an
  anonymous 404. No GitHub token is read, exported, or persisted by AIGW.

## [0.1.0-rc.63] - 2026-07-17

History: [GitLab][0.1.0-rc.63-gitlab] · [GitHub][0.1.0-rc.63-github]

### Fixed

- Advance the pinned release compiler from Go 1.25.8 to the current stable
  Go 1.25.12 patch across source metadata and both independent CI planes.
- Keep `aigw route doctor --json` strictly machine-readable when it reports a
  route-ownership conflict; the command now returns a non-zero status without
  appending a human terminal card to the JSON stream.
- Refresh provider tag refs before validating shared chronology, prefer an
  active GitHub provenance tag over a same-named GitLab retirement record, and
  exercise both cases in the Changelog regression suite.
- Isolate the next-candidate fixture from an outer tagged pipeline so release
  verification keeps testing ordinary-branch behavior after a tag is cut.
- Clear outer GitLab and GitHub provider markers from ordinary-branch fixtures
  so cross-forge tag pipelines keep exercising the intended positive and
  negative chronology cases.
- Preserve a selected, locally signed pre-push tag while chronology admission
  checks remote history, so release dry-runs cannot discard the provenance
  object they are validating.
- Refresh GitHub verification tags as annotated remote objects and exercise
  both GitLab and GitHub trust anchors in the signature regression, preventing
  a valid GitHub provenance tag from being treated as an unverifiable fixture.
- Disable the GitHub release workflow's nonessential Go-cache save so a
  completed release does not remain in a long post-publication compression
  step.
- Define the private GitHub Free release plane as signed, independently
  verified provenance rather than claiming unavailable host-enforced tag
  immutability; AIGW automation still never rewrites provider-native tags.

## [0.1.0-rc.62] - 2026-07-17

History: [GitLab][0.1.0-rc.62-gitlab] · [GitHub][0.1.0-rc.62-github]

### Fixed

- Treat the Changelog release date as source-controlled metadata, rather than
  as the timestamp of one forge's independently signed tag.
- Verify GitLab and GitHub release tags against separate tracked trust anchors;
  the retired GitHub signer is restricted to an explicit immutable inventory.
- Preserve superseded GitLab release headings through an explicit retired-tag
  inventory, and keep the chronology regression fixture valid after a candidate
  tag is created.
- Treat the Changelog release date as source-controlled metadata, rather than
  as the timestamp of one forge's independently signed tag.
- Verify GitLab and GitHub release tags against separate tracked trust anchors;
  the retired GitHub signer is restricted to an explicit immutable inventory.
- Preserve superseded GitLab release headings through an explicit retired-tag
  inventory, and keep the chronology regression fixture valid after a candidate
  tag is created.

## [0.1.0-rc.58] - 2026-07-17

History: [GitLab][0.1.0-rc.58-gitlab] · [GitHub][0.1.0-rc.58-github]

### Added

- Add `aigw repair --dry-run [--json]` as a secret-free, lock-free preview for
  restoring legacy JetBrains target membership while retaining the standalone
  Codex target.
- Add host-specific Codex surface classification and `aigw route doctor` for
  local, secret-free ownership diagnostics. The doctor distinguishes ordinary
  standalone Codex CLI, PyCharm Codex, JetBrains Air, and Junie CLI without
  executing a client or probing a provider.
- Add explicit `aigw route fallback air` and `aigw route restore air` commands
  with secret-free dry runs and required `--confirm-host-idle` attestation for
  any mutation.
- Split the self-update implementation into focused coordinator, candidate, archive, installer, GitLab, and GitHub units without changing the equal-forge update contract.
- Add the canonical MIT License and align repository, package, and contributor
  surfaces on the same permissive licensing statement.
- Add a command-oriented entry path in the CLI and documentation: setup, choose,
  check, then follow one explicit next action.
- Add `aigw update --candidate <archive> --checksums <manifest>` for explicit,
  checksum-first, local-only portable update acceptance.
- Add a canonical terminal experience contract for task-first navigation,
  narrow-terminal presentation, and one-action recovery language.

### Changed

- Run the full release matrix on the dedicated macOS arm64 release runner in
  both forge pipelines, with a byte-for-byte comparison gate for every matrix.
- Run the full release matrix on the dedicated macOS arm64 release runner in
  both forge pipelines, with a byte-for-byte comparison gate for every matrix.
- Require two byte-identical full-matrix builds before either release plane
  publishes an artifact set.
- Make host routing explicit: ordinary standalone Codex CLI receives the AIGW
  full-selection projection; ChatGPT Desktop retains authority over existing
  conversation model choices and transcripts; PyCharm Codex and Junie CLI stay
  JetBrains AI surfaces; and Air stays JetBrains AI except for an explicit,
  non-default fallback.
- Restrict generic Codex setup and repair discovery to standalone targets. An
  explicitly staged Air fallback remains reconcilable, but generic commands no
  longer adopt JetBrains host defaults.
- Standardize the repository's user-facing commands, diagnostics, examples,
  documentation, and release metadata on English-only canonical text.
- Simplify the public documentation set around portable installation, explicit
  control-plane boundaries, reproducible source-checkout verification, and a
  clear legal entry point.
- Record branch closeout as a release-governance requirement: after merge, the
  source worktree and branch are removed once reachability and cleanliness are
  proven.
- Model update endpoints as atomic provider, origin, and repository tuples,
  with GitLab and GitHub as equal independently verified release peers.
- Reorganize root help and documentation around Connect, Use every day,
  Recover, and Advanced paths without changing the existing command grammar.
- Make human-readable output adapt to narrow terminals without truncating text
  or changing JSON output.

### Fixed

- Pin release builds to Go 1.25.8, use one tracked provider-neutral release
  source manifest, and remove AppleDouble metadata before macOS packaging so
  the equal GitLab and GitHub release planes produce the same artifact bytes.
- Reject a release compiler or provider tuple that differs from the committed
  source contract, and omit forge-specific VCS metadata from portable binaries.
- Reset writable ownership before bounded CI Go-cache eviction, so a read-only
  module entry cannot abort a release package job.
- Verify every linked GitLab and GitHub release asset after creation or reuse;
  publication now fails closed when a release is incomplete or differs from
  locally validated artifacts.
- Pin release builds to Go 1.25.8, use one tracked provider-neutral release
  source manifest, and remove AppleDouble metadata before macOS packaging so
  the equal GitLab and GitHub release planes produce the same artifact bytes.
- Make the complete 15-artifact release matrix reproducible from one committed
  source epoch, including portable archives, macOS packages, Windows MSI
  metadata, checksums, and the SPDX SBOM.
- Keep GitLab package builds resilient to a transient module-proxy timeout
  without weakening the declared dependency source policy.
- Preserve the MSI PATH environment entry through deterministic package
  metadata and its install/uninstall execution sequence.
- Make route-doctor conflicts recommend the repair preview instead of an Air
  restore command that must fail while Air still selects AIGW at the top level.
- Keep the shallow branch-history fixture in `test-changelog.sh` independent
  of an outer GitLab or GitHub release-tag environment.
- Reconcile Codex projections as before-to-after transactions with sidecar
  writer attribution, guarded preimage checks, byte-exact rollback, and
  fail-closed handling of incomplete, foreign, or mode-mismatched state.
- Preserve Air's top-level provider/model selection and original bytes while
  staging or restoring its namespaced fallback.
- Mark GitHub releases created from SemVer prerelease tags as prereleases, while
  leaving GA releases unmarked.
- Resolve the newest published GitHub prerelease when GitHub's stable-only
  latest-release endpoint has no result, preserving the independent peer update
  contract for prerelease-only release streams.
- Add a disposable-volume macOS native-package acceptance lane with an owned
  uninstaller and explicit RC-versus-GA evidence boundaries.
- Build the shallow-history changelog regression from an independent complete fixture, so both GitHub and GitLab release gates exercise the same recoverable history boundary.
- Make the GitHub release workflow install the supported Homebrew `msitools` formula, which provides `wixl`, and make the shallow-history changelog fixture reproduce CI safely.
- Remove repository-specific release endpoints from source builds. Published
  artifacts now receive their release host and project at build time; source
  builds fail closed until both are configured explicitly.
- Enforce the English-only canonical-surface rule for tracked text, including
  test fixtures, through the governance gate.
- Reject disagreeing peer tags or platform artifact bytes before installation;
  retain single-peer updates only when the other configured peer is unavailable.

### Security

- Require every tag pipeline to verify that its exact annotated release tag carries an SSH signature trusted by the repository-owned signer anchor before packaging, publication, or GitLab Release creation. An unsigned or untrusted tag now fails closed.

[Unreleased-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.6.1...main
[Unreleased-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.6.1...main
[0.6.1-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.6.0...v0.6.1
[0.6.1-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.6.0...v0.6.1
[0.6.0-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.5.0...v0.6.0
[0.6.0-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.5.0...v0.6.0
[0.5.0-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.18...v0.5.0
[0.5.0-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.18...v0.5.0
[0.4.18-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.17...v0.4.18
[0.4.18-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.17...v0.4.18
[0.4.17-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.16...v0.4.17
[0.4.17-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.16...v0.4.17
[0.4.16-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.15...v0.4.16
[0.4.16-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.15...v0.4.16
[0.4.15-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.14...v0.4.15
[0.4.15-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.14...v0.4.15
[0.4.14-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.13...v0.4.14
[0.4.14-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.13...v0.4.14
[0.4.13-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.12...v0.4.13
[0.4.13-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.12...v0.4.13
[0.4.12-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.11...v0.4.12
[0.4.12-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.11...v0.4.12
[0.4.11-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.10...v0.4.11
[0.4.11-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.10...v0.4.11
[0.4.10-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.9...v0.4.10
[0.4.10-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.9...v0.4.10
[0.4.9-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.8...v0.4.9
[0.4.9-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.8...v0.4.9
[0.4.8-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.7...v0.4.8
[0.4.8-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.7...v0.4.8
[0.4.7-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.6...v0.4.7
[0.4.7-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.6...v0.4.7
[0.4.6-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.5...v0.4.6
[0.4.6-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.5...v0.4.6
[0.4.5-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.4...v0.4.5
[0.4.5-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.4...v0.4.5
[0.4.4-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.3...v0.4.4
[0.4.4-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.3...v0.4.4
[0.4.3-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.2...v0.4.3
[0.4.3-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.2...v0.4.3
[0.4.2-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.4.1...v0.4.2
[0.4.2-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.4.1...v0.4.2
[0.4.1-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.3.5...v0.4.1
[0.4.1-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.3.5...v0.4.1
[0.3.5-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.3.4...v0.3.5
[0.3.5-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.3.4...v0.3.5
[0.3.4-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.3.3...v0.3.4
[0.3.4-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.3.3...v0.3.4
[0.3.3-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.3.1...v0.3.3
[0.3.3-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.3.1...v0.3.3
[0.3.1-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.3.0...v0.3.1
[0.3.1-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.3.0...v0.3.1
[0.3.0-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.2.0...v0.3.0
[0.3.0-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.2.0...v0.3.0
[0.2.0-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.2.0-rc.3...v0.2.0
[0.2.0-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.2.0-rc.3...v0.2.0
[0.2.0-rc.3-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.2.0-rc.2...v0.2.0-rc.3
[0.2.0-rc.3-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.2.0-rc.2...v0.2.0-rc.3
[0.2.0-rc.2-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.2.0-rc.1...v0.2.0-rc.2
[0.2.0-rc.2-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.2.0-rc.1...v0.2.0-rc.2
[0.2.0-rc.1-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0...v0.2.0-rc.1
[0.2.0-rc.1-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0...v0.2.0-rc.1
[0.1.0-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.118...v0.1.0
[0.1.0-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.118...v0.1.0
[0.1.0-rc.118-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.117...v0.1.0-rc.118
[0.1.0-rc.118-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.117...v0.1.0-rc.118
[0.1.0-rc.117-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.116...v0.1.0-rc.117
[0.1.0-rc.117-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.116...v0.1.0-rc.117
[0.1.0-rc.116-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.115...v0.1.0-rc.116
[0.1.0-rc.116-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.115...v0.1.0-rc.116
[0.1.0-rc.115-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.114...v0.1.0-rc.115
[0.1.0-rc.115-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.114...v0.1.0-rc.115
[0.1.0-rc.114-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.113...v0.1.0-rc.114
[0.1.0-rc.114-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.113...v0.1.0-rc.114
[0.1.0-rc.113-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.112...v0.1.0-rc.113
[0.1.0-rc.113-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.112...v0.1.0-rc.113
[0.1.0-rc.112-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.110...v0.1.0-rc.112
[0.1.0-rc.112-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.110...v0.1.0-rc.112
[0.1.0-rc.110-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.109...v0.1.0-rc.110
[0.1.0-rc.110-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.109...v0.1.0-rc.110
[0.1.0-rc.109-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.108...v0.1.0-rc.109
[0.1.0-rc.109-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.108...v0.1.0-rc.109
[0.1.0-rc.108-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.107...v0.1.0-rc.108
[0.1.0-rc.108-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.107...v0.1.0-rc.108
[0.1.0-rc.107-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.106...v0.1.0-rc.107
[0.1.0-rc.107-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.106...v0.1.0-rc.107
[0.1.0-rc.106-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.105...v0.1.0-rc.106
[0.1.0-rc.106-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.105...v0.1.0-rc.106
[0.1.0-rc.105-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.104...v0.1.0-rc.105
[0.1.0-rc.105-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.104...v0.1.0-rc.105
[0.1.0-rc.104-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.103...v0.1.0-rc.104
[0.1.0-rc.104-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.103...v0.1.0-rc.104
[0.1.0-rc.103-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.102...v0.1.0-rc.103
[0.1.0-rc.103-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.102...v0.1.0-rc.103
[0.1.0-rc.102-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.101...v0.1.0-rc.102
[0.1.0-rc.102-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.101...v0.1.0-rc.102
[0.1.0-rc.101-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.100...v0.1.0-rc.101
[0.1.0-rc.101-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.100...v0.1.0-rc.101
[0.1.0-rc.100-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.99...v0.1.0-rc.100
[0.1.0-rc.100-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.99...v0.1.0-rc.100
[0.1.0-rc.99-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.98...v0.1.0-rc.99
[0.1.0-rc.99-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.98...v0.1.0-rc.99
[0.1.0-rc.98-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.97...v0.1.0-rc.98
[0.1.0-rc.98-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.97...v0.1.0-rc.98
[0.1.0-rc.97-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.96...v0.1.0-rc.97
[0.1.0-rc.97-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.96...v0.1.0-rc.97
[0.1.0-rc.96-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.95...v0.1.0-rc.96
[0.1.0-rc.96-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.95...v0.1.0-rc.96
[0.1.0-rc.95-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.94...v0.1.0-rc.95
[0.1.0-rc.95-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.94...v0.1.0-rc.95
[0.1.0-rc.94-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.93...v0.1.0-rc.94
[0.1.0-rc.94-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.93...v0.1.0-rc.94
[0.1.0-rc.93-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.92...v0.1.0-rc.93
[0.1.0-rc.93-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.92...v0.1.0-rc.93
[0.1.0-rc.92-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.91...v0.1.0-rc.92
[0.1.0-rc.92-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.91...v0.1.0-rc.92
[0.1.0-rc.91-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.90...v0.1.0-rc.91
[0.1.0-rc.91-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.90...v0.1.0-rc.91
[0.1.0-rc.90-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.89...v0.1.0-rc.90
[0.1.0-rc.90-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.89...v0.1.0-rc.90
[0.1.0-rc.89-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.88...v0.1.0-rc.89
[0.1.0-rc.89-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.88...v0.1.0-rc.89
[0.1.0-rc.88-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.87...v0.1.0-rc.88
[0.1.0-rc.88-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.87...v0.1.0-rc.88
[0.1.0-rc.87-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.86...v0.1.0-rc.87
[0.1.0-rc.87-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.86...v0.1.0-rc.87
[0.1.0-rc.86-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.85...v0.1.0-rc.86
[0.1.0-rc.86-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.85...v0.1.0-rc.86
[0.1.0-rc.85-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.84...v0.1.0-rc.85
[0.1.0-rc.85-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.84...v0.1.0-rc.85
[0.1.0-rc.84-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.83...v0.1.0-rc.84
[0.1.0-rc.84-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.83...v0.1.0-rc.84
[0.1.0-rc.83-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.82...v0.1.0-rc.83
[0.1.0-rc.83-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.82...v0.1.0-rc.83
[0.1.0-rc.82-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.77...v0.1.0-rc.82
[0.1.0-rc.82-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.77...v0.1.0-rc.82
[0.1.0-rc.77-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.76...v0.1.0-rc.77
[0.1.0-rc.77-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.76...v0.1.0-rc.77
[0.1.0-rc.76-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.75...v0.1.0-rc.76
[0.1.0-rc.76-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.75...v0.1.0-rc.76
[0.1.0-rc.75-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.74...v0.1.0-rc.75
[0.1.0-rc.75-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.74...v0.1.0-rc.75
[0.1.0-rc.74-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.71...v0.1.0-rc.74
[0.1.0-rc.74-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.71...v0.1.0-rc.74
[0.1.0-rc.71-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.70...v0.1.0-rc.71
[0.1.0-rc.71-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.70...v0.1.0-rc.71
[0.1.0-rc.70-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.69...v0.1.0-rc.70
[0.1.0-rc.70-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.69...v0.1.0-rc.70
[0.1.0-rc.69-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.68...v0.1.0-rc.69
[0.1.0-rc.69-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.68...v0.1.0-rc.69
[0.1.0-rc.68-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.67...v0.1.0-rc.68
[0.1.0-rc.68-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.67...v0.1.0-rc.68
[0.1.0-rc.67-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.66...v0.1.0-rc.67
[0.1.0-rc.67-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.66...v0.1.0-rc.67
[0.1.0-rc.66-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.65...v0.1.0-rc.66
[0.1.0-rc.66-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.65...v0.1.0-rc.66
[0.1.0-rc.65-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.64...v0.1.0-rc.65
[0.1.0-rc.65-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.64...v0.1.0-rc.65
[0.1.0-rc.64-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.63...v0.1.0-rc.64
[0.1.0-rc.64-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.63...v0.1.0-rc.64
[0.1.0-rc.63-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.62...v0.1.0-rc.63
[0.1.0-rc.63-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.62...v0.1.0-rc.63
[0.1.0-rc.62-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/compare/v0.1.0-rc.58...v0.1.0-rc.62
[0.1.0-rc.62-github]: https://github.com/HengYangDS/aigw-cli/compare/v0.1.0-rc.58...v0.1.0-rc.62
[0.1.0-rc.58-gitlab]: http://4729517a35c9464057dd8bf11a2c1544.a70332871c2f12244dabf9871e337184.private-peer.invalid/-/tags/v0.1.0-rc.58
[0.1.0-rc.58-github]: https://github.com/HengYangDS/aigw-cli/commits/v0.1.0-rc.58
