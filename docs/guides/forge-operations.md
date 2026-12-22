---
subject: aigw:forge-operations
role: how-to
state: canonical
relations:
  canonical_for: declared Forge operation
---

# Forge Operations

## Authority

Local Git is the only commit and annotated-tag authority. This repository
declares one optional publication peer, GitHub. It receives the locally signed
object unchanged; no other source is an input to it.

| Concern                    | Authority                            |
| -------------------------- | ------------------------------------ |
| Commit and tag bytes       | Local Git                            |
| Product object trust       | Explicit allowed-signers file        |
| GitHub transport           | Git/SSH or GitHub credential context |
| Hosted `Verified` display  | The Forge account projection         |
| Release assets and records | The declared peer                    |

Transport credentials never construct, rewrite, or sign product objects.

Protected pipelines on the peer verify every pushed commit against the
allowed-signers file. GitHub also refuses unsigned pushes to `dev` and `main`.

## CI admission

The CUE workflow selects the declared peer's hosted runners for each job; no
project variable overrides that selection. Review and protected execution
remain separate jobs with their own inputs.

Selected Linux release and performance journeys use the same private Secret
Service session. This includes prebuilt candidates and published predecessors;
source-only locked-store checks remain separate. A passing source store check
does not qualify the shipped executable's credential succession.

## Verify Local Objects

For change admission, record the target commit before integration as
`AIGW_REVIEW_BASE` and the reviewed candidate as `AIGW_REVIEW_HEAD`. Both values
must be exact commit IDs; the base must be an ancestor of the candidate. Supply
the product author email and trusted signers file through the corresponding
release variables below.

```sh
mise exec --locked -- go run ./tools/forge commits \
  --base "$AIGW_REVIEW_BASE" \
  --revision "$AIGW_REVIEW_HEAD" \
  --email "$AIGW_RELEASE_AUTHOR_EMAIL" \
  --allowed-signers "$AIGW_RELEASE_ALLOWED_SIGNERS_FILE"
```

This verifies every introduced commit in `base..head`, excluding the base.
Retain the recorded IDs after integration; a moving target branch may already
equal the candidate and would select an empty range. This command verifies
objects, not CI success or permission to publish.

`subjects` checks only the commit messages of that range against the shared
grammar and any declared scope restriction, without a signer or email; the
local fast gates run it. Without `--base` it reads `AIGW_COMMIT_BASE`, else the
merge base with `dev`, `refs/remotes/origin/dev` or `refs/remotes/github/dev`.

Omitting `--base` deliberately audits the entire reachable history under the
selected revision's policy. Historical subjects, authors or signatures can
fail that separate audit; do not rewrite history merely to admit a valid new
change. `tags` likewise audits all local release tags and belongs to an explicit
release-history review:

```sh
mise exec --locked -- go run ./tools/forge tags \
  --allowed-signers "$AIGW_RELEASE_ALLOWED_SIGNERS_FILE"
```

## Publish a Branch

ETHOS publishes branches and release tags; `tools/forge` only verifies objects.
With `HEAD` set to the checkout's exact commit, preview one full ref for one
declared peer. The preview derives an exact compare-and-swap request from the
local object and the observed peer ref:

```sh
ethos publish --ref refs/heads/main --peer github --probe-remote \
  --expect-head "$HEAD" --json
```

Apply exactly the receipt that the preview's `next_action` names. ETHOS rechecks
local trust, target obligations and the peer ref before the update, so remote
drift refuses the request instead of changing its admitted base:

```sh
ethos publish --receipt "$RECEIPT" --receipt-sha256 "$RECEIPT_SHA256" \
  --apply --authorize --expect-head "$HEAD" --json
```

Without `--peer`, a request selects every declared peer; this repository
declares one.

## macOS signing and notarization

Use an existing Developer ID Application identity and one explicitly selected
`notarytool` authentication mode on the authorized macOS host: a validated
Keychain profile, or an already protected App Store Connect API key file and its
key ID. Team API keys also require the issuer ID; Individual API keys must omit
it. Do not export the signing private key or copy the API key into the repository.
The signing identity and archive verification contract are defined in the
[release policy](../governance/change-and-release-policy.md#quality-and-platform-evidence).

Keep the signed candidate immutable while Apple processes it. Prepare one ZIP
containing the exact signed executables extracted from both macOS archives,
each in its own architecture directory. Preserve their executable permissions.
Use an explicit, new operation directory under the checkout's
`build/verification/`; retain the ZIP, candidate checksums and native responses
until the release decision is resolved. Never upload credentials or source-state
directories with the executables.

Set `NOTARY_ZIP` and `EVIDENCE_DIRECTORY` to those reviewed inputs. Select one
authentication argument list; never fall back silently after an authorization
failure. For a Team API key already held in a protected file:

```zsh
NOTARY_AUTH=(--key "$NOTARY_KEY_FILE" --key-id "$NOTARY_KEY_ID" --issuer "$NOTARY_ISSUER_ID")
```

For a validated Keychain profile instead, use
`NOTARY_AUTH=(--keychain-profile "$NOTARY_PROFILE")`. For an Individual API key,
omit `--issuer` and its value. Then submit once:

```zsh
mise run release:notary submit "$NOTARY_ZIP" \
  "${NOTARY_AUTH[@]}" --no-wait --output-format json \
  < /dev/null > "$EVIDENCE_DIRECTORY/submission.json"
```

Set `SUBMISSION_ID` to the returned Apple `id`. Query or resume that same
submission rather than uploading again:

```zsh
mise run release:notary info "$SUBMISSION_ID" \
  "${NOTARY_AUTH[@]}" --output-format json < /dev/null

mise run release:notary wait "$SUBMISSION_ID" \
  "${NOTARY_AUTH[@]}" --timeout 4m --output-format json \
  < /dev/null > "$EVIDENCE_DIRECTORY/wait.json"
```

The mise task forwards native arguments and bounds each invocation to five
minutes; the shorter native wait leaves time for command shutdown. A wait
timeout does not cancel Apple's submission. If upload is interrupted before
an ID is returned, inspect native `history` and recover the existing submission
before considering another upload. An authentication failure requires explicit
credential recovery, not repeated calls or interactive password prompts.

Only `Accepted` permits proceeding. Retrieve Apple's log, then run the
[final archive verifier](../governance/change-and-release-policy.md#quality-and-platform-evidence)
against the retained candidate before publication:

```zsh
mise run release:notary log "$SUBMISSION_ID" \
  "${NOTARY_AUTH[@]}" \
  "$EVIDENCE_DIRECTORY/notarization-log.json" < /dev/null
```

`Invalid` stops publication; use the log to diagnose the exact candidate.
Apple's [notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow)
creates tickets for standalone binaries, but cannot staple tickets to those
binaries or ZIP files. Gatekeeper therefore needs online ticket discovery on a
fresh machine. Do not claim offline first-launch approval for the portable
archive. An independently stapled installer would be a separate distribution
channel, not a reason to alter these accepted executable bytes.

## Publish a Tag

Create and sign an annotated tag once in local Git. ETHOS publishes that exact
tag object through the same preview and receipt as a
[branch](#publish-a-branch):

```sh
ethos publish --ref "refs/tags/$TAG" --peer github --probe-remote \
  --expect-head "$HEAD" --json
```

## Completion

### Verify published bytes on a native host

The read-only GitHub Release workflow accepts an existing release tag and a
bounded native runner choice. Its default remains Linux artifact verification.
Set `native_lifecycle=true` to additionally run the existing release lifecycle
against that host's published archive, after checksum, signature and source
verification. This does not publish, replace a tag or rebuild the candidate.
The lifecycle upgrades from and rolls back to the published predecessor named
by `baseline_tag`, which native acceptance downloads from this peer and
verifies like the selected release; without it, the lifecycle journeys fail
before product execution. Separate runner selections can execute independently.

Before downloading assets, the workflow resolves the selected tag to its
product commit and requires this peer's latest successful tag-push `Verify`
attempt at that SHA. Quality, macOS, macOS selection matrix, Linux, Linux
Secret Service and version jobs must all have passed in that same attempt.
Branch or manual runs, an earlier attempt, another source, or incomplete
GitHub Actions evidence do not qualify. The workflow has read-only Actions
access for this check. A tag whose
`Verify` attempt predates the selection matrix job has no such job; run the
workflow from that tag, whose own workflow names the jobs it had.

The bounded choices cover the three published OS/architecture pairs:
`macos-latest` runs `darwin-arm64`, `ubuntu-24.04` runs `linux-amd64` and
`ubuntu-24.04-arm` runs `linux-arm64`. Runner labels follow the [official image matrix](https://github.com/actions/runner-images#available-images);
the job must still demonstrate the actual host and candidate identity.

With `TAG` set to the exact published release and `BASELINE` to its published
predecessor, Linux ARM64 qualification uses:

```sh
gh workflow run release.yml --ref main \
  --field tag="$TAG" \
  --field runner=ubuntu-24.04-arm \
  --field native_lifecycle=true \
  --field baseline_tag="$BASELINE"
```

The selected tag and signed provenance identify the product bytes and their
build inputs. The selected workflow revision owns the verifier, tests and their
locked execution environment; it must declare the same product version, but
need not be the release commit. This permits stronger tests of an unchanged
published artifact without replacing its tag. The verifier checkout must be
clean, and artifact signature, checksum and tagged-source verification remain
mandatory. Native macOS journeys explicitly test
synthetic credentials on the disposable hosted machine. Linux's native Secret
Service still requires the separate isolated user-bus qualification. A queued
job, inspected archive or successful checksum does not prove native execution.
Real-client and live-Provider acceptance remain separate from this lifecycle.

### Measure native candidate performance

The existing `accept-native` command also consumes the
[performance budgets](../governance/change-and-release-policy.md#performance-and-completion-claims).
Before tagging, use `mise run performance --artifacts "$CANDIDATE_DIRECTORY"
--candidate --performance "$OUTPUT_DIRECTORY"` with the approved artifact and
Git source trust inputs and `AIGW_ACCEPTANCE_BASELINE` pointing to the verified
published predecessor executable. After tagging, omit `--candidate` and select
`CI_COMMIT_TAG` to verify the signed release tag as well.

`--baseline-artifacts` with `--baseline-tag` instead admits the complete signed
predecessor matrix and extracts its native executable through the same owner.
Every published selector admits only a predecessor of 0.7.0 or later, the oldest release a
journey can start from. The 0.7.0 release has no admissible predecessor, so it
runs no predecessor journey and no performance comparison; later releases run
both against 0.7.0 or later.
An absolute `--input-archive` with `--input-sha256`, `--candidate-source`,
`--candidate` and `--baseline-tag` consumes the signed input contract offline and
requires the original checksum, signed candidate source and published
predecessor identity. GitHub dispatches instead select published tags with
`baseline_tag` and `candidate_tag`. Locked uv is an acceptance tool, not an AIGW
runtime dependency; the acceptance owner cleans its extracted inputs on success
or failure.

The existing native owner verifies the archive checksum before extraction.
Complete matrix signatures and provenance bind the exact candidate producer and
published predecessor, independently of the package or verifier. Its private
workspace reclaims downloads on success, failure and cancellation.

For published remote inputs, `--tag`, `--baseline-tag`, `--peer` and
`--repository` select the declared peer's native CLI with a bounded no-prompt
download; no other source is a transport fallback. See
[native artifact acceptance](../../CONTRIBUTING.md#tagged-artifact-acceptance).

Pre-archive samples qualify only that candidate. Archive changes source identity;
measure the newly built, exact-source matrix again before tagging, rather than
carrying old samples into the final release verdict.

The output must be a new absolute directory. Locked Hyperfine supplies both
source diagnostic regressions and explicitly selected artifact measurements.
Selected measurements first qualify native preparation, exact arguments,
diagnostic streams and schema 2 through the existing focused fixture. A failed
preflight stops the operation before the full performance samples.

The existing Summary records `selected_backends` from the execution input, not
from successful samples: ENV is always selected, file is selected on Linux, and
system keyring requires `AIGW_VERIFY_SYSTEM_KEYRING=1`. Each selected backend must
provide all eight full-scope workloads through the common measurement contract.
Missing selection, a missing workload or an entirely missing selected backend
refuses qualification; unselected optional backends remain optional. Historical
partial-backend receipts remain evidence for their measured workloads, not
complete native performance.

An explicit performance output selects only the matching measurements after
normal artifact, source and predecessor trust checks; it does not repeat core,
rollback or resource lifecycle acceptance. `--clients` additionally runs the
requested native-client journey. Neither selection replaces required lifecycle
evidence for release admission.

The same measurement owner records first setup and converged sync separately
from model changes. Setup preparation removes only fixture-owned configuration
and projection files before each timed command; it preserves the installed program
and credentials. Construction and CI costs remain tied to their original build
and job receipts, not these samples.

The GitHub Verify workflow accepts `performance=true` together with
`baseline_tag` and `candidate_tag`. It reuses the release acceptance and
measurement owner, not a second build or lifecycle.

Standalone Secret Service qualification follows
source-quality admission on the peer: review, accepted-branch push, tag, and
explicit source checks retain it; artifact-only performance runs stay isolated.
Transport-only `--peer` and `--repository` inputs
do not repeat source lifecycle qualification.

GitHub prepares Hyperfine for
selected prebuilt performance and GNU time on Linux; raw samples, warnings,
individual blocks and pooled p95 remain under `build/verification/performance`
in the always-retained native performance artifact, which survives failure.

Each case uses five warmups and two reversed-order blocks of forty samples.
Hyperfine 2.0 invokes each workload directly with time metrics; preparation still
uses the platform shell. Schema 2 exports retain each run's wall-clock seconds and
exit code, not only aggregate summaries.
Setup uses an isolated synthetic endpoint; the timed helper executes its
actual projected command through the native shell. Client discovery is a
controlled fixture, not evidence of Provider inference.

For a failed native measurement, add `--performance-attribution` to the same
explicit signed-input command. It selects only component diagnosis: the original
shell helper, shell startup, source and copied-reader startup, direct invocation
of that exact projected reader, and keyring `Read`/`Exists` through each variant's
native source worker. Worker calls retain the product's restricted environment;
these API timings include the native subprocess but exclude Hyperfine and the shell.

Projection and synchronization cover each selected backend.
Both cases retain the full measurement's declared prepare and command
argv, with five warmups and forty samples in each reversed-order block.
They record both completed prepare and sample processes:
exact PID, native exit, start/end, monotonic elapsed time, native CPU accounting
and available per-OS resource usage. These children inherit the public
`accept-native` suite's bounded process group; a manually invoked
test alone does not supply that outer cleanup boundary.

Workload process records are diagnostic, not Hyperfine-equivalent timing.
Each summary row includes preparation and evidence writes; compare individual
sample records, not that aggregate row, with a historical measured command.
Native CPU accounting follows `ProcessState`, which includes waited-for
descendants. Wall minus CPU does not distinguish scheduling, storage or IPC
waits. Darwin RSS is
bytes and Linux RSS is KiB.
Zero counters do not prove no work occurred. Keep failed evidence, run one bounded
diagnosis, and either repair a demonstrated owner or disclose the unproved cause
before any separately declared full qualification. Do not remove durability
boundaries, drop samples or suppress native warnings to obtain a pass.

The receipt states
`qualification=false` and `scope=component-attribution`. It retains raw samples,
warnings and selected executable file identities without weakening or satisfying
the full-performance budgets.
Ordinary acceptance explicitly disables inherited attribution scope.

CUE projects this scope as a workflow input: GitHub requires
`performance=true` with `performance_attribution=true`.
Use one bounded diagnostic before choosing a product repair or repeating full
qualification; unchanged signed inputs may diagnose their own bytes, not a newer
source commit.

Environment credentials run on every measurement host. Linux additionally
measures its explicit file backend; native vault measurement requires the
existing isolated-credential opt-in. Never enable macOS vault tests on an
operator's login host. Native Hyperfine binaries are locked for macOS ARM64 and
Linux on AMD64 and ARM64. Tool installation and product performance
acceptance remain separate evidence boundaries.

Memory acceptance runs separately from Hyperfine's timings. It measures the
configured `status` process with macOS wait accounting and GNU time at
`/usr/bin/time` on Linux. Linux measurement hosts therefore require the distribution's
GNU time package. The small native supervisor prevents the Go test parent's
address space from inflating Linux child accounting. Every performance run
first calibrates with a 128 MiB parent and 16/64/16 MiB child allocations;
uncalibrated, empty or incomplete observations fail admission.

The summary retains forty per-process byte observations for each candidate and
predecessor block after five warmups, with the same reverse-order design.
Compare each block's maximum against both declared growth thresholds. These
are native resident-set observations, not sampled RSS, virtual memory, managed
heap size or Hyperfine's cumulative child values. Retain statistical outliers
rather than deleting samples or changing budgets to obtain a pass.

### Observe publication and integration

Branch or tag publication is complete only when local Git and the declared
peer expose the same object OID. Hosted CI, Release records, assets, checksums,
installation, and runtime acceptance remain separate evidence boundaries.

For a review merge, read back the review state and exact target-ref OID.
Require the target to equal the admitted signed object and the merged proposal
ref to be absent; a null merge-commit field alone is neither failure nor
completion.

Successful CI is distinct from enforced admission. Verify the native main/dev
rules require the intended checks and producer identity where supported, then
observe a real review blocked while checks are pending and admitted after they
pass. Preserve signature, history and force-push controls. An executed
maintainer merge alone does not prove the dependency-maintenance path; candidate
calculation, native lock refresh, checks and exact-object integration require
their own observations. That path does not require a scheduler.
