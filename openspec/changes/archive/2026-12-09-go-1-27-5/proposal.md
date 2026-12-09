## Why

AIGW is built with Go 1.27.4: `.config/mise/config.toml` and `go.mod` both
declare it. On 2026-12-08 the Go project released 1.27.5, whose release note
says it "includes security fixes to the `encoding/json`,
`encoding/json/v2`, `mime`, `mime/multipart`, and `net/http` packages" (read
at go.dev/doc/devel/release on 2026-12-09). Released programs embed the
standard library, and the accepted requirement `A security advisory names the
toolchain in released programs` asks the Mise declaration, the `go.mod`
directive and the standard-library scan override to advance together to the
first fixed stable toolchain.

The release is younger than the repository's 24-hour age: its commit is dated
2026-12-08T16:43:44Z and the age ends 2026-12-09T16:43:44Z (read from the
tag's commit on 2026-12-09). The accepted scenario `A security fix is younger
than the declared age` admits taking it sooner only if the change says so;
this Change says so, on the Go project's own release note.

The Go vulnerability database indexes no entry for the standard library at
either version yet: `api.osv.dev` answers `{}` for stdlib 1.27.4 and 1.27.5
(queried 2026-12-09). So the repository's OSV scan reports no vulnerable
standard library before or after this advance; the evidence that 1.27.5 fixes
security defects is the publisher's release note, not a scanned advisory ID.
The Change states this rather than cite an identifier no source yet serves.

## What Changes

- `.config/mise/config.toml` declares `go = "1.27.5"`, and
  `.config/mise/mise.lock` re-locks that release for linux-arm64, linux-amd64
  and darwin-arm64 with the checksums its publisher serves.
- `go.mod` declares `go 1.27.5`.
- The stdlib license override in `.config/checks/dependencies/policy.toml`
  names 1.27.5 and its distribution, as its own comment requires when the
  selected package version changes.
- `CHANGELOG.md` records the toolchain and the packages its release note names
  as security-fixed.

No product behavior changes. The comment at `tools/coverage/streams_test.go`
records what Go 1.27.4's `go test -json` wrote on 2026-11-20; it is a dated
measurement and stays as it is.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None. `skip_specs` is set: the behavior is already stated by `supply-chain`'s
  requirements `A security advisory names the toolchain in released programs`
  and `A security fix is younger than the declared age`, and this Change only
  takes the release those scenarios describe.

## Impact

Four declaration files and the changelog. Each Work Lane rebuilds its own
environment through `mise install --locked`; no host, runner or CI projection
carries a separate Go version, because every job installs the locked toolchain.
The next AIGW release is built with 1.27.5.
