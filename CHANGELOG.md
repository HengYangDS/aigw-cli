# Changelog

All notable, user-relevant changes are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/), and versions follow
[Semantic Versioning](https://semver.org/). The first versioned section may be the single
pending release named by `VERSION`. Older headings require published tags;
local-only tags are not release history, and their changes belong in the next
release. Version headings stay local, and this file names no publication peer. A
heading is not publication proof; artifact publication, platform acceptance,
signing, and GA status remain separate evidence.

## [Unreleased]

### Changed

- Lock ETHOS `0.3.0-beta.3` instead of `0.3.0-beta.2` and rebind the hook runtime to it. No
  specification requirement changes (`skip_specs`).
- The shipped team file follows the 2026-12-28 catalog reading. No curated model moved: DMXAPI added the
  Sonnet 5.5 listing `DMXAPI-cls-5-5`, the decision model `decision-model` and the music model
  `happyshrimp-2.0`, and dropped `DMXAPI-deepseek-v4-flash` and `gemini-2.5-pro`; AIHubMix added the
  coding model `coze-2-2-turbo` and dropped the unheld `gpt-5.6-sol-disc`; UCloud and Suhe.AI changed no
  listing. The catalogs were re-read on 2026-12-28T06:38:18Z. The released program does not change.
- The repository pins ETHOS `github:HengYangDS/ethos` at 0.3.0-beta.2 and locks its linux-arm64,
  linux-x64 and macos-arm64 archives. The locked supply moves to the latest stable releases the
  24-hour floor admits: `node` 26.15.1, `uv` 0.14.0, `cue` 0.18.1, `gh` 2.108.0, `goreleaser`
  2.20.7, `syft` 1.58.0, `editorconfig-checker` 4.1.0 and `osv-scanner` 2.8.1 in the Mise lock;
  `jdx/mise-action` v5.7.0 in the CI model; `@fission-ai/openspec` 2.4.2 and `js-yaml` 5.6.1 in
  `package-lock.json`; and `bubbletea` v2.4.1, `bitset` v1.30.2, `x/ansi` v0.12.2, `x/crypto`
  v0.62.0, `go-runewidth` v0.0.34, `go-colorful` v1.5.0, `ultraviolet`, `terminfo` and `objx`
  v0.9.0 in the Go module graph. The design rules take the shared derived-measures rule of the
  0.3.0-beta.1 paradigm; the 0.3.0-beta.2 paradigm reports no required gap. No product behavior
  changes.
- The shipped team file follows the 2026-12-25 catalog reading. No curated model moved: UCloud added the
  real-time voice listing `doubao-seed-realtime-1.0`, the Seedance video listing `doubao-seedance-2-6-flash-261215`,
  the Flash tiers `hy4.1-flash` and `kimi-k3.2-flash`, and the embedding and rerank listings
  `qwen3.7-text-embedding` and `qwen3.7-text-rerank`, and dropped the deprecated `gemini-4-argon` and
  `gemini-4-hydrogen`; AIHubMix added the economy serving tier `oc-deepseek-v4-1-flash-economy` and dropped the
  unheld `gpt-5.6-sol-pro` and `toolcall-free`; DMXAPI and Suhe.AI changed no listing. The catalogs were re-read
  on 2026-12-25T09:19:26Z. The released program does not change.
- The shipped team file holds the newest route of each Claude line on UCloud: Claude Opus 5.6 and Claude Sonnet 5.6 join its Anthropic Messages holds, the Claude Opus 5.5 and Claude Sonnet 5.5 families leave, and the Claude and Claude Desktop recommendations name `ucloud/claude-opus-5-6` as the UCloud alternative. The 5.6 routes are held without `tool_search` until a native Claude Desktop session qualifies it, so Desktop host tool search stays off for the UCloud Claude profile until then.

### Fixed

- The Codex catalog probe starts the client through the runner that the adapter received instead of building its own process runner. Acceptance tests that inject a fake runner no longer start each test world's freshly written fixture binary, which made macOS Gatekeeper show code-evaluation dialogs. Production behavior is unchanged.
- A deleted Codex configuration or a missing ownership record now names the model catalog file beside it in its synchronization and withdrawal recoveries: the printed step deletes the catalog together with the record or with the lines marked "# managed by AIGW", and a refusal of unrecorded content is reported before the catalog reference is judged. A file at the managed catalog path that no record proves is AIGW's is refused with a step that restores the recorded bytes or deletes it when no record remains. The catalog probe keeps its 8 MiB stdout bound through a runner wrapper that forwards stdout limits.

## [0.20.0] - 2026-12-24

### Changed

- The repository pins ETHOS `github:HengYangDS/ethos` at 0.2.0 in `.config/mise/config.toml` and locks its
  linux-arm64, linux-x64 and macos-arm64 archives. The 0.2.0 paradigm
  scan reports no `screen-output` or `structured-logging` gap, so `.ethos/profile.toml` declares no `[screen]`
  modules.
- The shipped team file follows the 2026-12-24 catalog reading. No curated model moved: DMXAPI added
  two Seedance video listings and dropped `DMXAPI-cls-5-5`, UCloud added the GPT-Live 1.2 real-time
  voice listing and dropped the unheld `gemini-helium`, Suhe.AI dropped the uncurated `-pcp8` DeepSeek
  variant, and AIHubMix added the free `toolcall-free` listing and listed the free Nemotron 3 Ultra
  again. Restoring that family and qualifying it returned HTTP 404 at AIHubMix's Chat endpoint, so it
  stays out. The catalogs were re-read on 2026-12-24T06:43:45Z. The released program does not change.
- The shipped team file follows the 2026-12-23 catalog reading. AIHubMix no longer lists the free Nemotron 3 Ultra, so that family leaves the file. UCloud's newly listed Claude Opus 5.6 and Claude Sonnet 5.6 passed client-depth qualification on Claude Code but stay out until a native Claude Desktop session qualifies their `tool_search`, because holding them without it would turn Desktop host tool search off for UCloud's other Claude models; the Claude Opus 5.5 and Sonnet 5.5 families and `ucloud/claude-opus-5-5` as the UCloud alternative stay. DMXAPI's newly listed Gemini 4 Argon is deprecated by Google and stays out, as do the TTS listings. The catalogs were re-read on 2026-12-23T05:45:13Z. The released program does not change.
- The shipped team file follows the 2026-12-22 catalog reading. Claude Opus 5.6 and Claude Sonnet 5.6, generally
  available on 2026-12-21, replace Claude Opus 5.5 and Claude Sonnet 5.5 on DMXAPI, AIHubMix and Suhe.AI; UCloud
  lists no 5.6 and keeps 5.5. Claude Code and Claude Desktop now recommend Claude Opus 5.6. Gemini Helium is also
  held on the Anthropic Messages protocol on DMXAPI (with its ANT channel) and AIHubMix, and its three routes
  passed qualification on Claude Code and Hermes; UCloud's newly listed Helium is not yet qualified and stays
  out. The catalogs were re-read on 2026-12-22T08:03:11Z. The released program does not change.

## [0.19.0] - 2026-12-20

### Changed

- The shipped team file follows the 2026-12-20 catalog reading. DeepSeek V4.1 Flash 1214 replaces the undated
  DeepSeek V4.1 Flash on Suhe.AI, and the undated family leaves the file. Gemini Helium, which Google made generally
  available on 2026-12-18 as the successor of Gemini 4 Hydrogen, joins the Gemini line on DMXAPI, with its ANT
  channel, and AIHubMix; Gemini 4 Hydrogen and the deprecated Gemini 4 Argon leave the file, and Gemini Helium
  becomes the auxiliary model of Gemini 4 Carbon and Gemini 4 Neon. Codex and Hermes recommend GPT-6.3 Astra as
  their primary model, with UCloud, AIHubMix and Suhe.AI as alternatives; Claude Code and Claude Desktop keep
  Claude Opus 5.5. Other new entries are older, preview, thinking-variant, channel, decision, video or smaller
  sibling models and stay out. The catalogs were re-read on 2026-12-20T01:18:21Z. The released program does not
  change.
- The shipped team file follows the vendors' December releases read on 2026-12-17: GPT-6.3 Astra replaces GPT-6.2
  Astra on Suhe.AI, DeepSeek V4.1 Flash 1214 replaces the 1017 build on DMXAPI, and DMXAPI no longer lists plain
  Gemini 4 Argon, so its SSVIP channel is the only DMXAPI entry for that line. The catalogs were re-read on
  2026-12-17T07:03:56Z. A model below the vendor's most capable generally available line, a Turbo tier, and the
  search, image, audio, video and free channels stay out. The released program does not change.
- **Breaking:** the GitLab release peer is retired. Release sources come only from GitHub, so `aigw self update`
  and release construction refuse, naming it, when `AIGW_GITLAB_RELEASE_ORIGIN` or `AIGW_GITLAB_RELEASE_REPOSITORY`
  is set, and `.ethos/release.toml` declares GitHub alone. The GitLab transport, credential, runner-admission and
  tooling paths leave with it.
- **Breaking:** `aigw credential <client> <fingerprint>` refuses when its standard output is an interactive terminal,
  writes no Token, and names `aigw check <client> --depth local`. Clients read it through a pipe, which behaves as
  before.

### Fixed

- `aigw client list` reports a client whose program or extensions directory cannot be inspected as that problem instead of a missing program, and its JSON item carries the problem as `problem` (schema_version 4).
- `aigw config rollback` names the protocol of each restored selection and of the selection it replaces when they differ, in its report and as `protocol` and `replaces_protocol` in JSON (schema_version 4).
- A setup or a client selection that fails after a client file could not be restored keeps each Token it stored whose
  provider the restored configuration still names, and names those providers; the client file may still read that Token
  through the credential entrypoint, which AIGW already keeps in that case. It no longer reports the credentials as
  rolled back.
- `aigw check claude --depth client` starts Claude Code without the caller's `ANTHROPIC_CUSTOM_HEADERS`, so the
  caller's headers do not reach the selected provider; a failed check names the variable it left out, never its
  value.
- Guided `aigw setup` checks the client at the endpoint depth, one authenticated request without a model, so it
  spends no inference quota. A passed endpoint check, from setup or from `aigw check --depth endpoint`, names the
  model-depth check as its next step.
- When guided `aigw setup` stops before a model and saving the provider fails after it stored the Token, it removes
  the Token again and states that nothing was saved.
- `aigw self uninstall` counts a dangling symbolic link at the program path as the program file in its preview and
  in its result, so both report `program_found` true and uninstalling removes the link.
- A withdrawal from Claude Desktop, Codex or Hermes refuses, naming the file and the missing ownership record, when
  the client file still holds AIGW's settings without its record instead of reporting that there was nothing to
  remove; Claude Code's refusal names every managed environment key to remove by hand. A Claude Code withdrawal
  without its record keeps the user's own `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_API_KEY` and `ANTHROPIC_MODEL`.
- `aigw self uninstall` withdraws AIGW's settings from client files even when `aigw.toml` is absent, refuses before
  removing the program when a client file cannot be withdrawn, and reports only the clients whose files it changed.
- `aigw self uninstall --path` refuses a path that is not the program running the command before it changes any
  client file. A symbolic or hard link to the running program is admitted, and only the link is removed. A program
  path with no folder is refused instead of writing the rollback copy in the working directory.
- Disabling the last enabled client, and uninstalling without a configuration, remove AIGW's versioned credential
  readers and receipts under the credential data folder; foreign or incomplete entries stay and are named.
  `aigw self uninstall` reports the folder, the readers and bytes removed, and the entries kept.

## [0.18.3] - 2026-12-15

### Changed

- The shipped team file follows the vendors' December releases read on 2026-12-15: GPT-6.3 Astra replaces GPT-6.2
  Astra on DMXAPI, UCloud and AIHubMix, with GPT-6.2 Astra kept on Suhe.AI until its catalog lists the successor,
  and DeepSeek V4.1 Flash 1214 replaces the 1017 build on UCloud and AIHubMix. The catalogs were re-read on
  2026-12-15T02:30:46Z. A model that a provider does not list yet, a preview, and the image, audio, video and free
  channels stay out. The released program does not change.
- Two supply rows move to the releases whose declared 24-hour age ended on 2026-12-15: `glab` 1.138.0 to
  1.139.0, which GitLab dates 2026-12-14T03:02:15Z while Mise's own answer still names 1.138.0, and `prettier`
  3.10.2 to 3.10.3, dated 2026-12-14T03:00:08Z by npm. `jdx/mise-action` v5.6.1 stays at v5.6.0 and the Mise
  image 2026.12.8 stays at 2026.12.7: both are past the age, and Actions and images keep deliberate admission.
  Relocking `glab` also dropped 24 `checksum_source = "mise-versions"` lines written by the 2026-12-13
  `bind-ethos-beta-15` Change for eight tools; the current Mise writer no longer emits that field, and the
  lock-refresh acceptance proves the omission matches the generator. The released program does not change.
- The deliberately admitted supply rows move to the newest releases past the release age: the Renovate
  image 45.32.2 with its manifest digest, Codex 0.177.4 and Claude Code 2.1.346 for real-client acceptance,
  and Hermes v1.0.3, whose installer script is unchanged. Renovate 45.34.3 is inside the release age until
  2026-12-15T13:19Z. The released program does not change.
- CI runs Mise 2026.12.7 in every job on both Forges, and GitHub's jobs install it with mise-action 5.6.0.
  GitLab's macOS host moved to that release on 2026-12-13 UTC, after which every GitLab macOS job stopped at its
  Mise check until this change. The released program does not change.
- `AGENTS.md` opens with the paragraph ETHOS's repository paradigm declares for every governed agent entry, and its
  "Governance entry" section keeps only what is AIGW's own: the installation `ethos/runtime/CURRENT` selects, the
  quality policies in `.config/checks/`, and where local Skills and runtime assets live. No product behavior changes.
- The pinned Hermes native client release moves from v0.23.6 to v1.0.0: the CUE authority names that tag's commit
  `2e0157dd…` and the SHA-256 of its `scripts/install.sh` `834210f0…`, and the native journey installs the release
  through the vendor's own installer and passes on it. No product behavior changes.
- The repository declares the ETHOS release it is governed by: `.config/mise/config.toml`
  pins `github:HengYangDS/ethos` 0.2.0-beta.15 as ETHOS's own `repair-paradigm --pin`
  writes it, and the lock records each platform's published checksum and that the
  archive was verified against its GitHub attestation, so `mise exec -- ethos` runs
  the release `ethos/runtime/CURRENT` selects. A locked install of a tool not yet
  installed verifies its recorded provenance again. A GitHub attestation is looked up
  through the GitHub API: on GitHub jobs with the workflow's token, and on a developer's
  machine with the token Mise finds or anonymously. GitLab jobs, which hold no GitHub token,
  trust what the lock recorded. ETHOS's own releases do not wait for the release age,
  and Renovate leaves the ETHOS pin to ETHOS. No product behavior changes.
- Formatting has one owner, ETHOS's format ownership. `mise run check` and hosted CI run
  `ethos lane format --check`, and `mise run fix` applies it; official OpenSpec artifacts
  keep their authors' bytes. `go run ./tools/ci format` and `check-format`, the Prettier
  adapter and its scope file are removed. No product behavior changes.
- Documentation pages sit in the directory of the role their front matter declares: the product
  vocabulary and the team file move to `docs/reference/`, the terminal experience to
  `docs/architecture/`, and the Forge and real-client procedures to `docs/guides/`. The operations
  index folds into the guides index, and `concepts/`, `experience/` and `operations/` are removed.
  Every tracked link and the glossary reader follow the pages.
- The locked supply moves to nine latest stable releases: `uv` 0.13.15, `gh` 2.107.0 and
  `goreleaser` 2.20.6 in the Mise lock; `bubbletea` v2.3.0, `go-runewidth` v0.0.33,
  `go-keyring` v0.2.9 and `bitset` v1.30.0 in the Go module graph; `@fission-ai/openspec`
  2.4.1, which pins `skills` 1.9.1; and the `tar` override 8.1.8. `jdx/mise-action` stays at
  v5.6.0 because v5.6.1 is inside the release age until 2026-12-15T01:29Z, and the Mise
  image 2026.12.8, `glab` 1.139.0 and `prettier` 3.10.3 wait for theirs. The native client
  pins and the Renovate image wait for deliberate admission. No user-facing behavior change
  is intended.

### Fixed

- A client's auxiliary model no longer depends on the order in which models are listed. Of the auxiliary
  family's models on the selected provider and protocol, AIGW takes the one whose model ID equals the family ID,
  and otherwise the first in configuration order. Before, it took the first listed, so reordering models for
  reading, which DR-0012 declares display order, could change which model did a client's background work: a
  provider listing `claude-haiku-5-5-cc` before `claude-haiku-5-5` now gives `claude-haiku-5-5`. Two resolutions
  that agree now always compare equal, so an unchanged selection cannot cause a client's files to be rewritten.

## [0.18.2] - 2026-12-09

### Changed

- CI runs Mise 2026.12.5 in every job on both Forges, and GitHub's jobs install
  it with mise-action 5.6.0. GitLab's macOS jobs verify the host's shared
  Homebrew Mise instead of a copy AIGW kept per release; that copy and its
  directories are removed. The released program does not change.
- AIGW is built with Go 1.27.5, whose release note names security fixes to
  `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart` and `net/http`.
  It is taken inside the 24-hour release age because it is a security fix.

## [0.18.1] - 2026-12-08

### Changed

- Repository supply moved to the latest stable releases the 24-hour release age admits: uv 0.13.13, gh 2.106.1 and
  GoReleaser 2.20.5 in the Mise configuration, `js-yaml` 5.5.1, six Go modules including `sshsig` v0.6.0 and
  `bubbletea` v2.2.0, Codex 0.174.0 and Claude Code 2.1.337 for native acceptance, and the Renovate image 45.19.1.
  The root package manifest declares `"license": "MIT"`, the expression the tracked LICENSE already grants. No
  product behavior changes.

## [0.18.0] - 2026-12-08

### Changed

- **Breaking (repository only):** `manifests/team.toml` is now generated, never hand-edited. `tools/team` derives it
  byte for byte from two committed inputs, `manifests/curation.toml` and `manifests/team-observation.toml`, and the
  repository's quality gate fails while the shipped file differs from the projection. An entry is emitted only with a
  current, passing client-turn qualification of the definition the provider's catalog lists; the shipped file's model
  set changes accordingly, and entries with no such qualification are gone. A line whose provider documents a context
  window below the default declares that window, with its source, in `manifests/curation.toml`, and the generated file
  carries it, so the nine declarations of 0.17.0 stay. The command tree, the team file's schema and
  `aigw setup --from` are unchanged.

## [0.17.0] - 2026-12-06

### Changed

- **Breaking:** a client's native warning or error no longer fails `aigw check <client> --depth client` by itself. It
  fails only when the diagnostic names a configuration key that AIGW writes for that client; every other diagnostic is
  a notice, shown with `--verbose` and in the JSON document at every depth, and the verdict then rests on the answer.
  Each adapter declares the keys it writes, from the same structures that write them, so a projection that writes an
  undeclared key fails a test. `aigw check`'s JSON document gains `clients[].notices` and moves to
  `schema_version` 8.

### Fixed

- `aigw provider balance`'s help example names the two providers the shipped team file gives a balance probe,
  `dmxapi` and `aihubmix`, instead of `dmxapi ucloud`, a provider the command can only report as having none.

## [0.16.0] - 2026-12-05

### Added

- **Breaking:** `aigw provider balance` reports AIHubMix's account balance through a bundled `aihubmix` balance probe,
  which the shipped team file declares for AIHubMix at `https://aihubmix.com`. It reads `GET /api/user/self` with the
  account's system access token, which AIHubMix generates on its settings page and which
  `aigw provider edit aihubmix --balance-token-stdin` stores without a user ID. AIHubMix lists no key by which AIGW
  could find its Token, so the report has no Token quota and says so; that is not a failure. The JSON document of
  `aigw provider balance` moves to `schema_version` 3: `token` is absent for a provider that reports no Token quota.

### Changed

- **Breaking:** A balance credential needs a user ID only where the provider's balance probe reads one, as DMXAPI's
  does. `aigw provider edit` refuses `--balance-user-id` for a probe that reads none, and `--balance-token-stdin`
  without it for a probe that reads one, after reading the configuration and before reading the balance token;
  `--balance-user-id` without `--balance-token-stdin` is still refused first. The environment backend reads
  `AIGW_BALANCE_TOKEN_<PROVIDER>` alone for such a probe, and every fix names only the variables and flags that the
  provider's probe reads. `aigw provider balance` reads the provider's Token only for a probe that looks it up.

### Fixed

- `aigw provider balance` no longer reports a balance of zero when DMXAPI's account API answers without the account's
  quota; it fails and points at the balance probe's settings. An answer without `success` is no longer reported as a
  refusal of the balance credentials, and a refusal without a message says "no reason given".
- `aigw check <client> --depth client --verbose` shows the client's own lines, the answer first, for every answer that
  it does not accept: an answer without AIGW's marker from Claude Code, Codex or Hermes, each refusal of a Hermes
  auxiliary slot, with the start of the slot's answer or of its exception, and Hermes's own warnings, which now get
  the same explanation as Codex's and Claude Code's. These failures kept no lines before, so an intermittent one left
  nothing to read. A Codex final response of up to 2 KiB is now read before it is judged. The lines stay bounded, redacted and shown only with `--verbose`, also in `--json` as
  `failure.client_report`. AIGW's messages still carry none of the client's sentences, and every verdict is unchanged.

## [0.15.1] - 2026-12-04

### Changed

- The shipped team file follows each provider's lines and vendors as of 2026-12-04. GLM-5.4 replaces GLM-5.3 on
  DMXAPI, UCloud and AIHubMix, MiniMax M4 replaces MiniMax M3.1 Flash on all three, and Step 5 replaces Step 3.7 Flash
  on DMXAPI and joins on AIHubMix, declaring no context window: StepFun documents 1M tokens. Gemini 4 Carbon joins on
  UCloud, and DMXAPI's SSVIP and ANT channels of Gemini 4 Hydrogen and Gemini 4 Neon join on DMXAPI. Two vendors join:
  Amazon with Ergo 1.0 on AIHubMix and UCloud, and RadixArk with DaisyRose-27B on AIHubMix, with a context window of
  262,144. Applying the file keeps your clients' explicit selections of a model that leaves.

### Fixed

- The Codex check at the client depth passes when the operator's configuration sets an approval policy that asks a
  person. Codex 0.174 warns that `codex exec` rejects approval requests under such a policy, and the check failed on
  that warning; its first and resumed turns now run with approval disabled on the command line, and no configuration
  file changes.

## [0.15.0] - 2026-12-04

### Changed

- `aigw check hermes --depth client` now also proves the auxiliary slots that
  AIGW writes. After the chat turn, it makes one short request through Hermes's
  own auxiliary client for each of `approval`, `title_generation` and
  `compression` that AIGW wrote, with the timeout that Hermes gives that task,
  and passes only when Hermes serves it on the route that AIGW wrote, without
  falling back to another, and the answer returns the verification marker. A
  failure names the slot and its cause. A slot that the user set is neither
  written nor probed, and the verification scope names the slots proved. Each
  check now spends one short request per written slot.

## [0.14.1] - 2026-12-01

### Fixed

- `aigw check hermes --depth client` no longer links the operator's Hermes
  dependency state into its verification home. A dependency sync in that home
  could make Hermes delete the operator's selected environment through the
  link. Verification now copies the selected environment into the home, a
  per-file clone where the file system offers one, and starts Hermes on the
  copy with a private install-state folder, so Hermes repairs, builds and
  removes nothing in the operator's install. It refuses before starting Hermes
  when the selected environment is missing or incomplete, naming
  `hermes pm repair`, and when the installed Hermes predates 0.23.5, the first
  release that honours the private folder.

## [0.14.0] - 2026-11-30

### Added

- **Breaking:** A family may name its auxiliary family with `auxiliary`, the
  smaller family that a client runs its background work on. The selected
  provider's first model of that family on the selected protocol, in
  configuration order, is the client's auxiliary model. Claude Code runs its
  background work and its `haiku` alias on it, through
  `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` in its settings; Hermes runs approval,
  title generation and compression on it, through `provider` and `model` in
  those three auxiliary blocks. AIGW records each of these settings beside the
  client file, writes no value over one that the user set, and leaves
  compression as the file holds it while the auxiliary model's window is below
  Hermes's compression threshold. The team file names an auxiliary family for
  the Claude, GPT and Gemini families. A previous release refuses a
  configuration that declares `auxiliary`; restore one without it before
  rolling back, and the previous release then keeps every auxiliary setting as
  this release wrote it.
- `aigw status`, `aigw check` and every selection preview name each client's
  auxiliary model as `auxiliary_model`, or say in `auxiliary_detail` why the
  client has none. `auxiliary_detail` also names a setting that still holds an
  earlier auxiliary model, such as after a model chosen in Hermes, until
  `aigw sync` replaces it; the client stays ready meanwhile. Their text says
  the same in one line per client. The documents' `schema_version` is 6 for
  `aigw status` and the previews, and 7 for `aigw check`.
- `aigw check --depth client` runs Claude Code once on its `haiku` alias,
  when its settings name the auxiliary model, and confirms that the request
  names that model; the check's result names the Claude Code version.

## [0.13.1] - 2026-11-30

### Changed

- On macOS, AIGW flushes each file that it replaces, such as its
  configuration, client files, rollback copies and an update's staged program,
  with a write barrier instead of waiting until the drive has written its
  whole cache. On APFS and HFS with Apple storage, after a power loss the file
  still holds its previous or its complete new content; a file system that
  refuses the barrier gets the full flush as before. Token files keep the full
  flush, so a Token change is still on permanent storage when the command
  returns.

## [0.13.0] - 2026-11-28

### Changed

- **Breaking:** Codex's model picker lists the models of the selected
  provider that Codex can describe, chosen by the rule that already chooses
  the models of Claude Code and Claude Desktop: the selected model and the
  first model of each other family on Codex's protocol, in configuration
  order, where Codex's own table holds the model or its family. Each carries
  its declared context window, AIGW's default of 1,000,000 tokens where it
  declares none. Every other entry of Codex's table, its bundled models
  included, stays in the table that AIGW projects but is hidden from the
  picker, so Codex still finds the models it uses for review and memories by
  their slugs. A bundled model that the configuration does not hold leaves the
  picker until `aigw model add` adds it; a provider none of whose models Codex
  can describe leaves the picker with no entry, while the selected model runs
  as before. A change to the listed models or to a listed model's window now
  updates Codex's table wherever that table describes the model.
- A command starts each unchanged Codex program once to read its version and
  model table, instead of once for each preparation of each Codex target in
  its plan and again in its apply. The plan, the apply and the check of one
  command now act on the same answer for an unchanged program, a failure
  included. A program counts as
  changed when its configured path, the file that the path resolves to, the
  file's bytes or the version that its package manifest declares changes;
  the next command reads it again in any case.

## [0.12.0] - 2026-11-28

### Changed

- **Breaking:** `aigw.toml` and team files move to `version = 9`. Every
  command that reads the configuration refuses a version 8 file before reading
  anything else, changes no file, and names the four edits that schema 9
  needs: set `version = 9`; rename each client's `executable` to `program`, or
  to `extensions` naming the editor's extensions directory where the path lies
  inside a version of an editor extension; delete `authentication` and
  `model_provider` wherever they appear; delete each client's `forwarding` and
  set it again with `aigw client edit <client> --via <root>`. A team file's
  refusal names its own edits. AIGW never rewrites the file itself. Keep a
  copy of `aigw.toml` before the edit: a release before this one refuses a
  version 9 file, so `aigw self rollback` admits it once the copy is restored,
  and its refusal says so. A leftover key is refused with its line, and a leftover `forwarding` table
  with the command that sets it again. The
  credential reader is the exception: it serves running sessions from either
  version, so they keep their Token through the upgrade while their provider
  and its endpoint stay. It never read `program`, and it no longer reads
  `authentication`, which every other command refuses.
  ```toml
  version = 9

  [clients.codex]
  enabled = true
  program = "/opt/homebrew/bin/codex" # was: executable = "/opt/homebrew/bin/codex"
  ```
- **Breaking:** a client declares its program by `program`, an absolute path,
  or by `extensions`, an editor's extensions directory, one of the two or
  neither. AIGW reads the declaration and never rewrites it. For `extensions`,
  each command takes the newest installed version of the client's extension
  for this host (Codex `openai.chatgpt`, Claude Code `anthropic.claude-code`),
  leaving out versions that the editor lists as obsolete, and stops the client
  when that version holds no program rather than take a lower one; a directory
  that does not exist is reported as such. A `program` inside a version of an
  editor extension is refused when the file loads, with the `extensions`
  declaration that names its directory, and `extensions` is refused for a
  client without an editor extension. A client that declares neither adopts
  the program found on the PATH, outside any editor extension, or at its fixed
  application path, once, writes it as `program` and says so: JSON gains
  `adopted_programs`, and human output an "Adopted program" section.
- **Breaking:** `aigw client enable` and `aigw client edit` take
  `--program <path>` or `--extensions <dir>`, which exclude each other;
  `--executable` is gone. A versioned path inside an extensions directory given
  to `--program` is refused with the `--extensions` command that declares the
  same program. `aigw client enable` no longer requires a program: a client
  enabled without one adopts it at its first convergence or stops with the
  repair. Every repair that named `--executable` names `--program`.
- **Breaking:** forwarding names the forwarding service's root, as in
  `aigw client edit codex --via http://127.0.0.1:8792`, and `forwarding` in
  `aigw.toml` is that one string. AIGW composes each destination from the
  selected provider's Responses endpoint as
  `<root>/<scheme>/<authority>/<base path>`, the grammar of
  openai-responses-proxy 8.0.0, which refuses the provider-named routes. The
  forwarding now stays when the client changes model, provider or provider
  endpoint, its destination following the new upstream. A command whose
  upstream the grammar cannot name, such as a model on another protocol than
  Responses, is refused before any change, as is a non-ASCII host, an empty
  path segment or plain `http` to a host other than `127.0.0.1`, `localhost`
  or `[::1]`; `--via` for a selection that the forwarding cannot carry names
  the `aigw use` to make first. A synchronization that follows such a model
  chosen in the client drops the forwarding and reports `forwarding_cleared`.
  A client whose file lists several providers' models, as Hermes's does,
  reaches each other provider through the root when the grammar names its
  endpoint and directly otherwise. Only Responses traffic forwards: Claude Code
  and Claude Desktop refuse `--via`. A provider endpoint that names a
  forwarding route, such as `http://127.0.0.1:8792/<provider>/v1`, goes back to
  the provider's own URL, and the client takes `--via` instead; sessions that
  use that provider need a restart, since their credential command names the
  old endpoint.
- **Breaking (output):** `aigw client list` and `aigw client edit` JSON move to
  `schema_version` 3 and carry `program` and `extensions` in place of
  `executable`; `aigw client edit` also names the composed
  `forwarding_destination`. `aigw use` drops `forwarding_cleared` and moves to
  5, `aigw provider edit` drops `cleared_forwarding` and moves to 4, and
  `aigw check` moves to 6 and `aigw status` to 5 without the client-native
  fields.
- Whether a client's files are projected follows its enabled state, its
  targets and AIGW's record, not a non-empty program path; a client whose
  declared program is missing is reported as stopped, and a client with no
  usable program is given the `--program` or `--extensions` step instead of a
  synchronization that would find nothing.

### Removed

- The release tool's candidate-only `forwarding-performance` scope and its
  `--performance-forwarding` flag: Claude Code, the client that it measured,
  no longer forwards.
- **Breaking:** the client-native Codex path: the client keys
  `authentication` and `model_provider`, the same keys of a team file's
  recommendation, and the Codex provider table that it wrote. Codex always
  receives AIGW's own provider table with the credential command.

## [0.11.0] - 2026-11-27

### Added

- A model can declare its context window, the number of tokens that AIGW tells
  Codex and Hermes to use for it. A model that declares none has 1,000,000.
  `aigw model add` and `aigw model edit` take `--context-window <tokens>`,
  `aigw model edit --default-context-window` removes the declaration, and a
  team file may declare `context_window` for a model. A window is a whole
  number of tokens from 64,000 to 100,000,000; a flag, a team file or
  `aigw.toml` with another number is refused, and the refusal names both
  bounds. `aigw model show` reports every model's window, and
  `aigw model list` shows a window that differs from the default. In JSON,
  each model of `aigw model list`, `show`, `add`, `edit` and `remove` gains
  `context_window`. `list` and `show` move to `schema_version` 3, and `add`,
  `edit` and `remove` to 4. `aigw.toml` holds the field only for a model that
  declares it.
- `aigw setup --from` names each model whose context window the team file
  changes, with the window before and after, in its preview and its result,
  under "Context windows"; its JSON gains `changed_windows` and moves to
  `schema_version` 6. The file's
  definition of a model still wins, so applying a team file again replaces a
  window that you declared for a model that the file defines.

### Changed

- **Breaking:** a configuration, a team file or an `aigw config export` in
  which a model declares `context_window` needs this release or later. It is
  still `version = 8`, and 0.10.0 refuses it as it refuses any field that it
  does not define: a team file with "schema 8 does not define the field
  providers.models.context_window". So a member still on 0.10.0 cannot apply
  the shipped team file, which now declares windows, and `aigw self rollback`
  to 0.10.0 stops before it changes anything while a model declares a window.
  Remove the declarations first with
  `aigw model edit --default-context-window`, or restore a configuration
  without them with `aigw config rollback`.
- Codex runs the selected model at its declared context window. In the model
  table that AIGW writes for Codex, the entry that describes the selected model
  carries the declared window as `context_window` and `max_context_window`, so
  at 1,000,000 Codex counts 950,000 tokens as usable and starts compaction at
  900,000, where the family's own entry gave 272,000 or 500,000. Codex's table
  describes families, not every provider's model: for a model whose family it
  lacks, AIGW writes no entry, and Codex chooses the window itself whatever the
  model declares. A check of its own in `aigw check codex` reports the window
  that the model's entry carries, or that the table has no entry for the model,
  or, where AIGW writes no table (a `model_catalog_json` of your own, or one of
  Codex's own model providers), that Codex is not given the declared window.
  Human output lists the check with `--verbose`; JSON always holds it.
- Hermes runs each model at its declared context window. Every model that AIGW
  lists under one of its provider entries in Hermes's file carries the window
  as its own `context_length`, and the entry's `models` is a mapping from model
  ID where it was a list of IDs. AIGW still reads a file in the earlier form
  and rewrites it at the next synchronization. A reorder of an entry's models
  in Hermes's file is refused as an outside edit, as 0.10.0 refused a reordered
  list. When Hermes starts compression inside the window stays Hermes's own
  setting.
- The team rollout guide no longer advises keeping the installed client's model
  metadata until the provider's larger limit is verified: AIGW now gives Codex
  the selected model's declared window and Hermes every listed model's.
- The shipped team file declares a window below 1,000,000 for seven families:
  six whose vendor documents one, from Ernie 5.1 at 128,000 to Solar Pro 4 at
  512,000, and MiniMax M2.5, which its vendor has retired, at the 204,800 of
  Hermes's own table. The dated qualification evidence names each source.
  Apply the file again with `aigw setup --from` to take these windows; until
  then Hermes runs those models at 1,000,000.
- The team file's fields, layout and admission rules moved from the team
  rollout guide into their own reference, `docs/guides/team-file.md`.
- The tracked Codex catalog verifier (`tools/codex/catalogcheck`) takes
  `-context-window`, proves that the entry which Codex renders for the model
  carries that window, and also verifies a model that is itself an entry of
  Codex's table.
- **Breaking:** AIGW never replaces the executable that `aigw.toml` names for
  a client, and a client whose executable is gone, or whose Codex runs and
  cannot produce the model table that AIGW owns for it, stops. Every command
  that writes client files (`aigw sync`, `aigw use`, `aigw config rollback`,
  `aigw client edit`, `enable` and `disable`, `aigw provider add`, `edit` and
  `remove`, the `aigw model` changes, `aigw setup` and `aigw self uninstall`)
  no longer switches to another executable that it finds, and no longer
  withdraws Codex's model table and reports success: it leaves
  the stopped client's files, its model table and AIGW's record of them as
  they are, withdraws a file that the change drops, writes the rest, keeps its
  own report and then names each stopped client with its cause, what became
  of its files and the fix `aigw client edit <client> --executable <path>`,
  and exits 1. In JSON the invocation adds `stopped_clients` to the command's
  document, as it adds `followed_selections`, and `ok` is false; no command's
  own fields change. A preview that would stop a client, `aigw sync --dry-run`
  or another command's, names it the same way and exits 1. `aigw check` and
  `aigw status` give the same cause and fix for a missing executable of
  Codex, Claude Code, Claude Desktop and Hermes, where they advised
  `aigw sync`; for a Codex that cannot produce its table they give it only
  when its executable's file changed since the last sync, and an unchanged
  executable that no longer runs is caught only by
  `aigw check --depth client`. `aigw client edit` and `aigw client enable` refuse an
  `--executable` that is not a file that can run. `aigw client list` shows the
  configured path as missing, and `installed` false in JSON, where it showed
  another executable or "Not installed". A client without a configured
  executable still takes the one that discovery finds, in `aigw setup` too.
- **Breaking:** AIGW's record of Codex's model table names the executable that
  produced it, by path, digest and the version that its package manifest,
  `codex-package.json`, declares. `aigw check --depth local` compares the
  configured executable with it, the manifest with the recorded manifest, and
  fails on any difference, with the fix `aigw sync` or, when the configured
  Codex cannot produce a table, the fix that names another. It runs no
  program while the executable agrees with the record; while it differs,
  until a sync records it, every `aigw check`, `aigw status` and bare `aigw`
  runs one `--version` and one `debug models --bundled` for each Codex file,
  each bounded by the probe timeout. An executable without a readable
  manifest is compared by path and digest only. A record that an earlier
  release wrote names no executable, so the first check after the upgrade
  fails for every Codex with a model table, until one `aigw sync`. A record
  that 0.10.0 marked stale holds no table and stops nothing; the next sync
  clears the mark.
- `aigw check` names a stale Codex model table, a table that another
  executable produced and a Codex that cannot produce one as such, where it
  said that Codex's file does not match the selected model.
- The terminal experience guide states what a dry run runs: read-only probes
  of a client's executable, such as Codex's `--version` and
  `debug models --bundled`, in a temporary directory of its own.
- CI runs Mise 2026.11.14 in every job on both Forges, and GitHub's jobs
  install it with mise-action 5.3.0. AIGW's own Mise on GitLab's macOS runner
  host now lives in a directory named by its release, so the next release can
  be installed beside the current one before CI moves to it. The released
  program does not change.
- The shipped team file follows each provider's lines and vendors as of
  2026-11-27. New on UCloud: Gemini 4 Neon and Doubao Seed 2.1 Pro 260915. New
  on DMXAPI: Gemini 4 Neon, the `-ant` channel of Gemini 4 Carbon, and Step
  3.7 Flash, which brings StepFun back with a context window of 256,000. On
  AIHubMix, LongCat 2.0 joins and Ling-3.1-Flash replaces Ling-3.0-Flash,
  declaring no context window: Ant Ling documents 1M tokens for it. Applying
  the file keeps your clients' explicit selections of Ling-3.0-Flash.

### Removed

- **Breaking:** AIGW supports macOS on ARM64 and Linux on ARM64 and AMD64
  only. A release publishes the `darwin-arm64`, `linux-arm64` and
  `linux-amd64` archives; there is no Windows archive, `.zip`, `aigw.exe` or
  `darwin-amd64` archive. The Homebrew cask names no macOS archive but the
  Apple silicon one and declares that it depends on ARM64. The Windows token
  backends, Credential Manager and the DPAPI file, are gone with every other
  Windows code path. On Windows or an Intel Mac, keep 0.10.0, the last release
  that publishes those archives.

## [0.10.0] - 2026-11-23

### Changed

- **Breaking:** a model chosen inside Codex or Hermes is that client's
  selection for every command, not for `aigw sync` alone. Commands work from
  it; a command that saves the configuration records it, together with AIGW's
  record of the client's file, and keeps its own change; and
  `aigw client disable` and `aigw self uninstall` withdraw after such a
  choice. When the chosen model's provider has no Token that AIGW can use,
  the choice is recorded all the same: AIGW moves its record of the client's
  file to it and leaves the file until the Token is stored. `aigw status` and
  `aigw check` report the chosen model as
  configured, where they reported drift. A command that records a choice, its
  preview, `aigw status`, `aigw check` and bare `aigw` name what they follow:
  a section "Followed selection" ahead of the next step in text and
  `followed_selections` in JSON. An entry has `client`, `model` and `earlier`;
  for Hermes also `protocol` and `earlier_protocol`; `returns_with`, the
  command that selects the earlier model again, while the configuration holds
  that model;
  and `forwarding_cleared` or `retries_cleared` when the client's forwarding
  or retry budgets ended with the earlier provider. `aigw sync --json` no
  longer writes `adopted_selections`.
- **Breaking:** when a client's file names a model that AIGW has not added,
  the Fix restores the recorded selection, from `aigw sync`, any command that
  writes that client's files, `aigw status` and `aigw check`:
  `aigw use <client> <provider/model>`. The failure's text names the command
  that adds and selects the named model. The Fix was the adding command for
  Codex and "Undo the outside edit" for Hermes, where no command restored the
  selection. `aigw use hermes` now replaces a selection that names such a
  model.
- `aigw config rollback` names the selections that it restores, each with the
  model that it replaces: a section "Selections" in text and `selections` in
  JSON, with `client`, `model` and `replaces`, in its preview and its result.
  A model chosen in the client since the restored configuration is replaced
  too, and named, where the rollback writes that client's file.
- A change that is refused before anything was written says so. Its problem
  is the refusal's own text, without the words "synchronization preflight
  failed"; its impact is "Configuration and client files are unchanged."; and
  a command and its preview read alike. `aigw config rollback` shows such a
  refusal with its own Fix, where it reported "Configuration rollback did not
  complete".
- `aigw use --json` reports `changed` as whether the stored configuration
  changes, in its preview as in its result.
- `aigw status` and `aigw check` name the model that Claude Code's own
  settings select, in text and as `client_model`.
- **Breaking:** a command that names a client whose provider has no Token now
  checks that client's files as it does with the Token, without writing them.
  `aigw sync`, which names every client, and `aigw client edit` refuse when a
  file of that client is missing where AIGW does not create it, has no
  readable record, was edited outside AIGW, or selects a different model than
  another file; they passed over such a client before. The refusal and its
  Fix are the ones that the same files give with the Token.
- `aigw config rollback` to the model that the client itself chose stores
  that selection, or is refused when a file of the client is; it reported
  success before while the replaced selection stayed stored.
- `aigw use` after a model was chosen in the client takes the protocol that
  it keeps by default from the stored selection, and says
  `forwarding_cleared` or `retries_cleared` when the stored forwarding or
  retry budgets end.
- `aigw client edit --target` changes a client's configuration files without a
  Token. Naming the files that the client has, or adding one, is saved on the
  model chosen in the client and writes no file, and AIGW's record of each
  file follows it. An edit that drops a file is no longer refused: AIGW
  removes its settings and its record from each file that the edit drops,
  which needs no Token, and the files that the client keeps wait for the
  Token, whose step the edit names next. Whether the edit is saved no longer
  depends on the Token.
- A Token whose presence cannot be observed, as a locked keychain or a Token
  file that the file store refuses leaves it, no longer refuses a command: the
  clients that use it wait for it as they do for an absent Token, and the
  model chosen in a client's file is recorded. `aigw sync` and its preview,
  which were refused with "Synchronization prerequisites are unavailable",
  write the other clients and report the state `unavailable`; the next step is
  the store's own fix where it names one, such as a file in the way of the
  Token folder, and `aigw check --depth local` otherwise. Hermes leaves out
  the models of another provider whose Token cannot be observed, as it leaves
  out those of a provider without a Token; a command that wrote Hermes's file
  was refused, and other commands left AIGW's record of that file behind a
  model chosen in Hermes.
- `aigw config rollback` restores the files that it drops while the client's
  provider has no Token that AIGW can use, instead of leaving AIGW's settings
  and record in a file that the client no longer has; the files that the
  client keeps wait for its Token as before.
- A model picked in Codex's file is read as TOML, whatever its spelling. A
  pick written as a literal string (`model = 'gpt-terra'`) was not followed:
  `aigw status` reported drift and `aigw sync` refused it as an outside edit.
- `aigw client edit` after a model was chosen in the client is judged
  against the stored selection and saves the choice with its own change.
  `aigw client edit hermes --direct` after a choice that ended the stored
  forwarding reported "Nothing to change" and left the forwarding stored, so
  it came back with the stored model.
- `aigw model remove` of the model that a client's stored selection names,
  while a file of that client is refused and its own choice cannot be
  recorded, is refused with that file's refusal and its Fix. It was refused
  with "refuse invalid config" and `aigw check` as the next step.
- **Breaking:** `aigw setup --from` now leaves only the configuration that the
  team file describes. The local-only models that no client selects and no
  recommendation names are removed in the same transaction as the merge, and
  then the families that no remaining model uses, so importing the file on a
  machine that has collected older families beside their successors leaves the
  file's models plus whatever a client or a recommendation uses. The preview
  and the result name every model and family that the import removes.
  Providers, their endpoints and Tokens, and every client's selection are
  unchanged, and `aigw config rollback --last-change` restores a removal.
- **Breaking:** the `--prune` flag is removed, because the import now prunes by
  default; `aigw setup --prune` fails as an unknown option. `--keep-local`
  keeps the local-only models and families that the import would otherwise
  remove, which is what `--from` did before this change.
- The shipped team file follows each provider's lines and vendors as of 2026-11-23. Gemini 4 Neon joins on
  AIHubMix, Gemini 4 Carbon on DMXAPI, Qwen4-Max on UCloud, DMXAPI's SSVIP channels of GPT-6.2 Astra and Sol, and
  Ling-3.2-Flash on DMXAPI. Muse Spark 1.3 replaces the Muse Wonder preview; the Step 5 preview leaves. UCloud's
  Gemini 4 Carbon and AIHubMix's Mercury 2.5 leave, since those providers no longer list them. Applying the file
  keeps your clients' explicit selections of a model that leaves.
- These documents move up one `schema_version` for the fields above:
  `aigw status` 4, `aigw check` 5, `aigw sync` 4, `aigw use` 4,
  `aigw setup --from` 5, `aigw config rollback` 3, `aigw self uninstall` 3,
  `aigw provider add` and `edit` 3, `aigw provider remove` 2, `aigw model add`,
  `edit` and `remove` 3, `aigw client enable` and `disable` 3, and
  `aigw client edit` 2.

## [0.9.0] - 2026-11-21

### Changed

- Claude Code and Claude Desktop now learn which Anthropic model a provider's
  own model ID serves, such as a provider's Claude Code channel of Claude Opus
  5.5. AIGW writes Claude Code's `modelOverrides`, so each model row and alias
  in Claude Code sends the ID that the selected provider serves and runs at
  that model's context window, and writes `behavesAs` on Claude Desktop's model
  entries, so a Desktop session no longer holds such a model to 200,000 tokens.
  AIGW records the map in `settings.json.aigw-owned-keys.json` beside Claude
  Code's settings, and takes over a map that you added by hand the first time
  the selection needs one while keeping it for the withdrawal. The map stays
  through a rollback to 0.8.3, which leaves it as AIGW wrote it until the
  newer program synchronizes again; a withdrawal, projection or uninstall by
  the newer program removes it and its record.
- The repository's ETHOS proof runs its Go test suite once instead of twice.
  The coverage command can write JUnit and LCOV reports from its one test run
  (`--junit-output`, `--lcov-output`), and ETHOS judges those reports instead of
  running the suite again. Without `--json`, the command now also shows the
  output of a test that never reported a result, such as one that timed out.
  The released program is unchanged.
- An operation on a Token in the operating system's credential store that
  reaches its five-second deadline now says where it stood: its subprocess was
  not created in time, was created and not started in time, or was started and
  did not answer in time, with the time of each step. `aigw credential` shows
  that as the evidence of "Token read exceeded its deadline", and its fix names
  the credential service only when the subprocess was started; otherwise it
  says that the subprocess was not started in time. The deadline itself is
  unchanged.

## [0.8.3] - 2026-11-19

### Changed

- **Breaking:** `aigw setup --from` applies the team file whatever becomes of
  each Token. In a terminal it first asks which of the file's providers
  without a stored Token you hold one for, and you may choose none; it then
  asks only for those Tokens. A Token that its provider does not accept can be
  entered again or its provider skipped; the provider is reported as not
  accepted, with the reason and `aigw provider rotate <provider>`, however its
  prompt is then left, and every other provider and client is set up. Answers
  that name no choice skip the provider, which setup says. A prompt
  that you cancel ends setup before any write, and says so when a Token that
  the run had accepted was not stored. A piped Token
  (`--provider <id> --token-stdin`) that is not accepted no longer prevents the
  write and keeps a Token that its provider held; the command still exits 1 and
  shows the problem in place of its success line. A preview in a terminal says
  what the run asks for.
- **Breaking:** `aigw setup --from --json` writes schema version 4. A Token's
  `state` may be `rejected` (the provider refused it) or `unverified` (its
  validation got no verdict), with a `reason`; the document carries `error`
  and `impact` when a piped Token was not stored. In a terminal, a validation
  that got no verdict offers to try the same Token again.
- A Token that a provider does not accept is reported as that provider's
  refusal (`DMXAPI did not accept the Token (HTTP 401)`), not as a client's
  authentication; an endpoint that answers otherwise, or not at all, is named
  by its protocol and provider.
- The team file recommends, for each client, a model on every provider that
  serves the client's recommended model, so a Token of AIHubMix alone now
  configures every client. `aigw config export` writes a team file array
  wider than 100 columns one element to a line, as Taplo does.
- The team file adds Suhe.AI: Claude Fable 5.2, Opus 5.5, Sonnet 5.5 and
  Haiku 5.5 on Anthropic Messages and GPT-6.2 Astra, GPT-6.2 Sol, GPT-6.1 Terra
  and GPT-6 Luna on Responses, each with its client-prefixed reverse model
  (labelled CC or CDX) where Suhe.AI serves one; Kimi K3.1 Pro on Responses;
  and Qwen4-Max, DeepSeek V4.1 Flash, MiniMax M2.5 and GLM 5.2 on Chat
  Completions. Every client recommends a Suhe.AI model after its other
  choices.
- Known limit, which recommending AIHubMix for every client gives more weight:
  a Token is validated with one request to the provider's model catalog, and a
  provider whose catalog answers any Token cannot refuse a wrong one there. On
  2026-11-19 AIHubMix's answered 200 to a made-up Token, while DMXAPI's,
  UCloud's and Suhe.AI's answered 401. `aigw setup`, `aigw provider add`,
  `aigw provider rotate` and `aigw use` report such a Token as accepted.
  `aigw check` sends an inference request for each client's selected model, so
  it shows a wrong Token once a client selects a model of that provider; for
  any other provider, run `aigw check <client> --model <provider/model>`.

## [0.8.2] - 2026-11-18

### Changed

- The team file follows GPT-6.2: GPT-6.2 Astra and GPT-6.2 Sol replace GPT-6
  Astra and GPT-6.1 Sol on DMXAPI (with their CDX channels), UCloud and
  AIHubMix, and Codex and Hermes recommend GPT-6.2 Sol. DMXAPI's SSVIP
  channels of both lines leave the file, since DMXAPI lists no SSVIP model of
  6.2. Applying the file keeps a client's explicit selection.
- The team file chooses models per provider: each provider keeps, for each
  Anthropic, OpenAI and Google product line and for each other vendor, the
  newest model that it lists and that qualifies there, so a provider that has
  not listed a successor keeps a model that works on it. Qwen4-Max replaces
  Qwen 3.8 Max 0902 on DMXAPI and AIHubMix.
- A model whose ID begins or ends with its family's ID and adds more, such as
  a provider's channel, derives a label with the rest of its ID
  (`DMXAPI · GPT-6.2 Sol · cdx`) instead of its family's own label. A family
  that `aigw model add|edit --family` creates is labelled with its own ID.
- **Breaking:** AIGW refuses a configuration or team file in which two models
  of one provider have one label, derived or explicit, ignoring case. The
  refusal names both models and the label. For a configuration, give one of
  them a `label` in the configuration file (`aigw config path` prints its
  location); for a team file that clashes with a model only the
  configuration holds, `aigw model edit <model> --label <label>` gives that
  model its own.
- A family that `--family` created in 0.7.0 to 0.8.1 keeps the model's ID as its label;
  applying a team file that names the family, or a `label` in the
  configuration file, gives it the family's name.
- The team rollout guide states the daily model and reasoning effort of each
  vendor: GPT-6.2 Sol and Claude Opus 5.5 at `xhigh`, Gemini 4 Argon at
  `high`. The team file sets no effort; each client keeps its own setting.
- AIGW reads and writes YAML through `go.yaml.in/yaml/v4`. In Hermes's
  configuration it keeps a literal block (`|`) for text with trailing spaces,
  which it wrote as a quoted string, and writes no blank line after a folded
  block scalar; every value stays the same. Some refusals of an unreadable
  file change their wording, and a file that holds only `...` or a tab inside a
  literal block is no longer refused.

### Removed

- The repository checks no longer validate the syntax of Mermaid diagrams. The
  validator's 142 development packages leave the npm lock, among them
  picomatch 2.3.2, which an advisory without a fixed release names. The
  released program never contained them.

### Fixed

- Codex's model picker showed a provider's channel, such as DMXAPI's
  `gpt-6.2-sol-cdx`, under its family's name, so two entries read "GPT-6.2
  Sol". AIGW's catalog alias now shows the model's AIGW label without its
  provider, followed by the model's ID when Codex already shows that name.
  The catalog verifier takes that name (`-name`) and refuses an alias that
  shares it with another entry.
- AIGW no longer changes the value of a folded block scalar in Hermes's
  configuration: it added a line break to one that keeps its final line breaks
  (`>+`), and a blank line inside one with a more-indented line.

## [0.8.1] - 2026-11-16

### Changed

- Each command asks the credential store about a provider's Token and about
  its balance credentials once, and again only after it stores or removes that
  credential itself. `aigw provider edit`, `aigw provider remove`,
  `aigw model add`, `aigw model remove` and guided `aigw setup` asked again
  for a later step, so they now run fewer native credential operations, each
  of which has a time limit.

### Fixed

- `aigw use` says that the Token that you entered was not kept when its
  selection fails after it stored that Token, also with the credential backend
  that AIGW selects automatically, which is the default. It removed the Token
  then and said so only with a backend that `AIGW_SECRET_BACKEND` names.
  Releases 0.7.0 to 0.8.0 have the defect.
- A build of AIGW from a checkout that has no Git remote completes. GoReleaser
  warned there that it found no remote URL, so the build was refused as not
  qualified, and its metadata named no commit.

## [0.8.0] - 2026-11-15

### Changed

- **Breaking:** on macOS, AIGW no longer takes over a Keychain item that 0.3.5
  or earlier stored, whether it holds a Token or a provider's balance
  credentials. macOS refuses AIGW the read of such an item, and AIGW does not
  replace an item that it cannot read: macOS would accept the new value and
  still refuse the read. Such an item is no Token that AIGW can use. A command
  that needs the credential for its own purpose, `aigw use`,
  `aigw client enable` and `aigw client edit --target` among them, ends there,
  says that another program stored the item and names the fix: have the
  credential at hand, delete the item with
  `security delete-generic-password -s AIGW_TOKEN -a <provider>`, or
  `-a diagnostic@<provider>` for balance credentials, then store the credential
  again, a Token with `aigw provider rotate <provider>`. For a provider that
  `aigw provider add` or `aigw setup` adds, the last step is that command
  again, because `aigw provider rotate` does not know a provider before one of
  them adds it. `aigw sync`, `aigw config rollback` and `aigw setup --from`,
  for a provider that the setup does not name, complete: they leave the client
  of such a provider waiting, with its files unchanged and the fix as the next
  step, as they do for a missing Token. Hermes's file lists no provider with
  such an item, as it lists none without a Token. `aigw check --depth local`
  and `aigw status` report such an item instead of counting it as a stored
  Token. A release from 0.4.1 to 0.7.2 took such an item over only when its
  installed program read or replaced it. An item is therefore still the other
  program's when no command read it, as with balance credentials that were
  never used; when only a versioned credential reader, or a portable copy
  without a retained predecessor beside it, used it; and when no command used
  it after a 0.7.x `aigw self rollback` on Homebrew.
- `aigw config rollback` names the step that stores the Token as its next
  step when an enabled client of the configuration that it restores waits for
  one: for a missing or an empty Token on every credential backend, as for a
  Keychain item that macOS refuses AIGW. It named `aigw check --depth local`
  before, and still does when no such client waits. Its JSON then carries the
  step as `next_detail` in place of `next_action`.
- **Breaking:** `aigw self rollback` moves no credential. On a Homebrew
  installation it is refused like the other program commands, and Homebrew
  installs the earlier release; its `prepared` result is gone. A signed release
  reads the Keychain items of another signed release, so a rollback or a
  downgrade to 0.7.0 or later needs no step.
- No command migrates a Keychain item. `aigw status`, `sync`, `use` and `setup`
  could do so before, although only `aigw check` was documented to. A
  migration that a release from 0.4.1 to 0.7.2 began and did not finish can
  have left an item named `migration@<slot>` under the service `AIGW_TOKEN`.
  This release neither reads, lists nor removes it;
  `security delete-generic-password -s AIGW_TOKEN -a migration@<slot>` removes
  it.
- A Token write or removal on macOS no longer waits on a lock that could fail
  it after 1.5 seconds. One that finds its Keychain item changed by another
  process meanwhile looks the item up again, with at most five lookups.

### Fixed

- A stored Token that is empty counts as a missing Token where a client's
  files are written, as `aigw status` and `aigw check` report it. `aigw sync`
  and `aigw config rollback` leave its client waiting and complete for the
  others, `aigw use` asks for a Token in a terminal, `aigw client enable` and
  `aigw client edit --target` say that the provider has none, and Hermes's
  file lists no provider whose stored Token is empty. On the system keyring
  `aigw sync` and `aigw use` failed before, with a credential reader that could
  not be verified.
- On macOS, a new Keychain item is created with its label in one step, and
  macOS names the item by that label, such as `AIGW Account Token: <provider>`,
  when it asks for access to it. It named the item by the service,
  `AIGW_TOKEN`, before.

## [0.7.2] - 2026-11-14

### Fixed

- `aigw check <client> --depth client` says what to do when Codex or Claude
  Code itself reports a warning or an error. It names a configuration key
  that the client calls deprecated, such as `[features].multi_agent`, which
  Codex 0.169.0 reports, and its Fix is to remove that key. For another
  report, the Fix says how to read it: `--verbose` adds the client's own
  lines after AIGW's, at most four, without the provider's Token and the
  known credential forms. A client that authenticates itself, or through an
  external credential helper, shows no such lines, because AIGW holds no
  credential to take out of them; its Fix is to run the client itself. The
  check said only that the client "emitted a native-client warning or
  error", showed nothing more with `--verbose`, and named `aigw check` as
  its Fix, which starts no client and passes.
- A client-depth check of Codex no longer starts Codex's memory work, which
  sent requests for another model than the one being checked.
- Redaction covers more credential forms: an `Authorization` header to the
  end of its line, whose credential stayed visible after the scheme word; a
  cookie header; a URL's user, with or without a password; a `key`, `sig` or
  `signature` query parameter; and a bare `sk-` key of at least 20 further
  characters.

### Changed

- The JSON document of `aigw check` has `schema_version` 4. It adds
  `clients[].failure.client_report`, present only with `--verbose`: the
  client's own lines behind a failed session. For such a failure the next
  step is prose in `next_detail`; `next_action` is absent, where it was
  `aigw check`.
- The team file `manifests/team.toml` keeps the newest model of every Claude, GPT and
  Gemini line. It adds GPT-6 Astra, GPT-6 Luna and Gemini 4 Hydrogen, and UCloud's
  Claude Fable 5.2, with which Claude Desktop keeps tool search on UCloud.
- Dependency scans of the program no longer report GO-2026-5932. AIGW is
  built with `golang.org/x/crypto` 0.59.0, which removes the unmaintained
  `openpgp` package that the advisory names; AIGW never imported it.

## [0.7.1] - 2026-11-12

### Fixed

- The first `aigw setup` after an upgrade from 0.6.1 accepts Claude Code
  settings in which you removed or changed the `model` that 0.6.1 wrote. It
  keeps your choice while the provider and endpoint stay the same. Any other
  edit is still refused, and a refusal before `aigw.toml` exists names a fix
  that runs there instead of `aigw sync`.
- `aigw setup --from <team file>` lists every label that the file replaces, for
  providers, families and models, with the old and the new value, in its
  preview, its result and `--json`.
- `aigw check --depth client` starts each client without the variables of a
  parent agent session, so a check run inside Claude Code, Claude Desktop or
  Hermes verifies the files that AIGW wrote instead of failing as an
  authentication rejection. Your own connection settings stay, such as Claude
  Code's client certificate, proxy and shell variables.
- Root help describes AIGW without the word "routing".
- On Windows, `aigw check` compares environment variable names without regard
  to letter case, as Windows does, so a lower-case `anthropic_auth_token` no
  longer reaches a checked client or escapes the local check.

### Changed

- The team file `manifests/team.toml` follows the owner's curation: Claude
  Fable 5.2, Opus 5.5, Sonnet 5.5 and Haiku 5.5; GPT-6.1 Sol and Terra; every
  Gemini 4 model; and each other vendor's strongest generally available model.
  - Claude Fable 5.2 joins through DMXAPI (also its CC channel) and AIHubMix.
  - DMXAPI adds Claude Opus 5.5 CC and SSVIP, Claude Sonnet 5.5, Claude Haiku
    5.5 and GPT-6.1 Terra, and the SSVIP channels of GPT-6.1 Sol, GPT-6.1 Terra
    and Gemini 4 Argon.
  - Gemini 4 Carbon joins through AIHubMix (Responses) and UCloud (Chat).
  - HY4 adds UCloud (Responses).
  - Doubao keeps one family, Seed 2.1 Pro 260915 on DMXAPI; 260628 leaves
    UCloud and AIHubMix.

  Every new model passed a native Hermes tool turn, a resumed recall and a
  resumed tool turn.

## [0.7.0] - 2026-11-12

### Added

- `aigw version` shows the program's version.
- `aigw provider show <provider>` shows a provider's endpoints, its models and
  whether its Token is stored; `aigw provider remove <provider>` removes the
  provider with its models, Token and balance credentials.
- Shell completion offers clients, providers, models, families and protocols
  from the local configuration.
- `aigw check` lists the Tokens that no provider uses. The list leads with
  `aigw setup`, or `aigw setup --from <file>`, which reuses the Token, and a
  second line offers `aigw provider remove <provider>` to delete it.
- `aigw provider add` sends one authenticated request that names no model and
  stores the Token only when the provider accepts it; when the provider refuses
  it, nothing is stored.

### Changed

- The team file `manifests/team.toml` takes each vendor's strongest model that
  its providers serve:
  - Tencent HY4 replaces HY4 Preview, through DMXAPI (Responses) and
    AIHubMix (Chat);
  - LongCat 2.5 replaces LongCat 2.5 Preview on DMXAPI;
  - DMXAPI serves Doubao Seed 2.1 Pro 260915, and the other providers keep
    260628;
  - GPT-6.1 Terra adds UCloud.

  Every new model passed a native Hermes tool turn and a resumed recall.
  Claude stays at 5.5 and GPT at 6.1.

- AIGW keeps its configuration in one file, `aigw.toml`, with `version = 8`, in
  the configuration folder that it already used. 0.7.0 reads only that file. It
  never reads or changes AIGW's `config.toml` or the component files
  `config.forwarding.toml`, `config.retries.toml`, `config.catalog.toml` and
  `config.capabilities.toml`, and it ships no importer for them. A home that
  holds only those files has no configuration, and `aigw` names `aigw setup`.
  To upgrade, run `aigw setup --from <team file>` or `aigw setup`, then
  `aigw use <client> <provider/model>` for each client. A provider that you add
  under its earlier ID finds the Token already stored for it, and `aigw setup`
  uses it without a prompt and says so. Client sessions that started before the
  upgrade keep working, because they call the credential reader they started
  with, which still reads the untouched `config.toml`. Delete `config.toml` and
  `config.*.toml` once those sessions have ended; AIGW never deletes them.
- The shape of `aigw.toml`: each provider nests its models, which are named
  `provider/model`, and array order is display order, so `order` is refused.
  `deprecated = true` replaces `lifecycle`, and `purpose` ends. A model that
  declares no protocol is refused when a configuration or team file is read.
  A capitalized provider ID was refused in 0.6.1 as well; the team-file refusal
  now names the lowercase spelling, and a local `aigw.toml` with one stops at
  the configuration's validate stage. The authentication value `account-token`
  is `provider-token`.
- A team file is the same format without `[clients]`, with `version = 8`.
  `aigw setup --from` refuses a file with a `[clients]` section or in another
  version before it writes anything. A member who still runs 0.6.1 cannot read
  a version 8 file and upgrades first.
- Guided `aigw setup` enables the client that it configures. It has no preview;
  `aigw setup --from <file> --dry-run` previews a team file.
- Hermes provider IDs on the responses and chat protocols are
  `aigw-<provider>-<protocol>`, such as `aigw-dmxapi-responses`, which replaces
  `aigw-dmxapi-openai-responses`; `aigw-<provider>-anthropic` is unchanged. A
  Hermes session that started before the upgrade names a responses or chat ID
  that no longer exists.
- The read-only environment backend reads a provider's balance credential from
  `AIGW_BALANCE_TOKEN_<ID>` and `AIGW_BALANCE_USER_ID_<ID>`. The earlier
  `AIGW_DIAGNOSTIC_SYSTEM_TOKEN_<ID>` and `AIGW_DIAGNOSTIC_USER_ID_<ID>` no
  longer work.
- `aigw self rollback` cannot return to a release older than 0.7.0, because no
  earlier release reads `aigw.toml`: its check gives the retained program the
  current configuration and refuses one that cannot read it, changing nothing.
  An earlier release installed by other means finds its own files as they were
  before the upgrade, without later changes. The Homebrew rollback keeps its
  Keychain custody step and no longer refuses because retry budgets are set.
- Codex's bundled model metadata follows the model's family. A provider model
  whose family is in Codex's bundled table gets an alias with the family's
  entry, and AIGW takes no metadata from a prefix or suffix of the model ID, so
  a model whose family is not in the table gets none. Link a variant such as
  `dmxapi/gpt-6.1-sol-cdx` to its family with `--family` or a team file.
- The fix for a disabled client that keeps a selection is
  `aigw client enable <client>`. Moving a disabled client's selection with
  `aigw use` keeps it disabled and says so.
- An empty stored Token counts as none on every credential store, including the
  macOS Keychain, Linux Secret Service and Windows Credential Manager, so
  `aigw status` reports the client deferred, with the command that stores a
  Token, instead of configured.
- `aigw model show` and `aigw model list` mark a protocol whose provider has no
  endpoint and name `aigw provider edit <provider> --endpoint <protocol>=<url>`.
- A usage error under `--json`, such as an unknown command or flag, prints the
  JSON failure document wherever `--json` stands before a `--` that ends the
  flags; `--json=false` keeps text.
- `aigw use --for <client> <route>` is `aigw use <client> <provider/model>`.
  A model is named `provider/model`, where the part after the first `/` is the
  provider's own model ID, and `use` adds a model that the provider's catalog
  lists, or one that it does not with `--unlisted`. Its connection flags move
  to `aigw client edit <client>`: `--forwarding-endpoint <url>` is
  `--via <url>`, `--request-max-retries` and `--stream-max-retries` are
  `--request-retries` and `--stream-retries`, and `--direct` and
  `--native-retries` keep their names.
- `aigw check --for <client>` is `aigw check <client>`, and `--endpoint-only`
  is `--depth endpoint`. `--depth` takes `local`, `endpoint`, `model`, the
  default, or `client`; with one named client, `--model <provider/model>`
  replaces `--route`.
- `aigw setup --from <file> --account <id>` is
  `aigw setup --from <file> --provider <id>`, which repeats.
- A protocol on the command line is `anthropic`, `responses` or `chat`;
  `openai_responses` and `openai_chat_completions` are refused.
- `--openai-url`, `--chat-url` and `--anthropic-url` are
  `--endpoint responses=<url>`, `--endpoint chat=<url>` and
  `--endpoint anthropic=<url>` on `aigw provider add` and `aigw provider edit`.
- `--token-stdin` takes the raw Token, and `--token-format` is refused.
- These flags are refused without a replacement: `--all`, as a query and
  `--provider` narrow `aigw model search`; `--upstream-model`, as a model's
  name carries the provider's model ID; `--purpose`, `--config`, `--finalize`,
  and the `--confirm-*`, `--keep-*`, `--replace-*` and `--retire-*` families.
- The previews of `aigw client enable`, `client disable`, `sync`,
  `config rollback` and `self uninstall` list their files as `client_files` of
  `client`, `file` and `action`, which replaces `projections` of `client`,
  `surface`, `target` and `action`. The documents of `client enable` and
  `client disable` move to `schema_version` 2.
- The `--json` documents of `status`, `sync`, `use`, `check`, `setup --from` and
  failures move to `schema_version` 3, and a model is named `provider/model`
  wherever a document names one. By command:
  - `status`: `routes` is `models`. Each client drops `route` and `account` for
    `model` and `provider`, and `projection_ready` and `projection_deferred`
    are `client_files_ready` and `client_files_deferred`. A client may add
    `native_model_preference`.
  - `sync`: `projections` is `client_files`, whose items are `client`, `file`
    and `action`. `selections` and `adopted_selections` name each model as
    `provider/model`.
  - `use`: `account`, `account_label`, `route`, `route_label`, `upstream_model`,
    `upstream_endpoint`, `model_provider`, `retry_policy`, `projection_changed`,
    `projection_deferred` and `projections` are gone. `model` is
    `provider/model`; `provider`, `label`, `family`, `protocol`, `endpoint`,
    `provider_endpoint`, `retries`, `client_files`, `credential_reader` and
    `files_deferred` carry the rest, and `enabled`, `was_disabled`,
    `stays_disabled`, `added`, `gained_protocol` and `catalog_checked` say what
    the command did.
  - `check`: `clients` is a list of objects with `id`, `enabled`, `model`,
    `provider`, `protocol`, `state`, `depth`, `skipped` and `checks`, where it
    was an object keyed by client. `check_passed`, `diagnostic_kind`,
    `diagnostic_scope`, `attempts` and `retryable` give way to `failure` and
    `session`. The document adds `depth`, `model`, `checks`,
    `credential_backend`, `snapshot_written` and `unused_tokens`.
  - `setup --from`: `accounts`, `routes`, `imported`, `connected_accounts`,
    `selections`, `projected_clients`, `online_verification` and
    `deferred_actions` give way to `added`, `changed`, `pruned`, `kept_*`,
    `dropped_capabilities`, `unusable`, `tokens`, `clients`, `client_files` and
    `credential_reader`.
  - failures: the fields are unchanged; a usage error now writes the document
    under `--json`.

### Removed

- `aigw doctor`: run `aigw check --depth local --verbose`.
- `aigw test`: run `aigw check --depth endpoint`; name one client and
  `--model <provider/model>` to try a model that the client does not select.
- `aigw verify --for <client>`: run `aigw check <client> --depth client`.
  `aigw check --depth client` checks every enabled client and writes the
  verified snapshot that `aigw config rollback` restores.
- `aigw catalog` and `aigw models`: run `aigw model search`.
- `aigw route list`, `route show`, `route add`, `route edit` and `route remove`:
  run `aigw model list`, `model show`, `model add`, `model edit` and
  `model remove`. `aigw route rename` has no replacement.
- `aigw account list` and `account edit`: run `aigw provider list` and
  `provider edit`. `aigw account diagnostics` is
  `aigw provider edit <provider> --balance-token-stdin --balance-user-id <id>`,
  or `--no-balance-token`. `aigw account rename` has no replacement: add the
  provider under its new ID with `aigw provider add`, point each client at its
  models with `aigw use`, then remove the old one with `aigw provider remove`.
- `aigw add` and flag-driven `aigw setup`: run
  `aigw provider add <provider> --endpoint <protocol>=<url> --token-stdin`, then
  `aigw use <client> <provider/model>`.
- `aigw rotate` and `aigw balance`: run `aigw provider rotate <provider>` and
  `aigw provider balance`, which reports every provider unless you name some.
- `aigw repair`: run `aigw sync`.
- `aigw rollback`: run `aigw config rollback`, which keeps `--last-change`.
- `aigw client discover`: run `aigw client list`.
- `aigw config import`: run `aigw setup --from <file>`.
- `aigw config migrate`, without a replacement.
- `aigw install`, `aigw update`, `aigw uninstall` and `aigw installation`: run
  `aigw self install`, `self update`, `self uninstall` and `self status`.
  `aigw update --rollback` is `aigw self rollback`, and `update --candidate` is
  `self update --archive`.

### Fixed

- `aigw sync` no longer breaks Codex's configuration when AIGW's record of it
  is missing. Since at least 0.6.1, a deleted `config.toml.aigw-state.json`
  made sync exit 0 and write a second `[model_providers.aigw]` table, which
  Codex cannot read. Sync now refuses before writing and names the fix:
  restore the record from a copy, or take AIGW's table and the lines marked
  `# managed by AIGW` out of `config.toml`, then run `aigw sync`. A file that
  already holds two tables is now refused by name, with the fix to keep the
  one between AIGW's markers. Every Codex write now refuses settings that
  would not parse as TOML.
- `aigw verify --for hermes`, the 0.6.1 spelling of
  `aigw check hermes --depth client`, no longer starts the operator's Hermes
  MCP servers or shell hooks inside the verification turn. The private
  verification home now names none and carries no hook consent, as the
  verification contract already required. The operator's own Hermes
  configuration does not change.
- On Windows, a credential command or other child that AIGW starts no longer
  fails with "Access is denied" when it exits at once. The child now joins the
  Job Object that owns its cleanup before it runs any code, so the processes it
  starts itself are cleaned up with it.
- When `aigw check hermes --depth client`, 0.6.1's `aigw verify --for hermes`,
  ends while the Hermes gateway it launched is still starting, AIGW now keeps
  the private verification home until that gateway ends, or retains and names
  it once its time limits pass. Before, AIGW deleted the home, and the gateway
  re-created it and ran for ten minutes in a home that AIGW reported as
  reclaimed.
- `aigw sync --dry-run`, which also replaces 0.6.1's `aigw repair --dry-run`,
  now checks a configuration change as `aigw sync` does, so a preview refuses
  what its write refuses, with the same error and no plan. Before,
  `aigw sync --dry-run` printed a plan for a home without a configuration,
  which `aigw sync` refuses.

### Security

- AIGW is built with Go 1.27.4, which fixes GO-2026-6859 (CVE-2026-97054), a
  crash in `net/http` that the Go 1.27.3 build reached through its HTTP client.

## [0.6.1] - 2026-11-05

### Security

- A Token typed at an interactive terminal is no longer echoed when `NO_COLOR`
  or `AIGW_ACCESSIBLE` selects accessible prompts. `setup`, `rotate`, `use`,
  account diagnostics and manifest import now read it with echo disabled, as
  the default prompts always did. A Token piped to standard input is read as
  before.

## [0.6.0] - 2026-11-01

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

### Changed

- The team catalog moves to newer vendor models whose every listed Route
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

### Fixed

- `aigw account list` and `aigw account list --json` list Accounts in their
  declared presentation `order`, such as DMXAPI, UCloud, then AIHubMix in the
  team manifest, as Route lists already do. Accounts without a rank still
  follow their identity order.

## [0.4.11] - 2026-10-22

### Fixed

- When `aigw use` refuses a Route with more than one compatible protocol, the
  recommended action and JSON `next_action` now name the retry,
  `aigw use --for <client> --protocol <a|b> <route>`, instead of `aigw check`.
  Direct `aigw setup` with more than one endpoint URL names the compatible
  protocols and asks for the same command with `--protocol`.

## [0.4.10] - 2026-10-21

### Security

- Build AIGW with Go 1.27.3, which fixes GO-2026-6809: `crypto/x509` now
  distrusts intermediate certificates whose private keys were compromised.
  AIGW programs built with Go 1.27.2, including 0.4.9, still trust them.

## [0.4.9] - 2026-10-21

### Fixed

- Accept Claude Desktop's own saves of the AIGW profile. Claude Desktop's
  configuration editor drops settings that equal its defaults and adds its own
  settings, which made `aigw sync` refuse every client and status report
  Claude Desktop as invalid. AIGW now compares the profile by meaning, keeps
  Desktop's own settings when it projects new values, and names each managed
  setting that really changed. An earlier AIGW release still accepts the
  ownership record.

## [0.4.8] - 2026-10-20

### Changed

- Name where a local failure stopped: a file error names its operation and
  the operating-system error, such as `open: permission denied`, and a
  configuration error names the read, parse or validate stage, with the line
  and column of a parse error and the running AIGW version for a validation
  error. Paths and configuration content stay out of the message.

## [0.4.7] - 2026-10-20

### Changed

- Adopt a model chosen in Codex: when Codex's own model picker selects the
  upstream model of another Route of the same Account and nothing else that
  AIGW manages in Codex changed, `aigw sync` records that Route instead of
  refusing, keeps Codex's choice and reports the adopted Route. An unknown or
  ambiguous choice names `aigw use --for codex` commands, and a changed
  provider still refuses.

## [0.4.6] - 2026-10-20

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

### Changed

- Turn on Claude Desktop's host tool search on UCloud: the team manifest now
  declares `tool_search` on the UCloud Claude Opus 5.5, Sonnet 5.5 and Haiku
  5.5 Routes, which passed Desktop's tool-search journey. A Desktop profile on
  these Routes then loads MCP tool schemas on demand. After an earlier import,
  adopt them with `aigw config import <manifest> --replace-route <id>` for
  each Route; without it, the import reports them as conflicts and changes
  nothing.

## [0.4.4] - 2026-10-18

### Added

- Turn on Claude Desktop's host tool search, which loads MCP tool schemas on
  demand, when every Route in AIGW's Desktop profile declares the new
  `tool_search` capability on its Anthropic interface. No shipped Route
  declares it yet. Elsewhere the setting stays off, and AIGW refuses to
  overwrite a profile where it was turned on by hand.

## [0.4.3] - 2026-10-16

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

### Changed

- Read the running program once per setup, sync or Route change with bounded
  memory, and verify each credential reader before and after client projection;
  installing a reader copies only program bytes whose digest matches that read.

### Fixed

- Keep a model chosen in Hermes from AIGW's catalog: `aigw sync` now records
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
- Make catalog continuation use the actual `route add --protocol` contract;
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
  continued public catalog listing.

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
- Let `aigw catalog --all --json` return the complete JSON catalog instead
  of rejecting two compatible output flags.

## [0.3.5] - 2026-10-12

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

### Fixed

- Preserve benchmark command diagnostics outside timed samples, with bounded
  stderr capture and discarded credential output.
- Use canonical temporary paths in native fixtures and configure Windows long
  paths before checkout.
- Exercise native Linux coverage with the isolated Secret Service and retain
  failed coverage evidence instead of masking incomplete acceptance.

## [0.3.3] - 2026-10-09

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

### Fixed

- Preserve a sidecar-proven Claude Code native model preference when the
  AIGW-managed connection is unchanged or only its credential executable moves;
  continue rejecting unrelated managed connection edits.
- Classify failed inference responses using structured provider error messages,
  including nested error fields.

## [0.3.0] - 2026-09-25

### Added

- Curate 27 canonical models and 59 inference-checked Account Routes across
  AIHubMix, DMXAPI, and UCloud, including Meta Muse Spark, MiniMax M3,
  Xiaomi MiMo V2.6 Pro, Cohere Command A, and Poolside Laguna S 2.1.

### Changed

- Make `aigw check` send one capped inference request with the selected Route's
  exact upstream model by default. Use `--endpoint-only` for a model-free
  authentication check without an inference request.
- Treat a reviewed catalog with no enabled Client Binding as deferred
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

### Fixed

- Migrate the published 0.1.0 configuration schema explicitly, preserving
  selected clients and exact predecessor bytes for rollback through unchanged
  synchronization and verification.
- Test published-predecessor upgrades separately from current-schema client
  journeys, using an input manifest the released executable can read.
- Prevent isolated Hermes verification from installing unrelated optional
  dependencies before it tests the selected inference route.

## [0.2.0-rc.2] - 2026-09-23

### Fixed

- Isolate release-policy command tests from ambient Forge tag variables so the
  same source gate passes for accepted branches and signed release tags.

## [0.2.0-rc.1] - 2026-09-23

### Changed

- Recover Codex projections when the native client removes only decorative
  ownership comments; preserve fail-closed behavior for semantic provider,
  model, scheduler, catalog, and authentication drift, while explicit
  `use` and isolated `verify` retain their bounded Route-selection authority.
- Admit UCloud GPT-6 Sol and Luna as OpenAI Responses Routes; recommend Sol for
  Codex and Hermes, retain Astra and Luna as alternatives, and retire GPT-5.6
  from the team catalog.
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

### Added

- Prepare macOS distribution with Developer ID signing, resumable native
  notarization, and publication checks bound to Apple's accepted upload and
  both final executable architectures.
- Generate a Homebrew Cask from the release archive inventory without changing
  the signed executable or configuring clients during installation.
- Test one explicit endpoint using an ephemeral stdin Token and an absolute
  configuration path, without reading or changing stored credentials.
- Decode the current macOS go-keyring storage envelope only when explicitly
  selected for that endpoint test; raw input remains literal.
- Inspect the installed program and retained rollback copy with
  `aigw installation`, including paths, versions, sizes and SHA-256 digests.
- Retain team recommendations separately from selected client Routes so a
  compatible Account or client can become available after setup.
- Verify published artifact bytes through the existing native lifecycle,
  including the shipped team manifest and real Codex and Claude clients.
- Verify a selected Codex route through the configured Codex executable and
  report the measured client identity without persisting a session.
- Verify the effective Codex model catalog through the installed client's
  public model inspection command, with exact client and catalog identity.
- Preview every configured Claude Code and Codex projection in
  `aigw sync --dry-run --json`, without credentials, client restart, or target
  mutation.
- Protect the Windows fallback Token store with current-user DPAPI while
  retaining native keyring discovery and the explicit read-only environment
  backend.
- Allow a Codex-scoped Profile to select one explicit native
  `model_provider`, projected transactionally with command-backed AIGW Token
  retrieval while preserving the canonical `aigw` default.
- Persist Account Tokens in an owner-only local store on macOS or Linux when
  the native credential service is unavailable, while keeping Windows
  Credential Manager as the native default and environment Tokens read-only.
- Support progressive team setup: import the credential-free catalog first,
  activate any available provider independently, and adopt Claude Code or Codex
  later through synchronization without re-importing the manifest.
- Exercise the complete isolated setup, projection, diagnostics, installation,
  and removal journey on native macOS, Linux, and Windows, including each
  platform's system credential store.
- Project provider-prefixed Codex model metadata from the installed client's
  complete bundled catalog, with exact client identity binding and a real-client
  verification command that makes no model request.
- Add Claude Fable 5, Opus 5, Sonnet 5 and GPT-5.6 Luna, Sol, Terra UCloud
  profiles to the ready-to-use team manifest, including UCloud's
  Anthropic-compatible endpoint.
- Add the regular DMXAPI Claude Opus 5 profile alongside its CC and SSVIP
  variants.
- Make DMXAPI Claude Opus 5 the recommended Claude route while retaining
  DMXAPI GPT-5.6 Terra as the default Codex route.
- Add a repository-wide Go statement-coverage gate that tests every package
  under `./...` and requires both every package and the aggregate to remain
  strictly above 95 percent.
- Add blocking native Linux and Windows verification alongside the existing
  macOS release runners, with Windows acceptance enforced on GitHub.
- Add first-time `aigw setup --from <team-profiles.toml>` for token-free team
  manifest v3, including reviewed route recommendations, per-Account hidden
  Token prompts, real Claude-client validation when discoverable, strict Codex
  endpoint probes, and bounded rollback.
- Add an offline forge synchronization contract that requires exact canonical
  commit identity on GitLab and complete ordered source-tree history in the
  identity-rewritten GitHub projection.
- Add `aigw profile rename [old] [new]` and `aigw account rename [old] [new]` commands with support for interactive selection, scripting-friendly arguments, and a safe two-phase account credential migration.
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

- Separate strict semantic version parsing from product and distribution
  acceptance. Version syntax alone never admits publication.
- Delegate Homebrew-owned program updates and removal to Homebrew; retain
  explicit client withdrawal, user configuration, and credentials.
- This initial 0.x line does not promise 1.x API compatibility. A changelog
  entry is not publication evidence; verify the signed tag and release assets.
- Windows archives do not carry Authenticode signatures. Portable macOS
  executables cannot carry stapled notarization tickets and require online
  ticket discovery on a fresh machine.
- Refresh the locked Go, npm, mise, release, and dependency-automation toolchain
  to the latest stable compatible graph, including Renovate 44.103.1.
- Use the current GoReleaser archive timestamp contract directly and retain
  reproducible native artifacts without a redundant timestamp rewrite.
- Remove deprecated `whatwg-encoding` from the Mermaid validation graph while
  preserving the established syntax and semantic checks; reject deprecated
  packages in the committed npm graph.
- Add deterministic, secret-free JSON inventories for Accounts, Profiles and
  per-client Routes while preserving the existing human-readable views.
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
- Define the stable extension boundary for provider Accounts, client adapters,
  and optional external Responses services without coupling AIGW to a proxy.
- Make each client Route the sole Profile-selection authority; connectivity
  commands now reject redundant profile/client selectors instead of reconciling
  parallel intent.
- Prove install, update, rollback, forward recovery, and uninstall through the
  shipped executable on macOS, Linux, and Windows while retaining user state.
- Reduce the locked Go module graph to its current, consumed dependency closure.
- Make each admitted client select exactly one compatible Profile through its
  own explicit Route, so Claude Code and Codex can be configured independently
  without a global default or cross-client inheritance.
- Make `aigw check` validate every enabled client's selected Route while
  treating a machine with no enabled clients as a healthy deferred-setup
  state.
- Upgrade team manifests to schema v4 and local configuration to schema v3,
  with one deterministic migration at the read boundary rather than parallel
  legacy behavior.
- Remove obsolete OpenSpec summaries, scope carriers, and capability shells
  after their unique product semantics were absorbed by canonical sources.
- Refresh the locked stable Node, GoReleaser, Syft, editorconfig-checker,
  file-locking, terminal-component, and static-analysis toolchain.
- Rebuild the six-platform mise lock and retain only the minimal consumed Go
  dependency closure.
- Lock OpenSpec, Prettier, markdownlint, and their complete npm dependency
  graph with the standard npm lockfile while retaining mise as the sole owner
  of language runtimes and standalone tools.
- Upgrade OpenSpec to 1.11.0 and replace archived placeholder purposes with
  current product semantics.
- Use one portable, typed credential authority for API Tokens and provider
  diagnostic credentials across native keyrings, protected files, and the
  explicit read-only environment backend.
- Require canonical lowercase Account IDs so every credential slot has one
  collision-free environment projection.
- Refresh the locked stable language, specification, CI, build, and
  supply-chain toolsets while keeping `mise.toml` and `mise.lock` authoritative.
- Make local Git the only signed commit and tag authority, with GitLab and
  GitHub as independent peers that receive the exact same product objects.
- Remove Forge-specific history replay, identity rewriting, tag namespaces,
  tree-only parity, and duplicate branch-lifecycle commands.
- Use aggregate statement and branch coverage as the quantitative release veto;
  keep every package present, executed, and visible with exact diagnostics.
- Refresh the locked Go module graph to the current stable releases and rerun
  the complete cross-platform source, coverage, and release proof.
- Enforce statement and branch coverage strictly above 95 percent for both the
  complete module and every canonical Go package, using one machine-readable
  policy and complete raw evidence.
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
- Route every Codex Account in the deployment manifest through its own
  provider-scoped loopback Responses namespace, so switching providers retains
  one external replay-compatibility path.
- Replace the DMXAPI Qwen 3.7 Max team profile with a token-free UCloud
  Account placeholder at its mainland OpenAI-compatible endpoint while
  preserving all recommended routes.
- Make GitLab and GitHub commit email and SSH-signature verification
  mandatory, and change GitHub projection to signed, forward-only commits
  without a history-rewrite escape.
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

### Removed

- Remove `aigw use --all`, `aigw use --for`, Route reset, and implicit Profile
  fallback because they duplicate or contradict explicit client Route
  authority.
- Remove the legacy version 2 manifest parser and the Air-specific route,
  recovery, attestation, and private-ledger command surface.
- Remove the three DMXAPI GPT-5.6 `-cdx` aliases from the maintained deployment
  profile matrix; native Luna, Sol, and Terra profiles remain available.

### Fixed

- Verify an explicitly named Profile through an isolated copy of the current
  client projection, preserving the selected Route and user configuration while
  resolving the matching Account Token by projection identity.
- Preserve explicit host credential executables through synchronization, program
  updates and client disable/re-enable without changing AIGW's native store.
- Keep external credential readiness local and require real-client verification
  instead of a duplicate native Token; suppress unknown credential-bearing
  diagnostics and reject incompatible program-only rollback before replacement.
- Keep enabled client integrations throughout a supported program rollback;
  align command help and rollout guidance with retained-state acceptance instead
  of requiring an unnecessary disable/re-enable cycle.
- Prepare the release output parent before reproducibility builds; reject an
  unusable parent before invoking the builder and preserve existing content.
- Explain credential-helper failures on stderr while keeping stdout exclusively
  for credential delivery; redact raw backend and initialization errors.
- Preserve stale-projection rejection before any Account Token access and
  provide explicit configuration synchronization and reload guidance.
- Link shared documentation to tracked repository owners and primary sources;
  reject local link targets that exist only in an author's working environment.
- Consume Token input through EOF and reject malformed or oversized input
  instead of silently accepting a first line or trimming secret bytes.
- Distinguish endpoint HTTP observation from model inference and native-client
  verification in connectivity-test output.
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
- Direct setup without an installed supported client to install one and run
  `aigw sync`, while preserving `aigw check` for configured clients.
- Treat direct provider endpoints and independently operated gateways as
  equivalent Account endpoints without coupling AIGW to proxy lifecycle.
- Prove that an unavailable Linux Secret Service fails explicitly without
  reading secret values, choosing a fallback backend, or prompting the user.
- Report credential availability without exposing secret values or treating
  an unavailable credential backend as an absent Account.
- Present every compatible Account environment variable as an alternative
  during token-free setup, so any one available credential is sufficient.
- Re-evaluate available Accounts during `aigw sync`, activate compatible
  Routes, and project clients installed after initial setup.
- Expose machine-readable readiness checks for configured client routes.
- Keep readiness failures structured and actionable for automation.
- Converge a newly installed supported client when its Profile is selected,
  without requiring unrelated Accounts or clients.
- Direct deferred-client setup to `aigw sync`, the command that activates
  clients installed after initial setup.
- Make progressive setup actionable when credentials or supported clients are
  intentionally deferred, while keeping `aigw check` a read-only verifier.
- Derive each Route health request from its client protocol, including the
  protocol-specific model path and authentication headers used by Claude Code
  and Codex.
- Make the projected Codex native-provider authentication command resolve the
  selected Route, Account, and Token through the same fail-closed credential
  authority used by Claude Code.
- Make `aigw check` validate the selected Account Token for every enabled
  admitted-client Route before reporting the client or overall system ready.
- Give environment-backed Accounts the exact `AIGW_TOKEN_<ACCOUNT>` recovery
  action across setup, use, diagnostics, verification, and adapters.
- Reject environment-backed Token rotation before reading input, validating a
  replacement, opening a credential prompt, or attempting persistence.
- Make clean local, GitHub, and GitLab source verification install identical
  npm tool bytes, verify registry signatures, and avoid ambient command
  fallback on macOS, Linux, and Windows.
- Allow team setup with any available provider, no installed clients, and
  deferred `aigw sync` after Claude Code or Codex is installed.
- Preserve each Provider's recommended model when importing a team manifest,
  rather than allowing a later Provider to replace an earlier recommendation.
- Separate developer review, accepted publication, and protected-ref parity in
  the CUE-owned CI lifecycle, while enforcing canonical CUE formatting before
  projecting GitHub and GitLab workflows.
- Distinguish Codex configuration projection from native authentication in
  status output, using Codex's public read-only login status and recommending
  the explicit authentication command instead of reporting unproved readiness.
- Diagnose credentials only for Accounts selected by active client Routes, so
  optional providers in the reviewed team catalog can remain unconnected.
- Derive reproducible release timestamps from repository history instead of an
  ambient or duplicated build value.
- Route hosted evidence by review, accepted-branch, and release lifecycle stage
  so one product revision does not run redundant copies of the same graph.
- Keep archived OpenSpec chronology and temporary Git policy fixtures isolated
  from host state, hooks, and signing configuration.
- Execute Windows client shims through their native command boundary.
- Verify the exact signed product commit in Forge review pipelines and isolate
  release jobs from ambient lifecycle and credential state.
- Use Claude Code's non-experimental compatibility mode for every AIGW-owned
  invocation, allowing admitted Anthropic-compatible providers to work without
  optional beta support while keeping the setting process-local.
- Make Windows and Linux hosted verification use host-native, deterministic
  fixtures without weakening executable-path or publication rejection checks.
- Keep Windows native acceptance focused on build, execution, installation, and
  uninstallation; aggregate coverage remains a single source-governance gate.
- Bind Claude Code credential lookup to the installed AIGW executable so GUI
  and service launches do not depend on shell `PATH`.
- Isolate Forge test repositories from host Git signing and hook configuration
  so native macOS acceptance cannot wait on workstation Keychain state.
- Align Codex scheduler projection with the current `max_threads` schema,
  retire the conflicting alias without losing user settings, and preserve the
  configured Codex executable during repair and rediscovery.
- Normalize archive ownership metadata so independent GitLab and GitHub
  builders produce byte-identical portable release assets from the same source
  tree, epoch, toolchain, and release inputs.
- Infer the target client from an explicitly selected single-client Profile,
  so `aigw test` and `aigw verify` no longer require a redundant `--for`
  argument. Unscoped Profiles still require an explicit client, and conflicting
  selections fail before network access.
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
- Let an Account declare that Codex Responses items require upstream storage,
  and project the bounded Codex provider identity needed to keep multi-turn
  `rs_...` and tool-call items valid with Codex 0.146.
- Prune stale direct GitLab release tags from persistent CI workspaces without
  removing qualified GitHub provenance, and retain removed release chronology
  in the append-only retirement inventory.
- Align provider-native commit trust anchors with the currently registered
  GitLab and GitHub SSH signing keys.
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
- Use protocol-specific authentication headers for direct Claude and Codex
  connectivity checks, so Anthropic-compatible endpoints no longer receive an
  OpenAI bearer header.
- Preserve qualified GitHub provenance tags while refreshing canonical GitLab
  tags, even when global Git fetch pruning is enabled, and record retired GitLab
  `rc.58` chronology so fresh CI checkouts do not depend on workstation refs.
- Remove runtime and static exclusions for specific `gpt-5.6-*-cdx` profile and model IDs; model identity is now constrained only by general format, references, and client protocol capabilities.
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
- Distinguish a reference-proven JetBrains-owned Air host mirror from a true
  exact AIGW orphan, and recover only the latter through a case-bound
  quarantine and settlement workflow.
- Add secret-free, read-only Air route attestation from bounded forwarding
  evidence without exposing raw routes, credentials, prompts, responses, or
  sessions.
- Preserve existing GitLab Releases by verifying them read-only instead of
  updating them after a publication conflict.
- Keep `aigw route recover air --dry-run --json` idempotent and path-free when
  Air is already externally owned and no AIGW sidecar remains.
- Refuse to create an AIGW-managed Claude launcher from recognizable
  ephemeral Go source-run or compiler output, preventing a durable shim
  from pointing to a binary that disappears after the command exits.
- Recover JetBrains Air only from a verified stale AIGW full-selection and
  fallback-sidecar mismatch, removing AIGW residue and explicit target
  membership without fabricating a JetBrains selection or touching sessions.
- Keep successful provider CLI diagnostics on stderr out of updater protocol
  output, so GitLab release-asset discovery remains valid when `glab` emits
  local configuration warnings.
- Recover GitHub private prerelease discovery and asset retrieval through the
  local `gh` credential path when the official API intentionally returns an
  anonymous 404. No GitHub token is read, exported, or persisted by AIGW.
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
