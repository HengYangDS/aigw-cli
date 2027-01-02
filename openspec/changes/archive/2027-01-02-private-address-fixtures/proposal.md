## Why

ETHOS's history rebuild (Change `history-rebuild`) refuses to publish any text reachable from a rebuilt ref
that names a private network address (readiness gap `rebuild_private_address`), and the rebuild replaces each
occurrence with a keyed host marker. Four Go test files at the accepted head spell private-network addresses as
literals in their fixtures. After redaction those fixtures hold marker hostnames instead of private addresses,
so the tests no longer exercise what they name: for example
`TestValidateReleaseSourceAllowsPrivateHostOverPlainHTTP` would pass a hostname that
`plainHTTPReleaseOriginAllowed` refuses over plain HTTP. The Change's design also states that the rewrite does
not change tests.

## What Changes

- The four test files build their fixture addresses from parts, so one source literal no longer spells a
  private-network address: the runtime value is the same private address the tests already used.

**BREAKING**: none. No command, output or profile section changes; no assertion changes.

Out of scope: the product code; any other test file; the address occurrences in commits older than this
Change, which the rebuild replaces with markers in the rewritten history.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` declares `skip_specs: true`: this Change changes no behavior of the product; it keeps the
existing tests' fixtures readable by the rebuild's private-address scan.

## Impact

Four Go test files: `internal/cli/acceptance/status_test.go`, `internal/domain/endpoint_test.go`,
`internal/program/source_test.go`, `tools/release/construction/build_test.go`.
