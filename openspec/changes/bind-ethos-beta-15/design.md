## Context

| Fact             | Value                                                              | Read                                                       |
| ---------------- | ------------------------------------------------------------------ | ---------------------------------------------------------- |
| Release          | `v0.2.0-beta.15`, prerelease, published 2026-12-13T02:51:56Z       | `gh release view`, 2026-12-13T21:17Z                       |
| Selected runtime | `fda39382a918af5f`, `ethos 0.2.0-beta.15 (0.2.0b15; 9eab17bf2367)` | `ethos/runtime/CURRENT` and `--version`, 2026-12-13T21:10Z |
| Rollback         | `c9abff8d29927f71` (0.2.0-beta.14)                                 | `ethos/runtime/ROLLBACK`, same read                        |
| Declared now     | `[tools."http:ethos"]` at 0.2.0-beta.14                            | `.config/mise/config.toml:84-90` on `dev` `601a8d94a`      |
| Paradigm report  | the pin and 36 page departures planned, no `report_only`           | `ethos lane repair-paradigm --pin --json` in the lane      |

The runtime selection moved first, with no tracked change: beta.15's own
readiness proof of `dev` reported only `full_proof_requires_execute`, and its
`hook install` then selected beta.15 and kept beta.14 as the rollback. This
Change brings the tracked declaration to the same release.

## Goals / Non-Goals

**Goals:** The declaration, the lock and the selected runtime name one release,
in the form beta.15 reads, as the product's own writer plans it; every tracked
reader of the tool key follows it.

**Non-Goals:** No change to the product, to the declared release age or to its
gate. No edit to the draft Change `history-rebuild`. No page repair that
ETHOS's own admission refuses (D2).

## Decisions

**D1 — The pin form follows the release, and gives up one property of
`http:`.** `bind-ethos-beta-14` chose `http:ethos` because it reads the release
tarballs over HTTPS with checksums in the configuration and needs no GitHub API
token. beta.15 reads that table as legacy: `follow_accepted_pin` returns
`runtime_pin_absent` for any form but `github:`, so the selection would never
follow this repository's pin, and the paradigm repair reports the table as a
gap and moves it. The `github:` form keeps the checksums in the lock. It does
not keep "no token needed": with `use_versions_host = false`, a fresh install
that re-verifies provenance calls the GitHub API (D3). This Change gives that
property up on purpose; D3 says where a token exists and where the lock is
trusted instead. openai-responses-proxy has used this form since 0.2.0-beta.12
on both peers.

**D2 — The pin has one writer; the page repairs wait for it.** `ethos lane
repair-paradigm --pin --apply` refused to write in this lane with
`product_reference_not_admitted_at_baseline:executable:aigw`. Its plan has two
parts: the pin in `.config/mise/config.toml`, and the front matter of 36 pages
under `docs/` (32 lose the retired `canonical_for` relation, four research pages
take `state: canonical` for the departing `active`). Each part was sent to
`ethos lane prewrite --patch` alone: the pin part is admitted, and the page part
is refused with the same gap, because the pages name commands such as
`aigw check` and no declaration at the baseline owns the executable `aigw`.
beta.15 owns an executable through a Python or Node manifest, a declared Mise
or Pixi tool, a Cyclopts command, a declared gate or profile, a
`system/surfaces.toml` `[runtime] executables` entry, a tool-supply policy, or
a CI runner declaration; this repository has none that names `aigw`. Whether
`system/surfaces.toml` is the supported way for a Go product to own its binary
is ETHOS's to say. This repository's maintainer sent the refusal and its
evidence to ETHOS's maintainers; no issue records it yet, and the same
maintainer reads their answer before the next pin move.

This Change therefore carries the pin alone. The configuration takes the
byte-for-byte diff of the writer's plan, which the patch admission admitted,
and the lock is the output of the plan's follow-up, `mise --cd <repo> lock`
(D3). The page repairs
are not hand-applied, because that would write past the product's own refusal.
This Change edits one of the 36 pages, `docs/governance/dependency-maintenance.md`,
under path admission only, and not its front matter.

The departures do not block under beta.15: the paradigm report for this lane is
`pass` with no required gap and 36 reported ones (32
`repository_paradigm_document_relation_departed`, 4
`repository_paradigm_document_state_departed`). beta.15's paradigm declares that
a reported obligation leaves the reported list in a later release, so these
pages will block status once it does. Until ETHOS's admission owns `aigw`, every
pin move here needs the same split by hand. The repairs are due before this
repository's next ETHOS pin move; that move's Change reads ETHOS's answer first.

**D3 — Provenance at install: verified where a token exists, trusted from the
lock on GitLab.** The writer adds `locked_verify_provenance = true`; ETHOS's bare
entry carries the setting, and its pin check compares it. Mise then re-verifies,
when it installs a tool that is not yet installed, the provenance its lock entry
records, for every tool and not only ETHOS: 24 platform entries record
`github-attestations` (eight tools) and three record SLSA provenance
(osv-scanner). With `use_versions_host = false`, an attestation lookup goes to
`api.github.com`, and `provenance_api_failures_fatal` defaults to true, so a
failed or rate-limited lookup fails the install.

GitHub jobs install through `jdx/mise-action`, which passes the workflow's token
as `MISE_GITHUB_TOKEN`, so their lookups are authenticated. A developer's
`mise install --locked`, and the `mise --cd <repo> install --locked` that ETHOS
names when the pinned release is not installed, use the GitHub token that Mise
resolves from its documented sources and are anonymous without one. GitLab jobs
carry no GitHub token; ten job definitions run `mise install --locked`, each
enabling up to seven tools whose GitHub attestation the lock records, against
an anonymous limit of 60 requests an hour that this host's guests share. GitLab
jobs therefore set `MISE_LOCKED_VERIFY_PROVENANCE`
to `false` in `.config/ci/pipeline.cue`: they trust the provenance that
`mise lock` verified when it wrote the entry, which is how every job installed
before this Change. The same keeps `AIGW_TOOL_SOURCE=peer` as it was, since its
URL replacements send `api.github.com` to a mirror that publishes no
attestation answers.

Under the setting, a relock over an existing lock also marks 24 platform
entries, of eight of the tools that record no provenance, with
`checksum_source = "mise-versions"`. Mise's lock reference defines the mark as a
checksum taken from mise-versions without a download, but Mise writes it here
with `use_versions_host = false` and no request to that host; a lock written
from empty carries none (jdx/mise discussion 16720). The checksums do not
change. Mise compares a marked checksum after every download and does not reuse
a kept download for it, so those tools download again when they install. The
lock carries the marks because `mise run dependencies:resolve` relocks twice
and fails on any change, and the writer's follow-up writes the same lock.

**D4 — ETHOS's own releases skip the release age, and only ETHOS moves its
pin.** The owner decided on 2026-11-28 that ETHOS-governed repositories do not
hold ETHOS's own releases for the 24-hour age. This pin is younger than 24
hours, so the policy page names the exception beside the security fix. Mise
applies no age to an exact locked pin. Renovate's Mise manager reads `github:`
tools and not `http:` ones, so the new key would make Renovate a second writer
of the pin; a package rule disables Renovate for `github:HengYangDS/ethos`, as
openai-responses-proxy's does, and ETHOS's own writer stays the one writer. The
rule names no release age, so the release-age gate admits it.

**D5 — The repository keeps no check of pin against selection.** The scenario
"The declaration and the selected runtime disagree" said the repository's
checks fail and name both releases, but no check in `tools/ci` reads
`ethos/runtime/CURRENT` (`git grep` finds none), and a CI clone has none to
read. The selection lives in the Git common-dir, and beta.15 moves it itself.
The restated scenario separates the two directions, as beta.15's
`follow_accepted_pin` does, and both hold only while no lane's receipt holds
the selection: a receipt that names the selected runtime keeps it in either
direction (`runtime_selection_open`) until its lane's branch is gone or the pin
moves. A selection newer than the pin is kept and reported as
`runtime_pin_behind_current`, whose next action records such a receipt; only
the repository can move the pin, through ETHOS's writer run from the selected
runtime, which moves a pin up only (`runtime_pin_ahead` otherwise). A selection
older than the pin is ETHOS's own move: it selects the pinned release once that
release is installed and its lock entry binds it, and otherwise names
`mise install --locked` (`runtime_pin_not_installed`) or a repair
(`runtime_pin_unattested`). This repository repeats none of these states.

## Verification

- `mise exec -- ethos --version` in the lane reads `0.2.0-beta.15`, and the
  configuration's diff equals the writer's planned pin diff byte for byte.
- Each ETHOS lock checksum equals the GitHub asset digest that
  `gh release view` reports. The lock equals what `mise lock` writes from
  `dev`'s lock under this configuration, and `mise lock --platform` leaves it
  unchanged for each lockfile platform.
- `go run ./tools/ci project --check` and `mise run dependencies:check` pass,
  and `mise run check` passes on the lane head.
- The proposal's hosted runs pass on GitHub and GitLab.

## Risks / Trade-offs

- **GitHub jobs make more API calls (D3).** They are authenticated; the hosted
  run exercises the path before landing.
- **A developer's first locked install without a token is anonymous (D3).** A
  failed lookup fails that install; a token, or
  `MISE_LOCKED_VERIFY_PROVENANCE=false` to trust the lock, avoids it.
- **GitLab jobs do not re-verify provenance (D3).** They keep the trust they
  had before this Change; the lock's provenance was verified when it was
  written.
- **GitLab runs no proposal pipeline for this head.** The macOS guest's
  shared Homebrew Mise moved to 2026.12.7 on 2026-12-13, and each macOS job
  admits 2026.12.5 by version and digest, so it would fail before any locked
  tool runs; the host's admission rules queue no guest pipeline that is known
  to refuse its state. Change `mise-2026-12-7` moves that admission and lands
  after this one, because a lane on `dev` fails its local check while `dev`
  pins beta.14 and the Git common-dir selects beta.15. Its proposal pipeline,
  on a `dev` that carries this Change, is GitLab's first run of it.
- **The 36 page departures become blocking in a later ETHOS release (D2).**
  They are due before the next pin move.
- **The pin is younger than the release age (D4).** The full proof and the local
  check run on this head before it lands; beta.15's own release notes list its
  removals, of which this repository reads none.
