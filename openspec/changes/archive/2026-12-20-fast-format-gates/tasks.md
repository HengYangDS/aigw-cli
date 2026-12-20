# Tasks: Fast Format Gates And The Product Executable

## 1. Implementation

- [x] 1.1 Mark `format` and `cue-format` fast in `tools/ci/quality.go`; `go test ./tools/ci` passes and `go run
      ./tools/ci fast` names both gates. `go test ./tools/ci -count=1` ok (28.6 s); `ci fast` printed `==>
      cue-format` and `==> format`, both passed.
- [x] 1.2 Add `system/surfaces.toml` with `[runtime] executables = ["aigw"]` and classify it in
      `.config/checks/architecture/policy.toml`; the quality graph validation accepts the class. The `architecture`
      gate returned `ok: true`; ETHOS's reference closure reports no gap for `docs/guides/team-rollout.md` with the
      declaration and `executable:aigw` without it.
- [x] 1.3 Record the `ETHOS_CHANGE` selection for `mise run fix` in `CONTRIBUTING.md`, after task 2.1 shows
      that it clears the ambiguity gap.

## 2. Local gates

- [x] 2.1 Run `mise run fix` in the lane without and with `ETHOS_CHANGE=fast-format-gates`; record in the
      design that the ambiguity gap clears and that the `aigw` reference gap is gone. Without the variable it
      stopped at `openspec_active_change_ambiguous:fast-format-gates,history-rebuild`; with it, `formatted`.
- [x] 2.2 Run the lane check on the implementation head; record the ticket and result in the design. `acc7db206`:
      `check=0` at 19:45:52, statement coverage 95.13%, `dependencies:check=0`; ticket `check-fastformat`
      queued 11:32:42Z, admitted 11:33:48Z, released 11:45:52Z. The later `tasks.md`/`design.md` edits passed
      `format`, `markdown`, `spelling` and `openspec` in the commit steps at `684fc4edf` and `3377a6310` (`fast
      gates ok`).
- [x] 2.3 Obtain an independent review of the Change's range and answer its findings in code or in the design.
      A fresh read-only reviewer read `951c08aa2..3377a6310` and approved; its findings (the task 2.2 wording, the
      extra space after the colon in the quoted gap, the commit-step evidence covering both later commits) are
      answered in these documents.
