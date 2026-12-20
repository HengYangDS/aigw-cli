# Design: Fast Format Gates And The Product Executable

## Context

- The quality graph in `tools/ci/quality.go` is the one owner of the gates. `Fast: true` marks the gates
  `go run ./tools/ci fast` runs; the lane driver runs that command in its `commit`, `gates` and `check` steps
  before a commit is made or a host check ticket is queued.
- Today the fast set is `openspec`, `markdown`, `spelling`, `toml`, `changelog`, `architecture`, `go-analysis`.
  `format` (`ethos lane format --check --root .`) and `cue-format` (`cue fmt --check --files .config/ci`) are
  not marked, though both refuse in seconds on a clean lane.
- Patch-based admission (`ethos lane format --apply`, and so `mise run fix`) judges the references of the
  changed postimages against the baseline's native-owned references. `aigw` is not owned by any declaration in
  this repository: the product is a Go binary, and ETHOS reads no Go product manifest for executable names. The
  declaration that admits an executable is `[runtime] executables` in `system/surfaces.toml`, which ETHOS's
  reference policy already reads for adopters.
- `ethos lane format --apply` resolves the active Change through the same selection as prewrite admission;
  `ETHOS_CHANGE` is that selection's environment variable.

## Goals / Non-Goals

**Goals:**

- A lane that edits Markdown or CUE learns of a format drift before it commits or queues a host check.
- `mise run fix` works in a lane that holds more than one active Change and whose format patch touches a
  document that shows `aigw` commands.

**Non-Goals:**

- Changing which gates `quality`, `source` or the proof run.
- Changing ETHOS or its reference policy.
- Any product behavior.

## Decisions

1. **Mark the two format gates fast in the graph.** The repository, not the lane driver, decides which gates
   are cheap enough to run before a commit or a queued check. No list is copied outside the repository.
2. **Declare `aigw` in `system/surfaces.toml`.** The file is the native declaration ETHOS's reference policy
   reads for a repository's runtime executables. The repository writes the minimal declaration:
   `[runtime] executables = ["aigw"]`. It carries no `schema` key and no `[[surface]]` entry, because the
   repository does not adopt the product-surface contract beyond this declaration; the policy reader needs
   neither.
3. **Classify `system/surfaces.toml` in `repository-metadata`.** Every tracked carrier resolves to one class;
   the declaration is portable product metadata, and the class already runs the `format`, `spelling`,
   `ci-projection` and `coverage` gates.
4. **Record the `ETHOS_CHANGE` selection in `CONTRIBUTING.md`.** It is existing ETHOS behavior, tested in this
   Change by running `mise run fix` with and without it in a lane with two active Changes. The guidance names
   the command and the variable; it adds no repository code.

## Risks / Trade-offs

- The fast set grows by two gates: `ethos lane format --check` reads 75 files and `cue fmt --check` reads
  `.config/ci`. Both took seconds in the 12-20 lane; the 600 s bound on the fast set stays ample.
- The `format` gate runs `ethos`, which the lane's locked Mise environment provides; the lane driver already
  runs `mise exec --locked -- go run ./tools/ci fast`, so the tool is on the path.
- The `system/surfaces.toml` declaration admits the executable `aigw` wherever a changed carrier names it; it
  admits no other name. If ETHOS later validates the full surfaces schema for adopters, the file gains the
  schema reference and a surface entry then.
- Adding `format` to the fast set means a lane whose `ethos` version is older than the format ownership it
  needs will now stop at commit rather than at check; the failure names the gate and the command it ran.

## Migration Plan

None: no stored state, schema or released program changes. The lane driver needs no edit; it already runs
`go run ./tools/ci fast`.

## Open Questions

None. `mise run fix` in this lane stopped at `openspec_active_change_ambiguous:fast-format-gates,history-rebuild`
without `ETHOS_CHANGE` and reported `formatted` with `ETHOS_CHANGE=fast-format-gates`; ETHOS's reference closure
reports no gap for `docs/guides/team-rollout.md` once `system/surfaces.toml` admits `aigw`.

## Verification

- `go test ./tools/ci` covers the fast selection: `TestFastRunsTheMarkedGates` derives its expectation from the
  graph's marks, and the new marks appear in its output.
- `go run ./tools/ci fast` in the lane runs `format` and `cue-format` and names them.
- `ETHOS_CHANGE=fast-format-gates mise run fix` in the lane clears both gaps and reports `formatted` or `ready`;
  without the variable the ambiguity gap remains.
- The full `mise run check` runs the `format` and `cue-format` gates as before, now also inside `fast`.
- The lane check ran on `acc7db206`: `check=0` at 19:45:52, statement coverage 95.13% (24356/25602
  statements) over the 95.00% floor, `dependencies:check=0`, under ticket `check-fastformat` (queued
  2026-12-20T11:32:42Z, admitted 11:33:48Z, released 11:45:52Z). The only later change is `tasks.md` and
  `design.md`, which passed `format`, `markdown`, `spelling` and `openspec` in the commit steps at
  `684fc4edf` and `3377a6310`.
