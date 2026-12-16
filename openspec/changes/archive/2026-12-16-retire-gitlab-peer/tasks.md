# Tasks

## 1. Peer declaration

- [x] 1.1 Remove the GitLab block from `.ethos/release.toml`, leaving GitHub as the only publication peer. Done when a
      `ethos publish` preview of the branch names one peer and `ethos status` reports no schema gap.

## 2. CI projection

- [x] 2.1 Remove the GitLab root object and every field that serves it from `.config/ci/pipeline.cue`, including the
      peer loop member at `:215` and `nativeArtifactScope` at `:420-440`, in one edit. Done when
      `go run ./tools/ci project` regenerates both GitHub workflows byte-identically and its CUE export succeeds.
- [x] 2.2 Delete `.gitlab-ci.yml`, drop the `ci-projection` carrier class's GitLab path and wording in
      `.config/checks/architecture/policy.toml`, and remove the five `.gitlab-ci.yml` entries in
      `.config/ci/retained-steps.toml`. Done when `go run ./tools/ci project --check` and the architecture gate pass.
- [x] 2.3 Remove the GitLab job-environment mapping from `tools/ci/native_environment.go`, its dispatch in
      `tools/ci/main.go`, and the tests that read `.gitlab-ci.yml`. Done when `go test ./tools/ci/...` passes.

## 3. Product runtime

- [x] 3.1 Delete `internal/program/gitlab.go` and narrow `forgeSources()` in `source.go` to the embedded source; remove
      the GitLab branches in `update.go` and `preview.go`. Done when `go build ./...` passes and the source tests assert
      exactly one source.
- [x] 3.2 Refuse `AIGW_GITLAB_RELEASE_ORIGIN` or `AIGW_GITLAB_RELEASE_REPOSITORY` when set, in release construction and
      in `aigw self update`, naming the variable. Done when a test asserts the refusal for each variable and the error
      text names it.
- [x] 3.3 Delete the two-peer acceptance tests and the GitLab acceptance files; keep single-peer assertions for the
      embedded source and asset identity. Done when `go test ./internal/program/...` passes with no test naming a
      second source.

## 4. Release tooling

- [x] 4.1 Remove `upload-gitlab` and `publish-gitlab`, the GitLab transport and publication paths, and the GitLab
      branches in construction tooling; reduce peer derivation from remotes to the single declared peer. Done when
      `go test ./tools/release/...` passes and `go run ./tools/release` usage lists GitHub commands only.

## 5. Tool pins

- [x] 5.1 Remove `glab` from `.config/mise/config.toml`, `.config/mise/mise.lock` and the native tool lists in
      `pipeline.cue`. Done when no tracked non-history file installs or invokes `glab` — the changelog, archived
      changes and credential scrubbing keep their text — and `mise exec --locked -- true` resolves the remaining
      tools.

## 6. Specifications

- [x] 6.1 Write the delta specs: `release-distribution` (peer topology now names the declared peer set and its one
      member), `program-lifecycle` (the run-time GitLab source requirement and its scenarios), `ci-diagnostics` (one CI
      graph projected to the declared Forge, GitLab job scenarios retired), `supply-chain` and `product-quality` where
      they name the retired forge. Done when `openspec validate retire-gitlab-peer --strict` reports zero issues.

## 7. Documentation and decision

- [x] 7.1 Add `docs/decisions/dr-0014-one-forge.md` and update `AGENTS.md`, `README.md`, `CONTRIBUTING.md`,
      `docs/guides/forge-operations.md`, its two indexes and the governance pages that describe two peers or GitLab
      operations. Done when no tracked non-history document names GitLab as a current peer or gives a GitLab operation,
      and the guides' index links resolve.

## 8. Verification

- [x] 8.1 Run `mise exec --locked -- go test ./...`, `mise exec --locked -- golangci-lint run ./...` and
      `mise exec --locked -- go run ./tools/ci fast`. Done when all three exit zero. Green on `82b493335`: `fast`
      before queueing, the other two as the check's own `go-analysis` and `coverage` gates.
- [x] 8.2 Run `mise run check` at the branch head. Done when it exits zero with coverage above the floor. rc0 on
      `82b493335`; statement coverage 95.31% (22713/23831) against the 95.00% floor.
