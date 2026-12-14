- [x] 1.1 Move the five pages to the directory of their declared role and
      remove `concepts/`, `experience/` and `operations/`. Done when `git status`
      reports the moves as renames and no page remains under an old directory.
      `038f0b51`: five renames (`git diff -M` reports four R100 and `team-file.md`
      R098 for the one rewritten link), and the three directories are gone.
- [x] 1.2 Rewrite the architecture and guides indexes, fold the operations index
      into guides, and update the documentation root's domain map and role
      sentence. Done when every page under `docs/` is reached from the root map
      or a group index.
      `038f0b51` rewrites the indexes and the root map; `3b9fac8d8` adds
      `docs/reference/README.md`, which the readiness proof required. A walk
      from `docs/README.md` reaches all 36 pages.
- [x] 1.3 Update every tracked link to the moved pages and the glossary reader's
      path. Done when `rg` over tracked files outside archives and this Change
      finds no old path.
      `038f0b51`: `rg` finds no old path outside `openspec/changes/archive` and
      this Change, and a link pass over `docs/` and the three root documents
      reports no unresolved target.
- [x] 1.4 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry names the five pages and the removed directories.
      The entry names all five pages and `concepts/`, `experience/` and
      `operations/`.
- [x] 2.1 Run `mise run check` on the lane head. Done when it exits 0 and this
      task names the head and the counts.
      `check-c2` on `3b9fac8d8`: exit 0, statement coverage 95.45%
      (22995/24090), `dependencies:check` 0; the run is
      `build/ethos/claude-210a1fe7/check-c2.log`.
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered.
      First pass on `3b9fac8d8`: no blocking and no medium problem in the
      artifact; nine findings, five medium and four low — the medium ones in
      this record, two lows in document prose and two lows here — each answered
      in `a0c05c3e1`. Its second pass on `a0c05c3e1` confirmed all nine and
      replaced its verdict with one for `dbe98b556..a0c05c3e1`.
