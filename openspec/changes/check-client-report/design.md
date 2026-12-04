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

**Goals:** every answer that AIGW does not accept, and every judgement of a Hermes auxiliary slot, keeps the client's
text through the existing channel, the answer first; one constructor for it.

**Non-Goals:** request failures, where the process failed or reported a failed turn; judgements of protocol evidence
(D2); reports without `--verbose`; any change to a verdict or the redaction; the cause of the Hermes misses.

## Decisions

### D1. One constructor beside `Diagnostic`

`Reported(message string, lead []byte, rest ...[]byte) error` returns a `reportedError` with AIGW's message, no
remedy, a lead and the rest. `ClientReport` shows the lead's lines first, whatever the rest holds, then fills the four
lines with the rest's marked lines, or its first lines when none is marked, each distinct line once. The lead is the
client's answer (Claude Code's result, Codex's final response, Hermes's chat) or a Hermes probe's report line; the
rest is its streams. Without a lead a marked line of standard error would push the answer out of the report. Each
part is stripped of terminal sequences on its own, so that a sequence cut at the end of one cannot take the first
character of the next, such as a credential's. `Diagnostic` keeps its explanations and builds on the same type.
Nothing of AIGW's own enters a report.

### D2. Which failures report

A failure reports when AIGW judged the client's answer: the main answer without `AIGW_OK` (Claude Code at both of its
checks, Hermes), Codex's final response without the private challenge, and each judgement of a Hermes auxiliary probe
after the process ended (no report line, a fallback, an exception before or after a route, a route other than AIGW's,
a missing `AIGW_AUX_OK`, a native warning), since the probe's report line is the only evidence of each. Hermes's
warnings on standard error at the version probe and the chat go through `Diagnostic("Hermes", ...)`, which the other
clients already use. A warning while an auxiliary probe serves its slot keeps the slot in its message and reports
through `Reported`, with the probe's line first; `Diagnostic`'s explanations of a deprecated key or of missing model
metadata are not applied there, so such a warning on an auxiliary model is reported but not explained.

Not reported, because AIGW judged the client's protocol evidence rather than an answer, and the stream's own lines
(session start, tool calls, resumed turns) would fill the four lines without the cause: Claude Code's refusal
fallback, its result that does not parse and its alias that requested another model; Codex's judgements of its event stream
(a tool instead of recall, evidence outside its session, a changed session, a reply before the tool read, incomplete
evidence). AIGW's message names what it judged in each. Codex's failed turn inside a stream that exited cleanly is a
request failure and keeps its summary. A process that failed, timed out or was interrupted keeps its present message: its output, when
there is any, is the request failure's, which the external credential runner may already have replaced
(`SuppressExternalCredentialDiagnostics`).

Alternative considered: report request failures too. Their summaries are AIGW's fixed sentences read from the same
output, and their Fix is the retry command; changing that is a separate decision.

### D3. The auxiliary probe prints its answer and its exception, for the report

The probe's JSON line gains `answer`, the first 2,000 characters of the reply, and `detail`, the first 2,000
characters of the exception's text, as its first keys, written in UTF-8 without escapes, so that a reply in Chinese
is read as itself and takes one character per character. The probe does not cut them to the report's bound: AIGW
redacts the whole line before `ClientReport` cuts it at 300 characters, so a Token that an exception quotes is
redacted whole wherever it stands, and a cut at 2,000 lies outside what a reader sees. At most one of the two is
filled, so either begins inside the bound. AIGW never puts either into its message: the reason and the class name enter it only through the
short word patterns, as before (D4 of `hermes-aux-verification`). The failure's report is the probe's standard output
and standard error, so the line, with the answer and the exception, reaches a reader only through `ClientReport`. This
replaces that design's "it prints no answer, error text or credential": the probe still prints no credential, and the
redaction covers a Token that an exception quotes.

### D4. Messages drop "diagnostics suppressed" where they now report

A message that ends in "diagnostics suppressed" and now carries a report loses that phrase, which would no longer be
true. Messages of the failures in the Non-Goals keep it.

### D5. Codex's final response is read up to 2 KiB

The check read the final response up to the challenge's length and two bytes, and refused a longer one with "response
exceeds", without a report; a wrong answer is usually a sentence. The bound is now 2,048 bytes: a wrong answer of a
few sentences keeps its report, and a longer one is still refused as before.

### D6. Hermes's external helper, and a failure without a report

Codex's and Claude Code's checks wrap their runner with `SuppressExternalCredentialDiagnostics` when an external
helper supplies the Token, whose output can stand in the client's; Hermes's now does too, so a Hermes warning under
such a helper carries the runner's fixed line, never the helper's. The check holds no credential for such a client,
so no report was shown before either. A failure that keeps no report, because AIGW holds no credential or the client
printed nothing, sends the reader to run the client itself "to read what it reports", no longer "its warning", which
a missing marker does not have.

### D7. The requirement moves to `client-verification`

The requirement that runs the client privately lived in `model-selection`, at 496 non-blank lines. This Change's
additions to it would bring that specification to 508, past the repository's limit of 500
(`.config/checks/scc/policy.toml`); the first archive showed it, and was compensated before any publication. The
requirement moves whole, under its title and with every scenario, to `client-verification`, whose purpose is how a
real client session proves a model at the client depth of `aigw check`: a `REMOVED` delta in `model-selection` names
the destination, and an `ADDED` delta in `client-verification` carries the complete text. No sentence was shortened
to fit the count.

## Risks / Trade-offs

- **The rest of a report shows marked lines first.** After the lead, a stream with a marked line shows only its marked
  lines, so unmarked start-up lines of Hermes do not appear beside a warning.
- **An answer can quote what the operator sent.** The probes send fixed prompts, and the report is redacted and shown
  only on request.
- **A report needs the session's credential.** A client whose Token an external helper supplies still shows none.
- **The probe program is tested only by the native acceptance.** The unit tests feed the probe's JSON line; the new
  keys reach a real Hermes only in the release tool's journey, which runs the probe on the pinned Hermes.
