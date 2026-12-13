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
gate. No Renovate rule for ETHOS. No edit to the draft Change `history-rebuild`.
No page repair that ETHOS's own admission refuses (D2).

## Decisions

**D1 — The pin form follows the release, which reverses the beta.14 choice.**
`bind-ethos-beta-14` chose `http:ethos` because it reads the release tarballs
over HTTPS with checksums in the configuration and needs no GitHub API token.
beta.15 reads that table as legacy: `follow_accepted_pin` returns
`runtime_pin_absent` for any form but `github:`, so the selection would never
follow this repository's pin, and the paradigm repair reports the table as a
gap and moves it. The `github:` form puts the checksums and the attestation in
the lock rather than the configuration, so the reason given for `http:` no
longer separates the two forms. openai-responses-proxy has used this form since
0.2.0-beta.12 on both peers.

**D2 — The pin has one writer; the page repairs wait for it.** `ethos lane
repair-paradigm --pin --apply` refused to write in this lane with
`product_reference_not_admitted_at_baseline:executable:aigw`. Its plan has two
parts: the pin in `.config/mise/config.toml`, and the front matter of 36 pages
under `docs/` (32 lose the retired `canonical_for` relation, four research pages
take `state: canonical` for the departing `active`). Each part was sent to
`ethos lane prewrite --patch` alone: the pin part is admitted, and the page part
is refused with the same gap. beta.15 owns an executable only through a Python,
Node, Mise or Pixi declaration, so the product's own Go executable, which these
pages name as `aigw check` and the like, is not owned at any baseline; the
refusal is ETHOS's, not this repository's. This Change therefore carries the
pin alone, applied as the byte-for-byte diff of the writer's plan that the patch
admission admitted, and `mise lock github:HengYangDS/ethos` locks only that
tool. The page repairs are not hand-applied, because that would write past the
product's own refusal; the defect goes to ETHOS's maintainers, and the repairs
follow the release that owns the Go executable. The departures do not block
meanwhile: beta.15's `ethos status` in this lane reports the paradigm as `pass`,
with no required or reported gap.

**D3 — Provenance is verified at every locked install.** The writer adds
`locked_verify_provenance = true`, which ETHOS's pin reader takes as part of the
bare pin. Mise then re-verifies, at each `mise install --locked`, the
provenance that every lock entry records, not only ETHOS's; a tool already
installed is not checked again. This can need network access and GitHub API
calls. Under the setting a full `mise lock` would also add
`checksum_source = "mise-versions"` to 24 entries of other tools; this Change
locks only ETHOS and leaves them as they are. The hosted runs of the proposal on both peers are the evidence that the
jobs still install (task 2.3); a failure there is answered in this design
before the Change lands, not by turning the setting off.

**D4 — ETHOS's own releases skip the release age.** The owner decided on
2026-11-28 that ETHOS-governed repositories do not hold ETHOS's own releases for
the 24-hour age. This pin is younger than 24 hours, and the policy page said
that only a security fix skips the age, so the page now names this exception
too. Mise applies no age to an exact locked pin, so no setting changes; Renovate
still applies the age to the proposals it opens, which only delays its own
proposal. The tracked exemption belongs to ETHOS's release-age reader, which a
later release ships.

**D5 — ETHOS owns the agreement of pin and selection.** The scenario "The
declaration and the selected runtime disagree" said the repository's checks fail
and name both releases, but no check in `tools/ci` reads
`ethos/runtime/CURRENT` (`git grep` finds none): the claim was never enforced.
beta.15 now owns that agreement. Its hook transition selects the accepted pin's
installed release when it is newer than the selection, keeps the selection and
names the state otherwise (`runtime_pin_behind_current`, `runtime_pin_unattested`,
`runtime_pin_not_installed`), and refuses a lane's departure from the pin
without a recorded reason. The scenario keeps its name and now names that
owner; a second check here would repeat ETHOS's rule, and a CI clone has no
`CURRENT` to read.

## Verification

- `mise exec -- ethos --version` in the lane reads `0.2.0-beta.15`, and the
  configuration's diff equals the writer's planned pin diff byte for byte.
- Each lock checksum equals the GitHub asset digest that `gh release view`
  reports, and the lock diff touches only ETHOS's entries.
- `go run ./tools/ci project --check` passes, and `mise run check` passes on the
  lane head.
- The proposal's hosted runs pass on GitHub and GitLab.

## Risks / Trade-offs

- **Every locked install makes more network calls (D3).** Mitigation: the
  hosted runs exercise the install path on both peers before landing.
- **The pin is younger than the release age (D4).** The full proof and the local
  check run on this head before it lands; beta.15's own release notes list its
  removals, of which this repository reads none.
