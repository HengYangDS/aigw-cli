## Context

One Go release serves four declarations: the Mise pin that installs the
toolchain (`go = "1.27.4"` in `.config/mise/config.toml`, with its lock), the
`go` directive in `go.mod`, the stdlib license override in
`.config/checks/dependencies/policy.toml`, and the changelog line that tells a
reader which toolchain built a release. The accepted scenario
`A security advisory names the toolchain in released programs` says they move
together; nothing in the repository derives one from another at build time.

The release under consideration is go1.27.5. Its release note names security
fixes to `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart` and
`net/http`, packages the built program imports. Its tag's commit is dated
2026-12-08T16:43:44Z; the 24-hour age this repository declares ends at
2026-12-09T16:43:44Z.

## Goals / Non-Goals

**Goals:**

- Every build AIGW produces from this tree runs Go 1.27.5, and each declaration
  that names a toolchain version names 1.27.5.

**Non-Goals:**

- Raising or lowering the 24-hour release age, or changing Renovate's security
  rule.
- Refreshing any other dependency; other candidates have their own admission.
- Rewriting dated measurements that mention 1.27.4.

## Decisions

### All four declarations advance in one commit

`go.mod`'s `go` directive is what the language and toolchain floors are read
from; the Mise pin is what installs the executable the checks run; the policy
override names the version whose LICENSE the scan reports as unknown; the
changelog names what built the artifact. A commit that moved some and not
others would leave one of them describing a toolchain the tree does not use,
which is exactly the divergence the accepted scenario forbids. The three files
are edited together and the check runs on that head.

### Taken inside the release age, because it is a security release

The age exists to let a bad release be withdrawn before this repository takes
it. A security fix has the opposite cost: every day inside the age is a day
released programs embed the defect. The specification admits this and asks the
Change to say so; this design says so, and the proposal records the release
time it was measured against. The release is 16 hours 40 minutes old at the
moment of writing (tag commit 2026-12-08T16:43:44Z, read 2026-12-09T09:24Z).

### The evidence is the publisher's release note, not an advisory ID

The accepted scenario's trigger names an advisory that places the locked
standard library in a vulnerable range. OSV's database serves no such entry
for this ecosystem at either version: a query for `stdlib` ecosystem `Go`
version 1.27.4 and version 1.27.5 each answered `{}` on 2026-12-09. The Go
project's release note is the publisher's own statement that 1.27.5 contains
security fixes to named packages; that is the record this Change rests on, and
it cites no GO or CVE identifier because the release note names none. When the
database indexes the advisory, the next scan reports it against 1.27.4 and not
against the new tree, without any further change here.

### The dated comment stays

`tools/coverage/streams_test.go` says its streams are what "Go 1.27.4's
`go test -json` wrote on 2026-11-20". That is a measurement with its date and
its toolchain; the fixture it introduces does not assert the toolchain version.
Rewriting the sentence to 1.27.5 would state that a measurement was made with
a toolchain that did not make it.

## Risks / Trade-offs

- A 1.27.5 defect could break this tree's build or tests. The full check runs
  on the lane head before the Change is proposed, and both Forges run the
  native matrix before it integrates; a failure returns the declarations to
  1.27.4 in the same Change.
- The release is younger than the age, so a withdrawal by its publisher inside
  the next hours would leave this tree on it until the next refresh notices.
  The owner chose this trade-off explicitly on 2026-12-09.

## Migration Plan

`mise install --locked` in this lane installs 1.27.5; no other lane or host is
touched, and shared content-addressed caches stay valid. Reverting is the same
edit in reverse. The next release built from this tree embeds 1.27.5.
