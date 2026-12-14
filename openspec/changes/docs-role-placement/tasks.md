- [ ] 1.1 Move the five pages to the directory of their declared role and
      remove `concepts/`, `experience/` and `operations/`. Done when `git status`
      reports the moves as renames and no page remains under an old directory.
- [ ] 1.2 Rewrite the architecture and guides indexes, fold the operations index
      into guides, and update the documentation root's domain map and role
      sentence. Done when every page under `docs/` is reached from the root map
      or a group index.
- [ ] 1.3 Update every tracked link to the moved pages and the glossary reader's
      path. Done when `rg` over tracked files outside archives and this Change
      finds no old path.
- [ ] 1.4 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry names the five pages and the removed directories.
- [ ] 2.1 Run `mise run check` on the lane head. Done when it exits 0 and this
      task names the head and the counts.
- [ ] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered.
