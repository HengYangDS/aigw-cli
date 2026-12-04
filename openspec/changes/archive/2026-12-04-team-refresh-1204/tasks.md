## 1. Team file

- [x] 1.1 Apply the proposal's replacements and entries to `manifests/team.toml`, with the families that enter and the
      ones that leave, and follow them in the tests that name those families. Done when the team-file tests pass.
- [x] 1.2 Record the refresh in `docs/research/provider-model-qualification.md` and the change in `CHANGELOG.md`. Done
      when the text and link checks pass.
- [x] 1.3 Name DMXAPI's ANT channel in the `shipped-team-file` delta. Done when
      `openspec validate team-refresh-1204 --strict` passes.

## 2. Verification

- [x] 2.1 A fresh review of this Change by a reviewer who has not seen it. Done when its findings are answered in the
      files or in this design. Approved with changes; answered in the next commit: every window and availability now
      rests on the vendors' pages read as raw text, the guan entry keeps the provider's answer apart from the cell's
      effort, the replacement check names the current successors (and the Muse pair the right way round), the spec
      names ANT, and UCloud Carbon's protocol is explained. Hosted checks are the landing gate of the lane's PR.
- [x] 2.2 Pass `mise run check` on the lane head. Done when it passes. Passed on `69a49cfc0` (2026-12-04 18:38,
      statement coverage 95.73%).
