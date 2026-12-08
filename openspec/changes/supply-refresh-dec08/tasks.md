## 1. Sweep and admission

- [x] 1.1 Record each candidate's version, publish time and the source it was read from, at `dev e8075bea2`, with the 24-hour floor computed at that moment (2026-12-07T13:44Z): design.md, Context.
- [x] 1.2 Confirm that no advisory refuses an admitted release: `npm install` reported 0 vulnerabilities, and `osv-scanner scan --lockfile=go.mod --lockfile=package-lock.json` read 47 Go and 111 npm packages and found no issue (2026-12-08 22:12).

## 2. Pins

- [x] 2.1 Update `uv`, `gh` and `github:goreleaser/goreleaser` in `.config/mise/config.toml` and re-lock: `mise lock` checked 63 targets and pruned the three old versions, `mise install --locked` installed them, and `mise outdated --bump` then reported every tool up to date.
- [x] 2.2 Update `js-yaml` in `package.json` and its lock entry, and add `"license": "MIT"`: the lock diff touches four entries and `npm install` reported 0 vulnerabilities.
- [x] 2.3 Update the Go modules: `go get -u ./...` and `go mod tidy` moved six modules; the nine others have no place in `go.mod`, so no package in the build selects their newer release (design.md, Decision 5).
- [x] 2.4 Update `nativeClients.codex` and `nativeClients.claude` in `.config/ci/pipeline.cue`; `go run ./tools/ci project` regenerated the pipelines and `--check` agreed.
- [x] 2.5 Move `renovate_image` to 45.19.1 at the recorded digest; the image was pulled and tagged so the dependency check can run without a pull.

## 3. Verification

- [x] 3.1 `mise run check` passed on `53469b9e5`: `check=0`, statement coverage 95.44% over the 95.00% floor, `dependencies:check=0`.
- [x] 3.2 `mise run native` passed on `53469b9e5`: every package `ok`, statement coverage 95.44%.
- [ ] 3.3 The archive head passes a full proof.
