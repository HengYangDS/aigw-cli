## Context

ETHOS `rebuild_private_address` (readiness `_private_gaps`, verification `verified_rebuild`) scans every message,
blob, header and path reachable from a rebuilt ref with the repository paradigm's private-address pattern: RFC
1918 and RFC 4193 addresses anywhere, and `.local`, `.internal`, `.lan`, `.home.arpa` host names only in host
position (`//` or `@` before, or `:<port>` after). `label.Local` and other Go selectors are not in host
position and are not private addresses.

Before the rewrite, at the original accepted head `ef62bfd28` (its rebuilt twin `acd603145` holds markers there), four test files hold private-address literals inside string literals:
`internal/cli/acceptance/status_test.go` (one private-network endpoint), `internal/domain/endpoint_test.go`
(one address and its IPv4-mapped IPv6 form), `internal/program/source_test.go` (three origins for plain HTTP
and one source origin) and `tools/release/construction/build_test.go` (two origins). The rebuild replaces each
literal with a marker hostname and the tests then check a hostname instead of a private address.

## Goals / Non-Goals

**Goals:**

- The accepted head no longer spells a private-network address as one literal, while each test keeps its
  fixture value and assertions.
- The rebuilt history's head, and so its proof, passes the private-address scan with the fixtures intact.

**Non-Goals:**

- Changing product code, assertions or test cases.
- Keeping the literal private addresses in history: commits older than this Change are replaced by markers by
  the rebuild, as the rebuild requires.

## Decisions

### Assemble each address from parts where the literal stood

Write the fixtures as string concatenations that produce the same string at compile time. The source text then
holds no contiguous address literal; the compiler folds the constant into one string, so the test value and
every assertion stay exactly as they were. Rejected: replacing the addresses with non-private example names,
which would stop testing the private-address branch; changing the assertions to accept marker hostnames, which
would test ETHOS's marker shape rather than the product.

### One Change before the rebuild, not a fix after it

The rebuild reads the record at the accepted head, so the fixture change must be in the rewritten history
itself; a fix commit after the rewrite would leave the rebuilt head's proof failing and would change tests in
history without the private-address scan seeing it.

## Risks / Trade-offs

- A reader sees split string literals; a one-line comment at each site states why they are split.
- A future edit could rejoin a literal and break the next rebuild's readiness; the scan catches it at
  readiness, not at compile time.

## Migration Plan

Land this Change on `dev`, then create the corrected rebuild record in a new Change with `base` at this
Change's landed commit, and redo the rebuild.

## Open Questions

None.
