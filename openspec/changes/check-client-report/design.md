## Context

`internal/adapter/verification` holds `reportedError`: AIGW's message and remedy, and the client's output behind a
pointer that only `ClientReport(credential)` reads. That method returns at most four distinct lines of at most 300
characters, without control characters, with the session's Token and the known credential forms redacted and the home
written as `~`; without a credential it returns nothing. `internal/cli/check` asks every session failure for that
interface (`sessionFailure`) and shows the report with `--verbose` in the text and in `failure.client_report`, and its
Fix sends a run without `--verbose` to the same check with it. Only `Diagnostic`, the explanation of a client's
warning, builds a `reportedError`, and only Codex and Claude Code call it. The decision behind the channel (show the
client's lines on request, and only with the session's credential) was taken on 2026-11-14 and stays.

## Goals / Non-Goals

**Goals:** every completed session that AIGW does not accept keeps what the client printed, through the existing
channel; one constructor for it.

**Non-Goals:** request failures, where the process failed; reports without `--verbose`; any change to a verdict, a
bound or the redaction; the cause of the Hermes misses.

## Decisions

### D1. One constructor beside `Diagnostic`

`Reported(message string, output ...[]byte) error` returns a `reportedError` with AIGW's message, no remedy, and the
outputs joined by newlines. `Diagnostic` keeps its explanations and builds on the same type. A caller passes only the
client's own text: its streams, the reply that it returned (Claude Code's result), or one of its lines placed first
(a Hermes probe's report line, which `ClientReport` then does not repeat). Nothing of AIGW's own enters a report.

### D2. Which failures report

A failure reports when the client process completed and AIGW judged what it printed: the main answer without
`AIGW_OK` (Claude Code at both of its checks, Hermes), Codex's final response without the private challenge, and each
judgement of a Hermes auxiliary probe after the process ended (no report line, a fallback, an exception before or
after a route, a route other than AIGW's, a missing `AIGW_AUX_OK`, a native warning). Hermes's warnings on standard
error at the version probe and the chat go through `Diagnostic("Hermes", ...)`, which the other clients already use;
a warning while an auxiliary probe serves its slot keeps the slot in its message and reports through `Reported`. The
chat runs first, so a warning that `Diagnostic` would explain has already failed the session there. A process that failed, timed out or was interrupted keeps its present message: its output, when
there is any, is the request failure's, which the external credential runner may already have replaced
(`SuppressExternalCredentialDiagnostics`).

Alternative considered: report request failures too. Their summaries are AIGW's fixed sentences read from the same
output, and their Fix is the retry command; changing that is a separate decision.

### D3. The auxiliary probe prints its answer and its exception, for the report

The probe's JSON line gains `answer`, the first 200 characters of the reply, and `detail`, the first 200 characters of
the exception's text, as its first keys: `ClientReport` cuts a line at 300 characters, and at most one of the two is
filled, so either stays inside the bound. AIGW never puts either into its message: the reason and the class name enter it only through the
short word patterns, as before (D4 of `hermes-aux-verification`). The failure's report is the probe's standard output
and standard error, so the line, with the answer and the exception, reaches a reader only through `ClientReport`. This
replaces that design's "it prints no answer, error text or credential": the probe still prints no credential, and the
redaction covers a Token that an exception quotes.

### D4. Messages drop "diagnostics suppressed" where they now report

A message that ends in "diagnostics suppressed" and now carries a report loses that phrase, which would no longer be
true. Messages of the failures in the Non-Goals keep it.

## Risks / Trade-offs

- **A report shows the client's marked lines first.** When standard error carries a warning, `ClientReport` shows only
  the marked lines, so the answer may not appear; for the main answer the warning check comes first and has already
  failed the session.
- **An answer can quote what the operator sent.** The probes send fixed prompts, and the report is redacted and shown
  only on request.
- **A report needs the session's credential.** A client whose Token an external helper supplies still shows none.
- **The probe program is tested only by the native acceptance.** The unit tests feed the probe's JSON line; the new
  keys reach a real Hermes only in the release tool's journey, which runs the probe on the pinned Hermes.
