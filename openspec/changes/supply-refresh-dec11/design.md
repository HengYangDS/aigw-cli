## Context

Sources read on 2026-12-11 between 07:29 and 07:45 CST (2026-12-10 23:29 to 23:45Z) at `dev da42ae85c`. The 24-hour
floor at 23:29Z admits a release published at or before 2026-12-09T23:29Z.

- Renovate 45.19.1's dry run with the repository policy, 07:29 (`build/evidence/supply-chain-20261211/`, local,
  label `sc1211b`): nine updates found, five held by the release age, and a lock-file maintenance branch.
- Publisher times (GitHub release `published_at`, GitLab `released_at`, npm `time`, Go proxy `.info`):
  golangci-lint v2.16.0 2026-12-09T12:45:05Z; glab v1.137.0 09:43:15Z and v1.138.0 20:32:55Z the same day;
  `golang.org/x/crypto` v0.61.0 16:39:07Z, `x/term` v0.49.0 15:59:10Z, `x/tools` v0.54.0 23:22:27Z and `x/text`
  v0.45.0 16:00:18Z; `@anthropic-ai/claude-code` 2.1.341 18:20:46Z (darwin-arm64 18:19:24Z, linux-x64 18:23:29Z);
  `js-yaml` 5.6.0 16:32:04Z; `tar` 8.1.6 15:46:23Z.
- npm dist-tags, 07:32: Claude Code `latest` is 2.1.341 and 2.1.345 carries only `next`; Codex `latest` is 0.176.0,
  published 2026-12-10T19:58:49Z.

## Goals / Non-Goals

**Goals:**

- Take every update the floor admits at the sweep onto `dev` of both peers.
- Make the claim "only the GitHub verification workflow carries the native-client pins" executable, so that a later
  Change cannot state it about a projection without a test reading that projection.

**Non-Goals:**

- A release of AIGW; the next release carries these pins.
- A change of a supply rule.
- The CI macOS guest's shared Homebrew Mise, which another owner upgrades (Decision 3).
- The supply of openai-responses-proxy, which its own session owns.

## Decisions

1. **The nine admitted updates move together.** None of them changes behavior that AIGW's code or configuration
   relies on, and they pass the same gates, so separate lanes would only repeat the proof:
   - golangci-lint v2.16.0 adds no linter and changes no default; the configuration enables only named linters
     (`default = "none"`). Four enabled linters move (exhaustive, gosec, predeclared, govet's modernize); gosec fixes
     false results of G402, G403, G404 and G602, which the configuration includes. The lint gate decides.
   - glab v1.137.0 and v1.138.0 change no subcommand that AIGW calls (`release download`, `release list`, `api`,
     `packages download`). v1.138.0 may print a once-a-day notice on standard error when it detects a coding agent;
     AIGW reads glab's standard error only on failure.
   - `x/crypto` and `x/term` each carry one commit that moves their own `golang.org/x` requirements; `x/tools` moves
     gopls and analysis code, and AIGW imports only its `cover` package, whose one change removes an import comment.
     `go mod tidy` raises the indirect `x/text` to v0.45.0, which `x/crypto` requires.
   - `js-yaml` 5.6.0 changes how strings are dumped; the repository's one importer, `tools/ci/markdown/lint.mjs`,
     only loads YAML.
   - `tar` 8.1.6 fixes the publisher's low-severity advisory GHSA-2h56-6pjq-xv8m (header checksum parsing, vulnerable
     `<= 8.1.5`). The advisory is not yet in GitHub's global database or OSV, so the dependency audit would not have
     reported it. The override already places `tar` outside its parent's range (`skills@1.9.0` declares `^7.5.22`,
     and every published `skills` release up to 1.10.1 declares the same), so the override stays and only its value
     moves.
   - Claude Code 2.1.338 was never published; 2.1.339 to 2.1.341 add settings and fix client behavior, and no entry
     names a key AIGW writes (`apiKeyHelper`, `modelOverrides`, `env.ANTHROPIC_*`) or a flag the verification uses.
2. **Held, each with its reason.**
   - The Renovate image: its registry publishes no time, so the calculation holds every newer image.
   - gh 2.107.0, GoReleaser v2.20.6, uv 0.13.14 and Codex 0.176.0 were under the floor at the sweep. OSV answered no
     vulnerability for the current releases, so none qualifies as a security fix to take sooner.
   - `tar` 8.1.7 was under the floor at the sweep and changes only its README, a test dependency and package
     metadata.
3. **The Mise image 2026.12.6 waits for the CI macOS guest.** `miseVersion` derives from the image tag and also names
   the release that each GitLab macOS job verifies on the guest's shared Homebrew Mise, together with that
   executable's SHA-256. On 2026-12-11 at 07:30 the guest's `/opt/homebrew/bin/mise` was 2026.12.5 with the pinned
   digest `639553db…`. Moving the image now would fail every GitLab macOS job until another owner upgrades the guest,
   and that upgrade would fail them until this pin moves; the move belongs to a Change made when the guest reads
   2026.12.6, with its new digest read from the guest.
4. **A test names the carrier of the client pins.** `TestNativeClientPinsLandOnlyInGitHubSupply` counts each pin flag
   in every rendered projection: the GitHub verification workflow names each declared pin once per host that
   supplies it, and the GitLab pipeline and the release workflow name none. GitLab's native jobs read their clients
   from the job's environment, so a client refresh leaves `.gitlab-ci.yml` byte-identical.
5. **No changelog entry.** The released program embeds none of the moved tools, and the Go module changes reach no
   call that AIGW's product code makes.

## Risks / Trade-offs

- **Claude Code's real-client check fails on the haiku alias through the operator's provider, with 2.1.337 and with
  2.1.341 alike.** On 2026-12-11 at 07:35 `aigw check claude --depth client` passed the main model and failed the
  auxiliary one with HTTP 400 from the provider's Bedrock route ("Malformed input request"); the same request with an
  official 2.1.337 binary failed the same way, and a direct `--depth model` request to the same model passed. The
  failure therefore does not come from this refresh; it is the provider's handling of Claude Code's request for that
  model, outside this Change.
- gosec's corrected rules may report or stop reporting lines; the lint gate in `mise run check` decides, and a
  `//nolint` that no longer applies is reported by `nolintlint`. The first run found two: v2.16.0's corrected G602
  reads `arguments[0]` and `arguments[1:]` after a length test that guarded them. gosec's corrected rule does not
  follow the guard either when it stands in its own statement, so `runNativeClients` now refuses fewer than two
  arguments before it reads either one. A command line with no argument at all still gets the usage text, and the
  parser's own tests cover the refusals.

## Migration Plan

1. golangci-lint and glab re-lock in `.config/mise/mise.lock`; every lane and job installs them through
   `mise install --locked`.
2. The Go modules move in `go.mod` and `go.sum`, and the npm tools in `package.json` and `package-lock.json`; no
   consumer action.
3. The GitHub verification workflow names Claude Code 2.1.341 for the next manual real-client journey.
4. The next AIGW release carries the pins; no host, runner or installed program changes before it.
