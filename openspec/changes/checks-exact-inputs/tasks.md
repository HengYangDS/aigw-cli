## 1. Release age without a buffer

- [x] 1.1 Hold `minimumReleaseAgeBuffer` at zero at the root of Renovate's policy and make `tools/ci/release-age.mjs`
      refuse a policy whose buffer is missing or other than zero. Done when the Node tests of the reader, including a
      missing and a non-zero buffer, and the Go tests of `tools/ci release-age` pass.

## 2. Formatter inputs

- [x] 2.1 Pass the formatter of `tools/ci check-go` the current Go sources that the linter's packages come from, refuse
      a repository without them before either tool runs, and remove the formatter's `build/` exclusion. Done when the
      Go tests of `check-go` pass with the locked golangci-lint, an ignored file under `build/` is not named and an
      unignored file under a nested `build/` directory is formatted.
