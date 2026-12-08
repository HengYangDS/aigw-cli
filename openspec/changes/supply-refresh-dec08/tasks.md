## 1. Sweep and admission

- [x] 1.1 Record each candidate's version, publish time and the source it was read from, at `dev e8075bea2`, with the 24-hour floor computed at that moment (2026-12-07T13:44Z): design.md, Context.
- [ ] 1.2 Confirm that no advisory or release note of an admitted release refuses it: the same sources, recorded in design.md under Decisions.

## 2. Pins

- [ ] 2.1 Update `uv`, `gh` and `github:goreleaser/goreleaser` in `.config/mise/config.toml` and re-lock; `mise install --locked` succeeds and `mise outdated --bump` reports no move in the admitted set.
- [ ] 2.2 Update `js-yaml` in `package.json` and its lock entry; add `"license": "MIT"`; the lock diff touches only the expected entries.
- [ ] 2.3 Update the fourteen Go modules; `go mod tidy` leaves `go.mod` and `go.sum` consistent and `go build ./...` succeeds.
- [ ] 2.4 Update `nativeClients.codex` and `nativeClients.claude` in `.config/ci/pipeline.cue`; regenerate the pipelines and confirm the generated files match.
- [ ] 2.5 Move `renovate_image` to 45.19.1 at the recorded digest, and confirm the reference form the repository already uses.

## 3. Verification

- [ ] 3.1 `mise run check` passes on the clean head.
- [ ] 3.2 `mise run native` passes on the clean head.
- [ ] 3.3 The archive head passes a full proof.
