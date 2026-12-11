## 1. Pins

- [ ] 1.1 Move golangci-lint to 2.16.0 and glab to 1.138.0 in `.config/mise/config.toml` and re-lock both for the three declared platforms. Done when `mise install --locked` installs both in the lane, `golangci-lint version` prints 2.16.0 and `glab --version` prints 1.138.0, and each lock checksum equals the publisher's checksum list.
- [ ] 1.2 Move `golang.org/x/crypto` to v0.61.0, `golang.org/x/term` to v0.49.0 and `golang.org/x/tools` to v0.54.0 with `go get` and `go mod tidy`. Done when `go mod tidy -diff` prints nothing and `go.mod` names the three versions.
- [ ] 1.3 Move `js-yaml` to 5.6.0 and the `tar` override to 8.1.6 in `package.json`, re-lock `package-lock.json` under the npm release age, and read which transitive entries a lock refresh can move inside their parents' ranges. Done when `npm ci` installs from the lock, `npm ls js-yaml tar` names 5.6.0 and 8.1.6, `npm audit` reports 0 vulnerabilities, and `npm outdated --all --json` shows no entry whose `wanted` differs from `current`.
- [ ] 1.4 Move `nativeClients.claude` to 2.1.341 in the CUE authority and regenerate the projections. Done when `tools/ci project --check` reports no drift and `git diff --stat` lists `.github/workflows/verify.yml` and neither `.gitlab-ci.yml` nor `release.yml`.
- [ ] 1.5 Split the length test of `runNativeClients` in `tools/ci/native_clients.go` so that golangci-lint 2.16.0's G602 is satisfied without a suppression. Done when `go test ./tools/ci/ -run NativeClients` passes and the lint gate is clean.

## 2. Projection test

- [ ] 2.1 Add `TestNativeClientPinsLandOnlyInGitHubSupply` to `tools/ci/projection/native_clients_test.go`. Done when it passes on the lane, and fails when the Claude pin is written into the GitLab projection by hand (the failure is read, then the projection regenerated).

## 3. Verification

- [ ] 3.1 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass and statement coverage is at or above the policy's floor.
