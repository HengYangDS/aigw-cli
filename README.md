# AIGW CLI

| GitLab metadata | Value |
| --- | --- |
| **Project Name** | `AIGW CLI` |
| **Stable repository Path** | `aigw-cli` |

AIGW CLI is a local-first, cross-platform control plane for AI provider
accounts, credentials, runtime profiles, client routes, and Claude/Codex
projections. It does not run a gateway, listen on a port, relay API traffic, or
own Codex conversation state. It is distributed under the [MIT](LICENSE)
License.

## Choose a path

| If you want to… | Start with | Then |
| --- | --- | --- |
| Connect AIGW for the first time | `aigw setup` | `aigw check` |
| Change the active service | `aigw use <profile>` | `aigw check` |
| Understand the current state | `aigw status` | Follow its single **Next** command |
| Repair local client integration | `aigw doctor` | Run its recommended action |
| Work from a reviewed team manifest | `aigw config import team-profiles.toml` | `aigw check` |

The CLI follows the same pattern throughout: show the current state, state one
safe next action, and keep detail behind explicit diagnostic commands.

## What it manages

- **Accounts**: one provider boundary, verified endpoint(s), and one operating-
  system secret slot.
- **Profiles**: an admitted `account + client + model` daily choice.
- **Routes**: default, Claude, and Codex selections.
- **Adapters**: narrow local projections for Claude and Codex.

Codex Desktop owns conversation transcripts and per-conversation model choice.
AIGW owns only its marked provider projection and native credential binding.
Codex DMX Proxy owns Responses replay compatibility and its own listener.

## Install

AIGW has three checksum-first distribution paths:

1. **GitLab release** — an independent organization forge plane.
2. **GitHub release** — an independent peer forge plane.
3. **Verified local candidate** — a complete extracted artifact directory for
   offline installation and acceptance testing.

The source code, documentation, and distributed release files are available
under the permissive [MIT License](LICENSE). Third-party dependencies retain
their own licenses, as identified by the release SPDX SBOM.

GitLab and GitHub are independent, complete forge planes. They publish the same
versioned release matrix and use the same release filenames, checksums, and SBOM
content. Their commit histories, signed tags, and provider identities remain
separate provenance records. A released binary uses GitLab as its primary update
source and GitHub only when the complete GitLab attempt fails through a bounded
transport or provider-5xx availability path. Integrity, authentication, metadata,
version, and redirect failures remain terminal; AIGW never mixes files across
forges or quietly bypasses a bad primary release.

A formal release is the exact 15-artifact matrix: platform packages,
`checksums.txt`, and an SPDX SBOM. Verify the archive you will install against
`checksums.txt`. A verified local candidate is an extracted complete artifact
directory with the same release files retained together. A source checkout, an
arbitrary binary, and a Git tag alone are not release artifacts.

| Platform | Native package | Portable package |
| --- | --- | --- |
| macOS | `aigw_<version>_darwin_universal.pkg` | `aigw_<version>_darwin_{amd64,arm64}.tar.gz` |
| Linux | `aigw_<version>_linux_{amd64,arm64}.{deb,rpm}` | `aigw_<version>_linux_{amd64,arm64}.tar.gz` |
| Windows | `aigw_<version>_windows_{amd64,arm64}.msi` | `aigw_<version>_windows_{amd64,arm64}.zip` |

From an extracted portable archive:

```bash
sh install.sh
```

```powershell
.\install.ps1
```

Portable installers copy only the bundled executable. They do not access the
network, retrieve a release, or read release credentials. They install under
the current user and retain one immediate predecessor for offline program
rollback. Native packages own only their package-managed files.

## Quick start

Interactive setup creates the first account, profile, and route without
assuming a provider, endpoint, model, or token:

```bash
aigw setup
```

For a reviewed, token-free team manifest:

```bash
aigw config import team-profiles.toml
aigw rotate team-gateway
aigw use gpt-5.6-terra --for codex
aigw use claude-fable-5 --for claude
aigw check
```

Import is non-destructive by default. A same-named account or profile must
match exactly or the import stops before any mutation. An explicit reviewed
replacement changes public metadata only; it never reads, writes, or deletes a
stored token:

```bash
aigw config import team-profiles.toml --replace-account team-gateway
aigw config import team-profiles.toml --replace-profile gpt-5.6-terra
```

## Daily operations

```bash
aigw                         # current routes and readiness
aigw use [profile]           # choose a profile
aigw route list              # inspect route overrides
aigw rotate [account]        # replace one account token
aigw catalog [--all|--json]  # inspect an account model inventory
aigw check                   # configuration and endpoint health
aigw sync --dry-run --json   # inspect all Codex projection actions
aigw sync                    # atomically reconcile marked projections
aigw verify --for all        # opt-in minimal real model requests
aigw rollback                # restore the latest verified configuration
aigw update                  # update the installed program
aigw update --rollback       # offline portable-program rollback only
```

`aigw test` is a bounded connectivity and authentication check. `aigw verify`
makes a minimal real request and consumes provider quota only when explicitly
run. `aigw rollback` restores AIGW-managed configuration; it never restarts a
client. `aigw update --rollback` swaps only the portable executable and its one
local predecessor; native-package rollback belongs to the platform package
manager.

## Client boundaries

Claude uses an AIGW-owned shim in AIGW's private data directory. Its account
token becomes `ANTHROPIC_AUTH_TOKEN` only in the Claude process it launches.
Codex receives only AIGW-marked top-level `model`, `model_provider`, and a
provider projection. `aigw sync` performs an all-target transaction and does
not start, stop, restart, reload, or alter a Codex conversation.

For a drifted target, inspect the plan first:

```bash
aigw sync --dry-run --json
aigw sync
```

## Update sources

A released binary may embed independent GitLab primary and GitHub fallback
tuples. A source build has no implicit vendor endpoint. For an intentional remote
test, configure complete tuples; never combine individual fields:

```bash
export AIGW_RELEASE_PRIMARY_PROVIDER=gitlab
export AIGW_RELEASE_PRIMARY_ORIGIN=https://gitlab.example.com
export AIGW_RELEASE_PRIMARY_REPOSITORY=98ce67a65a9edc609b946009500cc5e5.ef5bf2e13374932985cc9481a50fc4de.private-peer.invalid
export AIGW_RELEASE_MIRROR_PROVIDER=github
export AIGW_RELEASE_MIRROR_ORIGIN=https://github.com
export AIGW_RELEASE_MIRROR_REPOSITORY=owner/aigw-cli
```

A verified local candidate is deliberately separate from a release source: it is
one reviewed archive plus its checksum manifest, not a tag or published release.
It never opens a network connection:

```bash
aigw update --candidate /secure-transfer/aigw_0.1.0-candidate.1_darwin_arm64.tar.gz \
  --checksums /secure-transfer/checksums.txt
```

AIGW prefers authenticated `glab` for GitLab. If `glab` is unavailable, an
explicit `GITLAB_TOKEN` may be used for an HTTPS GitLab API path. GitHub uses an
optional ephemeral `AIGW_GITHUB_TOKEN`, `GITHUB_TOKEN`, or `GH_TOKEN` for
private releases, in that precedence order. No token is stored by the updater,
passed on a command line, or forwarded across hosts. Every downloaded artifact
is checksum-verified before replacement.

## Product boundaries

AIGW is a control plane, not a proxy or gateway. It does not own or modify
Codex JSONL, SQLite, archived conversations, model metadata, or a DMX Proxy
process. A future organizational gateway is simply a verified HTTPS account
endpoint from AIGW's perspective.

## Documentation and contribution

Start with [Concepts](docs/concepts.md) for the product model, then use the
narrow document that matches the task:

| Need | Document |
| --- | --- |
| Secure endpoints, tokens, and local boundaries | [Security model](docs/security.md) |
| Client adapter decisions | [Adapter admission](docs/adapter-admission.md) |
| Team adoption and configuration import | [Team rollout](docs/team-rollout.md) |
| Release evidence and publication limits | [Release evidence](docs/release-readiness.md) |
| GitLab/GitHub operation and provenance | [Forge operations](docs/operations/forge-operations.md) |
| Contribution and repository policy | [Contribution guide](CONTRIBUTING.md) |
| Full document map | [Documentation root](docs/README.md) |
| License terms | [MIT License](LICENSE) |

## License

AIGW CLI is licensed under the [MIT License](LICENSE). The license applies to
this repository's source and documentation; release SBOMs identify third-party
dependency provenance separately.

## Verify a source checkout

```bash
go test -race ./...
go vet ./...
test -z "$(gofmt -l cmd internal tools)"
sh scripts/check-governance.sh
python3 scripts/check-markdown-presentation.py
sh scripts/test-changelog.sh
AIGW_REQUIRE_FULL_MATRIX=1 sh scripts/package.sh 0.1.0-rc.1 dist
sh scripts/test-release-package-layout.sh dist 0.1.0-rc.1
```

A source tag is not proof of published assets, native-platform acceptance, or
GA signing. The evidence boundaries are defined in
[release-readiness.md](docs/release-readiness.md).
