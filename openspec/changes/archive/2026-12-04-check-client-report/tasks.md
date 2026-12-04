## 1. Implementation

- [x] 1.1 Add `Reported` to `internal/adapter/verification` beside `Diagnostic`, with a test that its report keeps the
      bounds, redaction and credential condition of `Diagnostic`'s. Done when the package's tests pass.
- [x] 1.2 Report Claude Code's and Codex's completed sessions without the marker or the challenge, with tests that the
      report holds the answer. Done when both packages' tests pass.
- [x] 1.3 Report Hermes's main answer without `AIGW_OK`, explain its warnings through `Diagnostic`, and report every
      auxiliary judgement after the probe ran; the probe prints `answer` and `detail`. Done when the Hermes package's
      tests pass, including one per judgement that its report holds the probe's line and no message carries it.
- [x] 1.4 Update the terminal experience page and the changelog. Done when both say which failures report.

## 2. Verification

- [x] 2.1 A fresh review of this Change by a reviewer who has not seen it. Done when its findings are answered in the
      code or in this design.
- [x] 2.2 Pass `mise run check` on the lane head. `45522a328`, 2026-12-05 01:11: passed, statement coverage 95.73%.
