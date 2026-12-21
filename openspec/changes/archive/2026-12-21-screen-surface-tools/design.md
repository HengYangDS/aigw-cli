# Design: Screen Surface For Repository Tools

## Context

- The Screen Surface contract lives in ETHOS's `docs/governance/product-design-contract.md`. Its machine
  form in the repository paradigm (ETHOS dev source `2dca279f2`) reports two obligations: `screen-output` for
  a direct standard-output write outside `[screen] modules`, and `structured-logging` for a direct
  standard-error write outside them. Comments and string literals are blanked before a form matches; Go reads
  `fmt.Print*`, `fmt.Fprint*(os.Stdout|os.Stderr, ...)`, `os.Stdout.Write`, `os.Stderr.Write` and `log.Print*`;
  JavaScript reads `console.log`, `console.error`, `console.warn`, `process.stdout.write` and
  `process.stderr.write`.
- The contract's declaration, `[screen] modules` in `.ethos/profile.toml`, is read by the Screen Surface
  profile schema. This repository is bound to ETHOS 0.2.0-beta.15 (`.git/ethos/runtime/CURRENT`), whose
  `RepositoryProfileDeclaration` forbids unknown keys: run with the bound runtime's own Python, today's
  profile validates and the profile plus `[screen]\nmodules = ["internal/terminal/"]` returns
  `invalid ('extra_forbidden:screen',)`. None of the eight installed runtimes contains `screen_output.py`
  (read on 2026-12-21), and ETHOS dev `2dca279f2` is untagged. The declaration is therefore a follow-up.
- The reference implementation is `internal/terminal`: `Renderer` writes through its own `out` writer, so no
  raw write form appears in it, and `cmd/aigw/main.go` renders through it. Repository tools could not import
  it: `layer_floors."tools" = "internal/adapter"` refuses every row above `internal/adapter`, and tools may
  not import a same-row sibling without a declared seam.
- aigw-cli has no `log/slog` user yet. `tools/ci` and `tools/team` write their results through the `stdout`
  writer passed to `run`; their `main` wrote the returned error with `fmt.Fprintln(os.Stderr, err)`.
- `tools/forge` printed its four verification results with `fmt.Printf`/`fmt.Println` inside `run`, and
  `execute` wrote the error to standard error. Its flag sets used `flag.ContinueOnError` without
  `SetOutput(io.Discard)`, so the `flag` package wrote usage text to standard error beside the returned error.
- The Node checkers `tools/ci/markdown/lint.mjs` and `tools/ci/release-age.mjs` printed with `console.log`,
  `console.error` and `process.stderr.write`. `tools/ci/test/text.test.mjs` copies `lint.mjs` alone into a
  fixture in its missing-dependency case; `tools/ci/test/release-age.test.mjs` expects the reader's verdict on
  standard error and an empty standard output.
- Survey: `tool-survey` on 2026-12-21 for Go `log/slog` handler selection and a Node human-frame renderer
  found no installed capability covering either. Both use the language's own facility, Go's `log/slog` and
  Node's `node:console` `Console` class, inside the two presentation modules.

## Goals / Non-Goals

**Goals:**

- The seven reported gaps disappear: every result goes through a presentation module to standard output and
  every diagnostic goes through the configured structured logger to standard error.
- The repair survives without the `[screen] modules` declaration, and stays consistent with it once it lands.

**Non-Goals:**

- Adding `[screen] modules` to `.ethos/profile.toml`, which the bound runtime rejects, or installing and
  rebinding another ETHOS runtime (the ETHOS session owns the host runtime store).
- Adding `--json` machine documents to repository tools that have no machine consumer; the contract's
  machine rendering is added when one exists.
- Converting the result text of `tools/ci` and `tools/team` that they write through a passed `stdout` writer
  into frames: the scan reports no gap there, their operators and tests read that text, and `tools/team`'s
  output is the team-file projection they check.
- Changing product command behavior.

## Decisions

1. **Reuse `internal/terminal` as the Go presentation module.** The contract's repair text names it as the
   reference implementation; a second tools-only renderer would duplicate frames, problems and colour rules.
   A seam cannot open it to tools: `validateLayers` accepts a seam only inside the declaring subtree at or
   below its row, and `layer_seams."tools" = ["internal/terminal"]` is refused with "may name only its own
   subtree's packages at or below its row". Instead the policy places `internal/terminal` in its own row
   below the `internal/app` rows (it imports only `internal/adapter` and rows below) and sets
   `layer_floors."tools" = "internal/terminal"`, so tools reach the presentation module and the rows below
   it while `internal/app`, `internal/cli` and `cmd/aigw` stay refused. Moving `internal/terminal` to a lower
   row would also let `internal/app` import it, which the shared row refused before; `layer_floors."internal/app"
   = "internal/adapter"` keeps use cases off the presentation layer, and `tools/architecture/layers_test.go`
   pins both floors. The comment states this. The admission is used by `tools/forge`, `tools/ci`, `tools/team`
   and `tools/gitfixture`.
2. **Configure the Go logger once in `internal/terminal`.** `terminal.Logger(out io.Writer) *slog.Logger`
   returns a `slog.Logger` whose handler is `slog.NewTextHandler` when `out` is a terminal file and
   `slog.NewJSONHandler` otherwise; `LOG_FORMAT=human` or `LOG_FORMAT=json` overrides the choice, and any
   other value is read as unset. The level is `info`. Diagnostics call it per invocation with the stream they
   were given: `tools/ci` and `tools/team` log `"ci command failed"` / `"team command failed"` with the
   returned error as the `error` attribute; `tools/gitfixture` logs `"isolate host Git policy"` and
   `"remove isolated Git policy"` with the error. A refusal that is a command's result is not logged.
3. **`tools/forge` separates its result from its rendering.** `run(arguments) (string, error)` returns the
   verified message; `execute(arguments []string, stdout io.Writer) int` renders it. Success is the frame
   `forge  <command> verified` with one `✓` row carrying the message; failure is `forge  <command> failed`
   with a `Problem` section carrying the error text, exit 1. Colour follows `terminal.ColorEnabled` over
   `terminal.Environment(os.Environ())` and `terminal.Interactive` on standard output. `parseFlags` sends the
   flag package's output to a buffer, so a flag error returns through the failure frame instead of writing
   usage to standard error; for a parse error the frame carries the usage line and the flag package's output
   (its message, if any, followed by the listing), so `-h` and an invalid flag both show the listing. The four
   message texts keep their wording (`product commit provenance: N verified commit(s)`, `product release tag
   signature: verified (TAG)`, `product release tag set: verified`, `remote branch objects verified: REMOTE
   (N ref(s))`).
4. **Move the environment map into `internal/terminal`.** `terminal.Environment(values []string)
   map[string]string` is the one reader of `NAME=value` entries for presentation decisions;
   `internal/cli/app.go` calls it instead of its private `environmentMap`, and `tools/forge` uses it for
   colour. `terminal.ColorEnabled` also refuses colour when `TERM=dumb`, as R-65 allows colour only on a
   terminal that is not dumb and `NO_COLOR` is unset.
5. **Give the Node tools a presentation module, `tools/ci/presentation.mjs`.** It binds Node's `Console` to
   `process.stdout` (with `colorMode: false`) and exports `writeFrame(command, outcome, reasons)`: the line
   `command  outcome`, a 40-column rule, then one indented line per reason prefixed `✓` for `ok` and `✗` for
   `failed`; multi-line reasons are split and every line is indented. `lint.mjs` writes
   `markdown-lint  ok` with `checked N Markdown files`, or `markdown-lint  failed` with the markdownlint
   diagnostics, on standard output, and keeps its exit status. `release-age.mjs` writes
   `release-age  failed` with its problems on standard output and stays silent on success, as its test
   expects. Neither checker emits a diagnostic log, so the module names no logger yet; a diagnostic the
   runtime itself prints for a thrown error stays Node's own.
6. **Update the tests to the new contract.** `tools/forge` tests pass a stdout buffer to `execute` and read
   the frame there; `run` call sites take the two returned values. The Node text test asserts the missing
   dependency fixture with `presentation.mjs` copied beside `lint.mjs`, and a failing lint check leaves
   standard error empty and holds the diagnostics on standard output. The release-age test reads the verdict
   on standard output and asserts an empty standard error. `internal/terminal/log_test.go` covers the JSON
   default, the `LOG_FORMAT=human` override and the record attributes.

## Verification

- The ETHOS dev Screen Surface scan (`scan_screen_gaps.py` on ETHOS `2dca279f2`, filtering `screen-output`
  and `structured-logging`) run on this lane's worktree after the implementation reported `[]` and
  `total 0`: all seven reported gaps are gone.
- `go run ./tools/architecture --root .` reported `ok: true`, `total: 0`.
- `go test ./internal/terminal ./internal/cli/... ./tools/architecture ./tools/forge ./tools/ci/...
  ./tools/team ./tools/gitfixture -count=1` passed under the locked mise toolchain; `node --test
  tools/ci/test/text.test.mjs tools/ci/test/release-age.test.mjs` passed 50 of 50.
- The lane check ran on `e9a2227bd`: `check=0` at 09:54:40, statement coverage 95.13% (24376/25623
  statements) over the 95.00% floor, `dependencies:check=0`, under ticket `check-screen-surface` (queued
  2026-12-21T01:42:13Z, admitted 01:42:14Z, released 01:54:40Z; swap used 80.0 MB, pressure level 1). The
  readiness proof before it reported only `full_proof_requires_execute`. The commit before it passed the
  fast gates. The later review-answer commit changes the policy floor, `tools/forge/main.go`,
  `internal/terminal/terminal.go` and tests; the lane check runs again on that head.
- The second lane check ran on `cb9850494`: `check=0` at 10:45:15, statement coverage 95.13%
  (24384/25631 statements), `dependencies:check=0`, under ticket `check-screen-surface-2` (queued
  2026-12-21T02:27:40Z, admitted 02:32:26Z, released 02:45:15Z; swap used 80.0 MB, pressure level 1).
- The reviewer's first nit is answered in `fe4f95e5d`, which changes `tools/forge/main.go` and its test again;
  the lane check runs on the head that carries it.
- The third lane check ran on `c7fa4d263`: `check=0` at 11:51:55, statement coverage 95.13%
  (24384/25631 statements), `dependencies:check=0`, under ticket `check-screen-surface-3` (queued
  2026-12-21T03:10:34Z, admitted 03:38:22Z, released 03:51:55Z; swap used 80.0 MB, pressure level 1).
- The wording correction after the follow-up read changes only this design document; the lane check and the
  full proof run on the final head.

## Review answers

An independent reviewer read `7568efebe..e9a2227bd` and reported no blocking finding. Its findings and the
answers:

- **Important, policy over-admission:** moving `internal/terminal` to a lower row let `internal/app` import
  it. Answered in code: `layer_floors."internal/app" = "internal/adapter"` in
  `.config/checks/architecture/policy.toml`, with `TestLayerFloorsKeepUseCasesOffThePresentationLayer` in
  `tools/architecture/layers_test.go`; `go run ./tools/architecture --root .` reports `ok: true, total: 0`.
- **Nit, `-h` help discarded:** `parseFlags` in `tools/forge/main.go` now carries the flag listing in the
  failure frame, pinned by `TestExecuteHelpCarriesTheFlagListing`.
- **Nit, `tools/ci` and `tools/team` refusals logged rather than framed:** out of scope, as the Non-Goals
  record; the scan reported no gap there and their operators and tests read that text.
- **Nit, colour ignores `TERM=dumb`:** answered at the shared owner, `terminal.ColorEnabled`, with a test
  case in `internal/terminal/terminal_test.go`.
- **Nit, proposal wording:** the proposal now describes the layer row and floors instead of a seam.
- **Nit, test precision:** the Node success test now asserts an empty standard error and the
  `markdown-lint  ok` frame; the forge write-failure test keeps the same valid fixture arguments and checks
  the non-zero exit.
- **Count:** the design now states the eight installed runtimes read on 2026-12-21.

A follow-up read of `e9a2227bd..cb9850494` approved the answers and reported three nits:

- **Nit, flag error reason discarded:** `parseFlags` returned only the usage line for a non-help parse error.
  Answered in code in `fe4f95e5d`: the frame carries the usage, the flag package's message and the listing,
  pinned by `TestExecuteFlagErrorCarriesTheReason` for an unknown flag and a missing flag value.
- **Nit, reused commit messages:** `ff579164d` and `cb9850494` repeated the implementation subject; they
  stay as committed. Each later commit has its own message.
- **Nit, task 2.3 unchecked:** ticked now that the review is answered.

A further read of `cb9850494..c7fa4d263` approved the flag error fix and reported one wording nit:

- **Nit, `-h` wording:** Decision 3 said the frame carries the flag package's message for any parse error,
  including `-h`; the flag package prints no message for `-h`. Decision 3 now states the usage line and the
  flag package's output (its message, if any, followed by the listing).

## Risks / Trade-offs

- `tools/forge`'s console text changes from `product release tag set: verified` to a frame carrying the same
  message. No script parses its output: `.config/ci/pipeline.cue`, `.github/workflows/verify.yml` and the
  guides invoke it and read the exit status; the tests assert the frame.
- A failing `node tools/ci/markdown/lint.mjs` or `release-age.mjs` under `tools/ci`'s `systemRunner` no longer
  puts its details into the wrapped error text, because its details are now the result on standard output,
  which `systemRunner` leaves live on the operator's terminal; `systemOutputRunner`, which the Go tests use,
  captures both streams together.
- `LOG_FORMAT` with any value other than `human` or `json` behaves as unset.
- The Node `Console` writes to the process streams through their own buffering and drains because both
  checkers set `process.exitCode` instead of calling `process.exit`; a future checker that calls
  `process.exit` directly could truncate a frame.

## Follow-up

When a runtime that contains the Screen Surface check is installed and this repository is rebound to it, add
`[screen] modules` to `.ethos/profile.toml` naming `internal/terminal/`, `tools/ci/presentation.mjs` and the
tool modules that write screen streams through `internal/terminal` or their passed writer, then confirm
`ethos status --json` reports no `repository_paradigm_screen_output` or
`repository_paradigm_structured_logging` gap.
