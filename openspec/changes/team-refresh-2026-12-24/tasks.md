## 1. Refresh

- [ ] 1.1 Re-observe the four declared providers with `go run ./tools/team observe`. Done when
      `manifests/team-observation.toml` carries a new `observed` time and names every provider that
      answered; an incomplete read writes nothing and names the provider whose catalog could not be
      read.
- [ ] 1.2 Judge every curated line against its vendor's release notes. Done when each line's family
      on each provider is either unchanged with the reason or named as moving, and the judgement is
      written in the design's "Observation" section with the note read.
- [ ] 1.3 Move the families that judgement moves in `manifests/curation.toml` and derive
      `manifests/team.toml` with `go run ./tools/team build`. Done when `--strict --check` passes and
      `tools/team verify` exits 0.
- [ ] 1.4 Record the outcome in `CHANGELOG.md` under `[Unreleased]` and the dated section in
      `docs/research/provider-model-qualification.md`. Done when the entry names what moved, what
      stayed, and why.

## 2. Gates

- [ ] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits 0 and this
      task names the head, ticket and coverage.
