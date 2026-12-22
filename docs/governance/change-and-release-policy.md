---
subject: aigw:change-and-release-policy
role: policy
state: canonical
relations:
  canonical_for: change and release governance
---

# Change and Release Policy

## Authority Map

| Meaning                                | Authoritative owner                                                                                                                                                                  |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Product version and release chronology | [VERSION](../../VERSION) and [CHANGELOG](../../CHANGELOG.md)                                                                                                                         |
| Product commits and annotated tags     | Exact signed local Git objects                                                                                                                                                       |
| Change intent and accepted behavior    | [OpenSpec Changes](../../openspec/changes/) and [canonical specs](../../openspec/specs/)                                                                                             |
| Go dependency graph                    | [go.mod](../../go.mod) and [go.sum](../../go.sum)                                                                                                                                    |
| Runtimes and standalone tools          | [.config/mise/config.toml](../../.config/mise/config.toml), [.config/mise/mise.lock](../../.config/mise/mise.lock) and native sidecars                                               |
| npm graph                              | [package.json](../../package.json) and [package-lock.json](../../package-lock.json)                                                                                                  |
| CI topology                            | [CUE](../../.config/ci/pipeline.cue), projected to the declared peer                                                                                                                 |
| Quality and source size                | [Coverage policy](../../.config/checks/coverage/policy.toml), [Go policy](../../.config/checks/golangci-lint/golangci-lint.toml), [SCC budget](../../.config/checks/scc/policy.toml) |
| Construction and publication           | [Release owner](../../tools/release/) and native packaging policy                                                                                                                    |

Workflows, Forge displays, installations, caches and IDE indexes are projections.
Root files retain native discovery names; [`.config/checks`](../../.config/checks/) contains native policy
only, with implementation in `tools`. The [early mise discovery policy](../../.config/miserc.toml)
excludes ambient configuration before tool declarations load. CUE, GoReleaser,
Renovate and [ETHOS adoption](../../.ethos/) have distinct consumers: do not add a
second command, hook, lifecycle or dependency authority.

Remove default-only configuration with its consumers. ETHOS's format ownership owns
formatting, with Prettier's declared 100-column width and preserved prose wrapping;
EditorConfig owns editor/byte defaults.
Taplo's intentional deviations preserve array/key order, multiline arrays,
100-column layout and compact inline tables. Neither tools nor upgrades may
silently reorder meaning. [Text policy](text-layout.md) and
[output ownership](../../CONTRIBUTING.md#output-ownership-and-cleanup) own those details.

## Dependency and Framework Admission

Adopt maintained libraries when they reduce total production, test, security,
platform and operating burden. Name the responsibility replaced, demonstrate its
benefit through actual consumers and remove superseded mechanics in the same
Change. Security or portability can justify more code; neither line count nor
feature breadth alone establishes value. Comparisons remain
[research](../research/provider-tooling-assessment.md); irreducible adopted rationale
belongs in the [Decision Record navigation](../decisions/README.md).

The [dependency maintenance](dependency-maintenance.md) document owns dependency proposals, the release age and tool acquisition.

## Change Lifecycle

The shared ETHOS workspace roles distinguish accepted `dev`, release
`main` and the one authoring Work Lane; `proposal/*` is a review projection, not
another lane. Active intent may remain on accepted/release branches while delivery
is unfinished. Follow [OpenSpec merge then archive](https://github.com/Fission-AI/OpenSpec/blob/v1.14.1/docs/team-workflow.md#when-to-archive):
finish implementation/candidate tasks, archive before stable tagging, then rebuild/
qualify the final signed source. Publication/install/retirement remain post-archive
obligations, not self-referential archive checkboxes. [ETHOS gate](../../.ethos/profile.toml)
and [release](../../.ethos/release.toml) declarations do not replace lifecycle authority.

Current user authorization, repository truth and the exact installed ETHOS result
select authority. One OpenSpec Change owns intent and tasks; Commitment is transient
compilation. Before tracked edits obtain exact-path `lane prewrite`. Keep semantic
closures single-writer, review peers before merge, archive through official OpenSpec,
and re-prove the archived source. A checkbox, branch or file grants no authority.

Package/Provider/client support requires actual artifact journeys, not source-green
or accepted trees alone. Keep the published predecessor's configuration and Adapter
active during replacement. A predecessor is 0.7.0 or later, the first release that
reads `aigw.toml`; the 0.7.0 release has no admissible predecessor and runs no
predecessor journey or performance comparison, and later releases run both against
0.7.0 or later. Its reader, schema and native-store identity are distinct
from current fixtures. macOS retained-store tests require disposable host opt-in;
Linux Secret Service has separate native evidence.
Pre-archive candidate journeys use isolated synthetic native items or explicit
environment credentials. Final production signing and exact operator-item
authorization are post-archive obligations: qualify the copied reader, captured
callers, rollback and package-link transition before any live cutover. An equal
designated requirement admits a signed release to the items that another signed
AIGW release created, and to no item of another program; the retained-item
journey, not that equality, is the evidence.

Update and rollback share ordered staging, a flushed file renamed into place, and
the existing filesystem library's bounded [rename/remove operations](https://github.com/rogpeppe/go-internal/tree/v1.16.0/robustio). A temporary startup verifier is removed before
replacement; persistent cleanup failure preserves the installation. Never retry the
whole update, delete the current program before the first rename, or add delayed
cleanup services. Two renames provide recoverable replacement, not power-loss
atomicity or uninterrupted visibility. Activation failure restores current bytes;
restoration failure reports both causes and retains recovery material.

Rollback first verifies the actual retained program and its public export against
byte-copied successor configuration in private HOME, environment backend and no
Tokens/client paths. Require a nonempty valid TOML declaration; this proves schema
readability, not inference. Rejection preserves programs and configuration, and
the operator restores a configuration that the retained program reads before retry.
Keep native errors and surviving file bytes; compilation is not execution.

## Commit and Tag Identity

One commit/tag is constructed and signed locally, then transferred unchanged:
OID, peeled commit/tree, author, committer, annotation and product signature.
The shared ETHOS commit policy owns the complete subject grammar and the SSH
signature requirement; strict SemVer shared with upgrade/construction owns `v`
tags and build metadata. ETHOS hooks apply that policy, and hosted object
checks project its fixed grammar instead of declaring another.

CUE selects exact introduced-range verification and independent native matrices for
review, dev/main push and tags on each chosen peer. Manual diagnostics default to
the selected commit's first parent; explicit `commit_base`/`AIGW_COMMIT_BASE` admits
a longer range. Manual or same-SHA sibling checks cannot replace required events.
Review-target-main, accepted-ref parity, tag/version and release observations retain
separate obligations. A green review does not imply merge or proposal deletion.

Review admission binds the reviewed commit to its repository; a fork's pipeline
environment is not a source of repository credentials. This closes a fork path,
not arbitrary developer-code trust or persistent runner credential isolation.
Keep proposals unprotected.

Runner-manager credentials and protected-job state must live outside the ordinary
review identity's authority. Native review admission requires OS-enforced identity,
storage and execution separation: review code cannot read those resources or
elevate into their owner. Qualify denied access from the actual job context and
per-job state cleanup before reuse using nonsecret metadata and denied opens.
Distinct UIDs/SIDs, cleared environments and green jobs are not containment proof.
Per-job executor destruction is one possible implementation, not a required
topology; broader arbitrary hostile-code sandboxing remains unproved unless
separately qualified.

The existing native entry accepts an explicit `--protected-file` for bounded
Unix job-context qualification: a visible regular file must deny a direct open, or a
directory the review identity cannot traverse must hide it, in which case the
report marks the resource identity as operator-asserted; native noninteractive
privilege inquiry must prove no sudo grant. Missing paths in a visible directory,
readable resources, pending authorization and deadlines do not qualify. This
optional resource probe is not complete remote-manager or hostile-code containment;
ordinary jobs without that declared input make no additional containment claim.

Transport SSH/PAT/OIDC keys can differ across peers without changing product bytes.
Forge `Verified` is an account projection; its trusted signer principal is not the
Git author/committer. Reject history rewriting/replay, peer-qualified tags, continuity
maps, tree-only/suffix parity and per-peer re-signing.

## Independent Forge Publication

Zero or one declared peer is valid. Local operation remains complete, and no peer
queries, downloads from, repairs or authorizes another. A failed peer remains
incomplete while independent work continues. [Forge Operations](../guides/forge-operations.md)
owns commands and exact-effect observations.

Publication metadata/upload requests use the explicit origin without redirects.
Downloads retain native CDN policy/bounds: changed scheme/host/effective port removes
credentials for the entire remaining chain, even if it returns; HTTPS never downgrades.
GitHub's separate upload target must be an absolute HTTP(S) URL without userinfo and
preserve HTTPS. Direct asset credentials stay at the selected API authority.
These rules belong to publication, not changed global HTTP clients or retries.

`main` atomically updates peer main/dev to the same object; `proposal/*` updates
only its matching ref. Work/candidate/dev/arbitrary refs are not publication inputs.
Every write carries an exact observed lease, including expected absence; even explicit
fast-forward/equal-tip expectations must match. Divergence needs bounded destructive
authorization and immediate restoration of protected force-push controls. Formal tags
remain immutable unless separately proved failed/intermediate and authorized for
retirement; age alone is not deletion authority.

## Release Chronicle

[CHANGELOG](../../CHANGELOG.md) starts with `## [Unreleased]` for post-release changes.
Version headings are unique descending strict SemVer; only the first may be pending
and equal [VERSION](../../VERSION). Older headings require exact signed tags/dates.
Build metadata belongs to identity, not precedence; metadata-only duplicate entries
cannot establish descent. Epoch lookup keeps complete version text and rejects numeric
overflow. A tag proves source identity, not assets, installation or Apple approval.

## Reproducible Assets

Exact compiler, Go/npm closure, standalone tools and sidecars come from their tracked
locks; release epoch comes from committed chronology. Untagged candidates instead bind
current version and exact source epoch, never invented dates. No tag/publication or
installation is implied by construction.

The macOS archive floor is macOS 13 Ventura, shared by the locked
[Go 1.27 support contract](https://go.dev/doc/go1.27#darwin) and the selected
native credential APIs. The macOS GoReleaser build selects
`CC=clang -mmacosx-version-min=13.0` for compilation and external linking.
Compiler arguments participate in Go's cache key; the deployment environment
alone can reuse CGO objects compiled for a newer target. The native cache
regression warms an isolated cache for the host architecture, then consumes the
same declared GoReleaser build and checks its actual CPU, deployment floor and
signature without deployment warnings. The independent deterministic archive
journey retains the ARM64 load command, signature and complete three-target
packaging. Neither check proves execution on every macOS release.

Credential-free GoReleaser applies deterministic ad-hoc Mach-O/Hardened Runtime
signatures before archives; native codesign validates extracted bytes. This is local
integrity, not publisher/Gatekeeper proof. Native tests clear inherited signing identity.
Operator Developer ID builds require an explicit existing certificate SHA-1 identity
on macOS; the hook applies Hardened Runtime and trusted timestamp before packaging,
without exported keys, imported trust or access-policy changes.

Reproducible CI signatures use release time; timestamped Developer ID bytes are a
separate distribution artifact, not a repeatable-byte claim. Sign once, verify final
archives and publish the same matrix to the declared peer. After Apple accepts, use:

```bash
mise exec --locked -- go run ./tools/release verify-macos-distribution \
  "$ARTIFACT_DIRECTORY" "$VERSION" "$AIGW_MACOS_SIGNING_IDENTITY" \
  "$AIGW_MACOS_NOTARY_ARCHIVE" "$AIGW_MACOS_NOTARY_SUBMISSION" \
  keychain-profile "$AIGW_MACOS_NOTARY_PROFILE"
```

The verifier binds archive checksums, exact certificate, Apple submission/log, uploaded
ZIP checksum and the macOS executable inside it. Use one explicit profile or protected API
key mode; Team keys need issuer ID, Individual keys omit it. Do not copy secrets to
arguments/source or silently switch modes. All stable publication entrypoints require
this verification before Forge access.

`spctl --type execute` is not standalone-CLI
admission; valid notarized code can fail that App-oriented assessment. Portable binaries
cannot carry stapled tickets: fresh Gatekeeper discovery remains online. Follow the
[Apple procedure](../guides/forge-operations.md#macos-signing-and-notarization).

API-key mode uses `AIGW_MACOS_NOTARY_API_KEY_FILE`, `AIGW_MACOS_NOTARY_API_KEY_ID`
and Team-only `AIGW_MACOS_NOTARY_API_ISSUER_ID`; profile mode uses
`AIGW_MACOS_NOTARY_PROFILE`. Native store tests additionally require
`AIGW_SYSTEM_CREDENTIAL_TEST_SCOPE=ephemeral-host` on macOS.
RC publication/download verification remain portable without publisher credentials.

Detached `aigw-release` signatures independently authenticate complete checksums.
Keep source-bound provenance, SBOM, vulnerabilities/licenses and exact peer parity.
Retained Token authorization has its own [credential decision](../decisions/dr-0011-single-portable-token-backend.md#consequences-and-boundary).

Syft catalogs every native binary, including platform dependencies, through the explicit
[policy](../../.config/release/syft/.syft.yaml), not ambient user config, module caches, remote
lookups or vendor enrichment. Tests bind every reported path/digest to the generated
matrix. Normalize paths through a root-confined handle; actual SHA-256 integrity and
[SPDX-required SHA-1 metadata](https://spdx.github.io/spdx-spec/v2.3/file-information/#84-file-checksum-field) are computed, not guessed. One leading
root separator is accepted; traversal, network paths and duplicate normalized names
fail. This addresses [Syft's directory-digest gap](https://github.com/anchore/syft/issues/4564)
without weakening scanner coverage. SBOM runtime discovery does not replace
full-lock licenses/vulnerabilities.

OSV invocation and admission share exact selected lock paths. Require each once as a
lockfile source with observed packages; empty/partial reports, another checkout or
ordinary directory scans are not clean evidence. Strip host prefixes only after this
check. One scan retains the complete raw report and normalized evidence before
GoReleaser constructs artifacts. It runs only the OSV image whose SHA-256 the Mise
lock records for the host platform and which reports the locked version; both
reports name that image with host-independent arguments, provenance lists its
locked asset, and the scan keeps its exact invocation and raw report digest.
Supply-chain security findings are nonblocking:
retain and disclose every advisory without an exception registry, suppression,
or a second disposition scan. Scanner failures and invalid evidence are not clean
results; artifact corruption, checksum mismatch and invalid signatures remain
artifact-validity failures. Binary SBOM generation, provenance and signing remain
later obligations.
Each peer publishes the same immutable files;
its assets never become another peer's build input.

### Homebrew packaging projection

[GoReleaser](../../.config/release/goreleaser/.goreleaser.yaml) retains the generated
`homebrew/Casks/aigw.rb` of the release output separately from signed assets; Linux and
macOS use the same native generator. Generation creates neither tap
nor release. Verify archive-internal paths/checksums and regenerate after signing;
ad-hoc fixture bytes cannot qualify notarized Cask output.

The generated Cask is a derived artifact from GoReleaser, not another editable release
owner. Publish it only after source/archive/Apple acceptance and exact dual-peer assets.
Homebrew owns its installation and public link; portable self-update cannot overwrite
that owner. Installed hot upgrade, retained readers, rollback and exact old-byte
retirement require their own package-manager journey. [Team rollout](../guides/team-rollout.md#release-installation)
explains member installation.

## Quality and Platform Evidence

### Scope and authority

One [quality graph](../../tools/ci/quality.go) maps every product/tool/test/config/doc
carrier to required concerns; native configs and executors remain below it. Formatting,
Go vet/lint/types, race/coverage, SCC, schemas, Markdown/links, secrets and
artifact/runtime checks each have one owner. Architecture classification is not check
effectiveness; add every applicable concern without another registry or generic parser.

[Text policy](text-layout.md) owns the format ownership's inventory, markdownlint,
and typos. Actionlint checks workflow structure with its ShellCheck integration
disabled; the workflow owner extracts each embedded Bash or sh fragment and runs
locked ShellCheck on it with recorded exclusions and retained JSON evidence.
The peer relies on CUE projection and actual native execution. No separate YAML formatter,
Pants/Dagger/Nix/CEL plane is admitted without demonstrated replaced responsibility and
native benefit on every supported platform. OpenSpec findings remain visible and block admission
at every severity, including INFO; unknown severities, malformed reports and failed
summaries also block. Cohesive requirement length prompts semantic review rather than
arbitrary fragmentation.

[ETHOS gates](../../.ethos/profile.toml) select execution, not sandboxing: prepared
behavior fixtures are offline; signature/OSV quality needs network evidence.
Warm cache is neither offline proof nor independent cold acquisition.

### Native platform evidence

AIGW supports macOS on ARM64 and Linux on ARM64 and AMD64. Releases publish the
`darwin-arm64`, `linux-arm64` and `linux-amd64` archives, and the Homebrew cask names
`darwin-arm64` as its only macOS archive and depends on ARM64. Windows and Intel macOS are not supported; 0.10.0 is the
last release that published their archives.

Support needs native macOS and Linux evidence. The one [CUE graph](../../.config/ci/pipeline.cue)
declares one native job per operating system and renders it to the declared Forge:
GitHub runs them on `macos-latest` and `ubuntu-24.04`. GitHub's release verification
adds `ubuntu-24.04-arm` for the published `linux-arm64` lifecycle.
An unavailable executor remains unproved, not an indefinitely pending/allowed-failure
substitute. Cross-compilation only constructs targets. Run exact portable archive
install/update/rollback/uninstall with retained state and native credentials separately.
Signature, code signing, notarization, client inference and source acceptance are
independent; a Forge's complete required source matrix still needs its own runners.

Every native job executes shared Go static policy before behavior/lifecycle, with no
parallel vet wrapper. Metadata-only credential observation retains its actual security
boundary. A value-reading library cannot replace
metadata inspection merely to shorten code.

Release acquisition retains its selected caller's transport authorization.
Construction and acceptance share one environment override owner that clears Forge
tokens, job-netrc pointers and credential commands, and disables Mise credential
fallbacks. This does not isolate the filesystem: untrusted Runner code still needs
separate native identity, storage and execution containment.

### Behavioral and quantitative evidence

[Coverage policy](../../.config/checks/coverage/policy.toml) owns strictly greater-than
95% native Go statement coverage across every product/tool/tested platform package.
Both native platforms invoke that same gate and retain its raw profile. The policy
also names a darwin floor above the shared one: 95.00% plus the 0.11 pp gap measured on
2026-12-21 (darwin 95.13%, Linux 95.02%) gives 95.11%, and one more 0.01 pp step gives
95.12%; the comparison is strictly greater, so a local macOS pass implies the Linux floor
while that gap holds.

The coverage command's optional `--json` passes native Go test events unchanged
to stdout and sends package and aggregate summaries to stderr. It runs tests once;
`--profile-output` retains that attempt's counters, including diagnostic counters
after failure. Event output alone does not qualify receiver custody or per-file
execution. Human output and the selected inventory, flags and thresholds remain unchanged.
`--junit-output` and `--lcov-output` write a JUnit test report and an LCOV line
report from the same attempt; the exact-HEAD proof judges Go behavior from them
and runs that attempt's tests in no other gate. LCOV lines come from the statement blocks
and carry no branch figure; a production file that the build did not
instrument has an empty record.

If tests fail, any emitted profile remains diagnostic evidence only; retention
and test errors stay visible, and partial counters cannot qualify coverage.
No package/source exclusion or zero-denominator percentage is permitted. Observe
complete packages, use actual native numerator/denominator, and keep rounded display
separate from comparison. Unit count and branch inference cannot replace the metric.

Every measurable package must execute owned statements; declaration-only packages
need source evidence and remain not-applicable, never 0%/100%. Package ratios inform
review, not another independent veto. Instrumentation/observation share exact sorted
Go-selected inventory; unexpected counters reject rather than change denominator.
Retain raw counts, package identities, revision/tree/toolchain/policy digest and never
relabel statement as branch coverage.

[Go policy](../../.config/checks/golangci-lint/golangci-lint.toml) and [SCC policy](../../.config/checks/scc/policy.toml)
are the only editable thresholds. Their measurements have distinct meanings:

| Analyzer         | Measurement and limitation                                                                                                                   |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| SCC              | Go code lines including inline-comment code; excludes blank/comment-only lines, not executable statements. A specification's non-blank lines |
| Cyclop           | Boolean/switch decision score, not executable paths or adequacy                                                                              |
| Gocognit         | Nested control flow including function literals, not deep-module quality                                                                     |
| Funlen           | Physical span and selected AST statement forms; callbacks/traversal have different coverage                                                  |
| Revive arguments | Named declaration parameters; receivers/unnamed parameters differ                                                                            |
| Nestif           | Conditional reasoning score, not indentation depth or every loop/switch                                                                      |
| Maintidx         | Span/vocabulary/decisions combined; cohesive data can score poorly                                                                           |
| Dupl             | Serialized syntax-tree similarity, not repeated responsibility                                                                               |

Complete transactions retain ordered checks/compensation and acceptance journeys retain
all intermediate preservation assertions. Do not evade thresholds with forwarding
helpers, unrelated parameter bags, dense literals, exclusions or softer test policy.
Similar native operations are not automatically duplicate responsibility.

#### Calibration decision

Trials covered macOS arm64, Linux amd64 and Windows amd64 product/tests/tools (Windows left with
`drop-windows-and-intel-macos`). Retained
limits are a reasoned trade-off, not a universal optimum or test-volume claim:

| Trial                  | Decision and reason                                                                                                              |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| Cyclop 20 then 15      | Keep 25: atomic manifest/ACL admission and complete lifecycle assertions do not justify blanket forwarding extraction            |
| Cognitive 40           | Keep 45: bootstrap/recovery/native acceptance combine ownership and cleanup                                                      |
| Span 110/statements 55 | Keep 120/60: explicit input/data and complete journeys remain inspectable                                                        |
| Arguments 6            | Keep 7: provider/model and before/after artifacts are real distinct inputs; bags alone remove no knowledge                       |
| Nestif below 4         | Adopt: early terminal paths and shared metadata deletion remove real nesting; positive 3/failing 4 fixtures cover product/tests  |
| Maintidx 30            | Keep 25: vocabulary/data cost remains bounded by independent size/nesting/decisions                                              |
| Clone 80               | Keep 100 tokens: distinct assertions are separate operations; the trial's other case, DPAPI protect/unprotect, left with Windows |

Machine values remain solely in native policy. The October 1 Cyclop recalibration
is closed: retain 25 across product, tools and tests, not as a universal optimum.
Trials and representative ownership review are recorded in the active Change.
Findings alone are not defects or a reason to add shallow helpers or an assertion
dependency. Reopen for a concrete escaped risk or semantic redesign, not another
unchanged trial. Native tests retain all applicable diagnostics; suppressing
companion rules cannot count as calibration.

### Check effectiveness and failure semantics

Positive/negative boundary pairs run real check owners across product/tests/foreign
platform selections with bytes preserved. Removing the intended rule must invalidate
its expected rejection. Configuration schema, complete inventory, output failure and
warnings are tested through their owners; self-green cannot prove hosted admission,
visual rendering, live Provider or installation.

Independent Go rule fixtures run in one native linter batch, with one isolated
package per case and unsuppressed structured diagnostics. Valid cases must have
no findings; each invalid case must retain its intended rule and companion
findings. Root resolution, format drift and type failure remain separate native
invocations. Batch execution uses a caller-owned deadline and native process
cleanup; it does not extend the package timeout or substitute mocked findings.

The common CI command runner reuses the native diagnostic classifier. An
exit-zero tool with explicit stderr warnings/errors or truncated diagnostic
evidence fails qualification; ordinary progress remains visible and admissible.
Standard output stays live; a private native file descriptor retains stderr
before immediate child exit and replays it completely after the command ends.
Capture, read, replay and cleanup failures also reject qualification.
The result-only output API preserves its separate capture contract. No blanket
stderr ban, independent warning parser or report authority is introduced.

The cold macOS compiler-cache regression shares its original two-minute context
across cache warmup and the matching native-target build. Go's cache identity
includes GOOS/GOARCH; opposite-architecture compilation and archive construction
belong to the independent full-matrix journey, not this poisoned-cache invariant.
The focused build uses the release owner's complete environment and native
GoReleaser selection, retaining post-signing, diagnostics and exact CPU checks.
It must not skip its cold cache, extend its budget or borrow operator credentials.

Public client verification requires both bounded process streams. Explicit native
stderr warnings, errors and tracebacks prevent successful qualification and
checkpoint publication, even after an exit-zero response. Ordinary stderr progress remains admissible;
private diagnostic content never reaches the public error. Unknown native model
metadata is an incomplete client contract, not permission to fabricate a catalog
or call successful transport complete qualification.

Codex catalog and verification probes own their temporary environment. The
selected `CODEX_HOME` must not lie below the child's temporary root: catalog
probes keep native temporary files below their owned home, while verification
uses the `tmp` directory of its disposable `CODEX_HOME`. All three native temporary variables select
that exact root without changing the parent process or user configuration.

Correctness includes vet nilness/unused-write and checked dynamic assertions; concrete
fixtures should not recover known types from broad interfaces. Discarded errors need
owner-specific justification. Progress output must be writable before executing gates.
A failed report after successful publication reports both facts rather than retries or
rolls back the external effect. Read-only close and infallible memory operations differ
from durable-write failures. Redacted security copies preserve policy/path scope, not
symlink targets or implicit history scans.

### Performance and completion claims

The current release review's engineering budgets are scoped to equivalent native
inputs, not guarantees for every host:

| Boundary                                   | Budget or review threshold                                    |
| ------------------------------------------ | ------------------------------------------------------------- |
| Warm version/help/configured status/export | p95 at most 100 ms                                            |
| Projected helper including native shell    | p95 at most 100 ms                                            |
| Selection change, first setup, or sync     | p95 at most 250 ms                                            |
| Peak resident memory                       | Review growth exceeding both 20% and 4 MiB versus predecessor |
| Same-target uncompressed executable        | Review growth exceeding both 10% and 1 MiB versus predecessor |

An exceedance needs repair or an explicitly accepted measured product trade-off;
never silently waive it. Exclude inference/client startup/human authorization from
local budgets but report them separately, not subtract them from end-to-end results.

Each setup sample starts without the owned AIGW configuration or managed client
projection; a bounded test-binary preparation resets only those fixture files
outside the timed command. Credentials and the installed program remain intact.
Sync starts from a converged explicit selection. Both include guarded, ordered
projection writes with warm process and filesystem caches; human authorization,
cold-cache onboarding, repository construction and CI duration remain separate.

Use five warmups and two reversed-order blocks of at least forty samples; retain
outliers, per-block and pooled p95. Backend/OS/client/tool identity remains explicit.
An untimed preflight runs each workload's preparation and measured command once,
and any diagnostic they emit fails the acceptance command. Hyperfine's own
statistical warnings stay in the retained raw output and do not fail it;
complete successful samples, both order blocks and unchanged budgets decide.

Use native [candidate performance](../guides/forge-operations.md#measure-native-candidate-performance)
with one exact signed matrix and a retained predecessor of 0.7.0 or later. Prefer low-contention
conditions and retain observed host load, identities and order. Review raw blocks
for host-contention/order sensitivity; affected comparisons are inconclusive, not
a reason to raise thresholds. Meeting absolute budgets supports only the measured
scope, not a quiet-host claim or optimization benefit. Preserve raw samples,
reversed blocks, warmups, outliers and native peak-memory calibration. Timed
synthetic endpoints prove overhead, not Provider latency or real-client inference.
Any exceeded budget requires measured repair or an explicitly accepted product
trade-off; rerunning identical failed inputs or silently raising a limit is not acceptance.

Archive changes source identity; final bytes/provenance and exact-HEAD governance need
fresh admission. Reuse unchanged immutable observations only for the claim they prove.
Source, checks, signed objects, hosted CI, artifact hashes, Apple acceptance, installation,
reader continuity and cleanup are separate facts. Complete delivery requires current
observations of each selected surface, not a checkbox or proposed operation.

## Branch and Worktree Closeout

Merge only the admitted object through current ETHOS/peer policy. Verify exact target
OID, review state and source-ref deletion on the peer; a null `merge_commit_sha`
alone proves neither failure nor completion. Retire the exact owned lane through ETHOS after
pending evidence and active consumers are preserved. Do not delete foreign/unknown
work or obsolete bytes merely by age/name. [Forge closeout](../guides/forge-operations.md#observe-publication-and-integration)
owns the reproducible checks; [output ownership](../../CONTRIBUTING.md#output-ownership-and-cleanup)
owns cleanup targets.

## Product Boundary

AIGW never carries traffic, owns sessions or manages external services. IDE state,
Codex JSONL/SQLite, historical messages and per-conversation model metadata remain
client-owned. Proxy activation
is optional and operator-owned; explicit endpoints remain ordinary provider data.
Require real consumer evidence before claiming any Adapter or compatible protocol.
