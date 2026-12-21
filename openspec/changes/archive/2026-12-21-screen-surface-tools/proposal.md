# Screen Surface For Repository Tools

## Why

ETHOS's product design contract (R-65, Screen Surface) requires each command's result to be rendered by a
presentation module, on standard output as a human frame or a 2-space indented JSON document whose first keys
are `schema_version` and its outcome, and its diagnostics to go to standard error through the language's
structured logger. A scan of this repository with ETHOS's Screen Surface paradigm (ETHOS dev source
`2dca279f2`) reported seven gaps on 2026-12-21:

- **screen-output (2):** `tools/ci/markdown/lint.mjs`, `tools/forge/main.go`.
- **structured-logging (5):** `tools/ci/main.go`, `tools/ci/markdown/lint.mjs`, `tools/ci/release-age.mjs`,
  `tools/gitfixture/gitfixture.go`, `tools/team/main.go`.

The contract's declaration, `[screen] modules` in `.ethos/profile.toml`, cannot land yet: the bound ETHOS
runtime, 0.2.0-beta.15, refuses that section (`extra_forbidden:screen`), and no installed runtime contains
the Screen Surface check. The repository therefore repairs the writes themselves in this Change, so that the
scan is clean without a declaration, and records the declaration as the follow-up once a runtime that reads it
is installed and this repository is rebound.

## What Changes

- `internal/terminal`, the Go presentation module, owns the process diagnostic logger:
  `terminal.Logger(out)` returns a `log/slog` logger that writes a human-readable record when `out` is a
  terminal and one JSON object per line otherwise, with `LOG_FORMAT=human|json` overriding the choice. The
  environment map that colour and width decisions read moves there from `internal/cli`.
- The architecture policy places `internal/terminal` below the `internal/app` rows, keeps `internal/app` off it with a
  floor at `internal/adapter`, and lowers the `tools` floor to `internal/terminal`, so repository tools reach the
  presentation module.
- `tools/forge` returns its result message from `run` and renders the result or refusal as a human frame on
  standard output through `terminal.Renderer`; its flag sets stop writing usage directly to standard error, and
  `-h` carries the flag listing in the frame.
- `tools/ci`, `tools/team` and `tools/gitfixture` send their diagnostics to standard error through
  `terminal.Logger`.
- `tools/ci/presentation.mjs` renders the Node tools' human frames on standard output; `lint.mjs` writes its
  result frame, diagnostics included, to standard output; `release-age.mjs` writes its refusal frame there.
- The Node and Go tests follow the changed signatures, streams and output.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This Change changes no product behavior, so `.openspec.yaml` declares `skip_specs: true`.

## Impact

`internal/terminal`, `internal/cli/app.go`, `.config/checks/architecture/policy.toml`, `tools/forge`,
`tools/ci`, `tools/team`, `tools/gitfixture` and their tests. No product command behavior changes; the product
binary only loses its private copy of the environment-map helper. No changelog entry is needed.
