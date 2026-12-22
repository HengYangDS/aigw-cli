# Design: Repository Tool Follow-Ups and Team Refresh, 2026-12-22

## Context

- **Refusals.** `tools/ci` and `tools/team` write their command results through the `stdout` writer passed
  to `run` and, on an error, `main` logs `"ci command failed"` or `"team command failed"` through
  `terminal.Logger(os.Stderr)` and exits 1. `tools/forge` already frames its result and refusal on
  standard output through `terminal.Renderer` (`Title`, `Section`, `Text`). ETHOS's Screen Surface
  contract says a refusal is a result with a human frame on standard output; a diagnostic that is not a
  result is a log on standard error.
- **Commit subjects.** CI runs `tools/forge commits` with `AIGW_COMMIT_BASE`, the release author email and
  an allowed-signers file; that checks email, signature and subject against `loadCommitSubjectPolicy`.
  The local gates (`tools/ci fast`, `tools/ci source` / `mise run check`) run no provenance check when
  the environment variables are absent. The shared grammar is
  `build|chore|ci|docs|feat|fix|perf|refactor|revert|test` with an optional kebab-case scope and `!`;
  a repository `.ethos/workspace.toml` may only restrict scopes.
- **Coverage.** Both native jobs run `tools/coverage` with one policy floor of 95.00%. The committed
  quality profile measures different statement sets per platform. In the `Verify` run for `b62ff5187`
  (2026-12-21) macOS measured 95.13% (24384/25631) and Linux 95.02% (24269/25541): 0.11 pp apart.
  On 2026-12-18 Linux measured 94.91% while local macOS measured 95.02%, so a local pass did not imply
  the Linux pass.
- **Team.** `manifests/team-observation.toml` was observed at 2026-12-20T01:18:21Z. The curation holds
  Gemini Helium on DMXAPI (`responses`, channel `ant` as `ANT`) and AIHubMix (`responses`); the
  observation lists both DMXAPI routes and the AIHubMix route on `anthropic` as well. Claude Code
  speaks `anthropic` only, so `aigw check claude --model dmxapi/gemini-helium` refused: the route
  declares no protocol Claude speaks. `aigw check hermes --model dmxapi/gemini-helium --depth client`
  already passed on `responses`.

## Goals / Non-Goals

**Goals:**

- `tools/ci` and `tools/team` refuse through one frame on standard output, with no refusal log on
  standard error.
- A lane commit with a subject outside the shared grammar fails the local fast gates and the local
  check before any ticket is queued.
- A local macOS coverage pass implies the Linux floor while the observed platform gap holds.
- Gemini Helium is qualified on Claude Code and Hermes on the three routes, and the shipped team file
  matches a December 22 observation with its evidence recorded.

**Non-Goals:**

- Framing the successful result text of `tools/ci` and `tools/team` that their operators and tests read
  as plain lines.
- Adding `--json` documents to either repository tool; neither has a machine consumer yet.
- Changing the shared commit grammar, the release provenance check, or the CI job definitions.
- Adding or removing curated lines beyond what the December 22 observation and vendor release notes
  support.
- Installing or rebinding another ETHOS runtime, or declaring `[screen] modules`.

## Decisions

1. **Reuse the `forge` execute shape.** `tools/ci` and `tools/team` gain an `execute(args, stdout) int`
   that renders the shared label (`ci` or `team`, plus the subcommand when present), the `failed` title,
   the `Problem` section and the error text through `terminal.Renderer`, and returns 1. The successful
   path is unchanged. `run` keeps its signature, so existing tests stay valid and new tests cover
   `execute`.
2. **One subject check for local and CI.** `tools/forge` gains a `subjects` subcommand that reuses
   `loadCommitSubjectPolicy` and the shared grammar. Its base is `--base` when given, else
   `AIGW_COMMIT_BASE` when set (the CI value), else the merge base of the revision with `dev`. The
   quality graph declares it as a fast gate `commit-subjects` under `qualityDocumentation`, so
   `ci fast`, the lane's commit and check steps, and `ci source` (`mise run check`) all run it once.
   An unresolvable base is a refusal with the base named; a range with no commits passes.
3. **A per-platform floor in the coverage policy.** `platform_minimum_statement_percent` is a table
   keyed by `runtime.GOOS`; a host in the table uses its floor, and other hosts use
   `minimum_statement_percent`. The darwin floor is 95.12%: 95.00% plus the observed 0.11 pp gap is 95.11%,
   and because the comparison is strictly greater, one more 0.01 pp printed step means a macOS pass
   clears 95.12% and Linux stays at or above 95.02%, above the 95.00% floor, while the gap holds. The tool prints and compares the
   floor it used, so the evidence names it. A host without an entry keeps exactly today's threshold.
4. **Helium on `anthropic` comes from the catalog and the curation.** The observation lists the three
   Helium routes on `anthropic`; the curation adds that protocol to the existing DMXAPI and AIHubMix
   holds, keeping `responses`. `tools/team build` then emits both protocols per route, and the
   qualification records freshly measured client outcomes.
5. **The refresh follows `docs/reference/team-file.md`.** Observe, judge new or withdrawn entries
   against vendor release notes, edit curation, build `--strict`, qualify, verify `--strict`, and record
   the dated section. Claude Opus 5.6 and Claude Sonnet 5.6, generally available on 2026-12-21, replaced 5.5
   on DMXAPI, AIHubMix and Suhe.AI. UCloud lists no 5.6 and keeps 5.5; Claude's recommendation names
   UCloud as an alternative on the Opus 5.5 family so a UCloud Token still configures Claude, as the rollout
   guide promises. UCloud's newly listed Gemini Helium was not qualified in this refresh and stays out.
6. **Hermes's multi-protocol route needs its own selection to resolve.** `aigw check hermes --model` refuses
   a model that admits two protocols Hermes speaks when Hermes's selection is on another provider; the
   temporary home selected each route on Responses for the Hermes qualification.

## Risks / Trade-offs

- **The darwin margin is empirical.** It equals the gap measured twice in December (0.11 pp) plus one
  rounding step. If the gap grows, a macOS pass can again miss a Linux failure; the policy's
  `review_condition` and the evidence section name the check, and the margin moves with a measured
  pair. Setting it higher would refuse today's tree (95.13% against 95.12% leaves one step of room).
- **`forge subjects` resolves the integration ref.** It tries the local `dev` ref, then
  `refs/remotes/origin/dev` and `refs/remotes/github/dev`, so a detached CI checkout and a fresh clone
  work; only a repository with none of them and no `AIGW_COMMIT_BASE` fails, naming the base.
- **The added fast gate costs one `go run`.** It runs cached in about a second and fails fast.
- **Qualification and curation changes affect everyone who applies the shipped team file.** Adding a
  protocol to an existing route does not remove the `responses` route, and explicit client selections
  stay.
- **A refresh can add models whose vendor notes are unavailable.** Such a model stays out of the
  curation and is recorded as unjudged rather than added on the catalog listing alone.

## Verification

- `go test ./tools/ci ./tools/team ./tools/forge ./tools/coverage` passed; `go test ./internal/store` and
  `go test ./internal/cli/acceptance` passed after the shipped-model test updates; `go run ./tools/ci fast`
  passed in the lane.
- `go run ./tools/team build --strict` wrote the file with no findings.
- The first check readiness proof refused `docs_length_exceeded:provider-model-qualification.md:508>500`;
  the December 22 section was compressed to 486 non-blank lines.
- `mise run check` inside a host-admission ticket and the independent review are recorded in `tasks.md`.

## Review answers

An independent read-only reviewer covered `b62ff5187..f30d74274` and returned request changes; the
follow-up read of `600e03afa..0720f3b67` returned approve with three non-blocking wording notes, which
the final commit applies.

- **full-quality CI and fresh clones lacked a local `dev` ref.** `forge subjects` now tries `dev`,
  `refs/remotes/origin/dev` and `refs/remotes/github/dev`; tests cover a detached head with only
  `origin/dev` and a non-ancestor base. `docs/guides/forge-operations.md` names the command.
- **Documentation examples named the retired `dmxapi/claude-opus-5-5`.** `product-concepts.md` and
  `team-file.md` now name `dmxapi/claude-opus-5-6`. Two `claudedesktop` tests that read the shipped file
  and the `selection_matrix` Hermes states now select the models the file holds.
- **The platform floor check accepted misspelled hosts and floors below the shared minimum.**
  `validatePlatformFloors` accepts only `darwin` and `linux` and requires a floor above the shared one
  and below 100; tests cover each refusal. The floor arithmetic is stated as 95.00 + 0.11 = 95.11 plus
  one 0.01 pp step for the strictly-greater comparison.
- **The refusal frame was copied in three tools.** `terminal.Execute` holds the shared label, colour
  choice and refusal frame; `tools/ci`, `tools/team` and `tools/forge` call it.
- **Smaller notes.** `tasks.md` no longer claims a stderr assertion; the shared helper's comment says
  the success callback writes its own result.
