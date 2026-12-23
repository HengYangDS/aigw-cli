# Design: Move the ETHOS Pin to 0.2.0

## Context

At 2026-12-23 16:22 CST the GitHub tag `v0.2.0` exists (annotated tag `6273f463`, peeling to `4521849e`),
the installed 0.2.0 runtime is `2e61104bf81e7deb` (product version 0.2.0, OpenSpec 2.3.0), and the
repository's `.config/mise/config.toml` still pins `0.2.0-beta.18` with the beta lock.

## Goals / Non-Goals

**Goals:** lock ETHOS 0.2.0 for the three declared platforms; move the repository runtime hook to the
installed 0.2.0 runtime; name 0.2.0 in the unreleased record.

**Non-Goals:** changing any product code, gate, specification or declared command; repairing anything the
0.2.0 paradigm scan reports.

## Decisions

1. **Pin and lock move together.** `mise lock` re-resolves `github:HengYangDS/ethos@0.2.0` for
   linux-arm64, linux-x64 and macos-arm64 with `github-attestations` provenance; the checksums equal
   the digests that GitHub publishes for the three `v0.2.0` release assets.
2. **The runtime moves to 0.2.0 explicitly on this host.** A plain `ethos hook install` follows the accepted
   branch's pin, still 0.2.0-beta.18 until this Change lands, so `ethos hook install --runtime <0.2.0 runtime>
--reason <text>` selects the installed 0.2.0 runtime for this host's repository family. The selection lives in
   the Git common directory; another clone selects its own runtime.
3. **No `[screen]` declaration.** The beta.18 scan reported no `screen-output` or `structured-logging` gap
   for this repository, and the 0.2.0 scan reports none either (its 42 findings are report-only: 24
   positive-contract, 15 decision-record-form, 2 release-age, 1 pipeline-proof, as under beta.18); `.ethos/profile.toml` keeps no `[screen]`
   modules.
4. **The beta.18 record becomes the 0.2.0 record.** The `[Unreleased]` bullet that named the beta.18 pin is
   updated to name 0.2.0, since no release has been cut from the Unreleased section.

## Risks / Trade-offs

- The lock is verified by Mise's provenance check and against the release asset digests; a fresh hosted CI run of the locked install will confirm it on Linux and macOS after publication.
- Rollback is reverting the pin and selecting the 0.2.0-beta.18 runtime (`dcb52b870d680f9a`) with
  `ethos hook install --runtime`. The 0.2.0 release notes list a receipted rollback from a declared pin as not
  qualified, and this Change did not exercise one.

## Verification

The lane runs `mise run check` and `go test ./...` on the head before the archive, and
`ethos prove --full --execute` on the archive head; their results stay with the lane's evidence and the ETHOS
attestation, not in `tasks.md`.
