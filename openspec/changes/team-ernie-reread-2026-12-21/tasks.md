## 1. Evidence record

- [x] 1.1 Add the "December 21: ERNIE 5.1 window re-read" section to `docs/research/provider-model-qualification.md`
      before the December 20 section, naming the page, the read method, the three figures and the same day's
      qualification pass. Done when the section is present and the repository's fast gates pass on the lane head.
      Evidence: the section is added; `lane.zsh gates` reports `fast gates ok`.
- [x] 1.2 Confirm the shipped team file and curation declaration are unchanged. Done when `go run ./tools/team
      build --strict --check` passes on the lane head.
      Evidence: `tools/team build --strict --check` reports `manifests/team.toml matches the projection`.
