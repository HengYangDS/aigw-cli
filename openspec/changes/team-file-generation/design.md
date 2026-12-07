# Design

## Context

See `proposal.md` for the motivation. What shapes the approach:

- One team-file writer already exists and is proved: `store.ExportTeamFile(cfg domain.Config) ([]byte, error)`
  projects a `domain.Config` to a credential-free team file and parses its own output back before returning it
  (`internal/store/manifest.go:81`). `aigw config export` is a one-line wrapper over it. The export path needs no
  change.
- The team-file form is determined by `domain.Config`: providers, models (`family`, optional `label`, `protocols`,
  optional `context_window`), families (`label`, optional `auxiliary`), and `[recommendations.<client>]`. Labels are
  derived by `domain.modelLabel`, whose variant rule already handles `gpt-6.2-sol-cdx` and `claude-opus-5-5-ssvip`.
- One authenticated catalog reader exists, in `internal/app` (`DiscoverCatalog`), and one product command already
  exposes it as a document: `aigw model search --json` lists every model a provider's catalog offers, with the
  protocol sources that listed it and whether it is added, available, missing or deprecated.
- One per-model client-depth probe exists: `aigw check --model <provider/model> --depth client`, with `--token-stdin`
  for a one-time Token. It exercises a real client turn.
- The layer policy (`.config/checks/architecture/policy.toml`) puts `tools` above the product and floors it at
  `internal/adapter`: a repository tool may import `internal/domain`, `internal/store` and `internal/secret`, and may
  **not** import `internal/app` or the command tree.
- `mise run check` is `go run ./tools/ci source`, which runs the quality gates plus the Go test gate.

Two constraints decide the architecture.

The first is the layer floor: the derivation cannot call `DiscoverCatalog` directly, and the product cannot be given a
thirteenth top-level command only a maintainer runs. Observation therefore reuses the product's own documented
document (`aigw model search --json`) as a subprocess, which is how `tools/ci` already drives native clients.

The second is determinism: a quality gate that reads provider catalogs would need Tokens, network and a settled
provider, and would fail for reasons unrelated to the change under review. The observed catalog must therefore be a
committed input, and the projection must be a pure function of committed inputs — the same shape as `go.sum`, the mise
lock and the Renovate lock the repository already keeps.

The judgment — which family a curated line holds on each provider, which model is a line's successor, what a window
override is and where it came from — cannot be derived from a catalog at all. Catalogs list IDs, not families and not
intent. It must live in a declared, reviewed file.

## Goals / Non-Goals

**Goals:**

- Make `manifests/team.toml` reproducible: identical committed inputs produce identical bytes, and the quality gate
  fails while the file differs.
- Turn the per-release operator work into one observation command plus a one- or two-line declaration edit.
- Give every emitted model a recorded qualification of the definition that was probed.
- Fail loudly on exactly the event that bit us on 2026-11-27: a provider listing a family the declaration does not name.

**Non-Goals:**

- No product command, schema change or version bump; the twelve-command tree and `aigw setup --from` stay as they are.
- No network read inside the quality gate; no credential path of the tool's own.
- No automatic successor choice: a listed family the declaration lacks is reported, never adopted.
- No second implementation of catalog parsing or of label derivation.

## Decisions

### D1. The declaration holds judgment only; model IDs come from the observation

`manifests/curation.toml` names, per curated line, the provider → family mapping; per other vendor, its single family;
the protocols a hold serves and the capabilities qualified on each of them; the channel-variant rule; the
recommendation order per client; and each window override with its source. It holds no model IDs. Inferring families from ID prefixes was rejected: prefix inference is plausible for `gpt-6.2-sol-cdx` and
silently wrong for the next provider, and a wrong family is a wrong label in every client. Keeping the whole file in
the declaration was rejected too: it duplicates the file and keeps the hand edit.

### D2. The observation is a committed input, written only by a live read

`manifests/team-observation.toml` records, per provider and protocol, the model IDs the authenticated catalog listed,
with the read's time. `tools/team observe` writes it by running `aigw model search --json` (the product's documented
document, which already merges catalog observations per protocol) and projecting it into the record. Observing inside
the quality gate was rejected: Tokens, network and provider availability are outside a source check's contract, and a
check that fails when a provider is down gets bypassed — which is how the 11-27 miss stayed invisible.

The record is not a second copy of the team file: it keeps every listed ID, including the ones the declaration does not
admit, which is exactly what makes an unadmitted family detectable offline.

### D3. `tools/team build` is a pure function of (declaration, observation)

`build` reads both files, expands each listed variant of a named family, and emits a `domain.Config` that it hands to
the existing `store.ExportTeamFile`. Determinism comes from: the declaration's declared order, the observation's sorted
IDs, the config's `Normalize()`, and the writer's existing display order. The library adds no formatter of its own.

### D4. Catalog movement is reported by observation; the build never adopts an unnamed family

A provider's catalog is far larger than the team's curated set: the four declared providers listed 1,140, 894, 1,983 and 369 IDs
at the 2026-12-07 observation, and a build that reported each listed family the declaration does not name would emit
thousands of findings and fail every `--strict` run forever, which teaches people to bypass the gate. The observation is therefore where catalog movement
surfaces: `observe` reports each model added and each one removed since the record it replaces, one line per ID, and a
person decides whether a new family is admitted in the declaration. The build emits only named families and reports
disagreements about declared material — a declared hold with no listed model, or a declared protocol the catalog did
not list — and `--strict` turns those into a non-zero exit. Turning the build always strict was rejected for the same
reason.

### D5. Qualification is a separate gate over the generated file, not a precondition of generating it

`tools/team qualify <ref>` runs `aigw check --model <ref> --depth client`, reads its JSON document, and appends one
entry to a local qualification record: the model reference, a digest of the model's projected definition (provider,
ID, family, protocols, window), the clients and protocols exercised, the outcome, and the time. `tools/team verify`
checks the byte equality and, for every emitted model, a passing entry whose digest matches. `--strict` fails on a
missing or stale entry.

Folding qualification into `build` was rejected: the record is host-specific live evidence, so a fresh clone could not
regenerate the file, and the quality gate would stop. Making qualified status a review note was rejected: that is the
state the proposal names as the defect.

The digest, not the commit, keys staleness: a commit that changes nothing a model declares leaves its qualification
valid, and a change to a model's protocols or window invalidates exactly that model's.

### D6. The record stays local and untracked

The qualification record lives outside the repository, at a path the tool names by default and a flag can move. It
holds live-client evidence for one host at one moment; committing it would create a second authority beside the probes
that produced it, and would let a qualification earned on one machine read as evidence here. `verify` reads it when it
exists; without one, the byte comparison still runs and the unqualified count is reported.

### D7. `tools/team` is one repository tool; the gate is a Go test in it

The tool sits in `tools/` beside `tools/release`, imports only what the floor admits, and drives the product as a
subprocess. The repository check is a test in the same package that calls `build`'s derivation and compares the bytes,
so it runs under the existing `mise run check` test gate with no new gate, no CUE graph edit and no nested `go run`.
Adding a product command was rejected on the layer floor and on the product's own boundary: end users receive a team
file, they do not generate one.

## Risks / Trade-offs

- **A stale observation makes the gate green while the live catalog moved** → the refresh step re-observes and runs
  `--strict`; the record's timestamp is in the diff, so a release review sees when it was read. This is the same
  exposure `go.sum` has, and it is bounded the same way.
- **A provider catalog is unavailable at refresh** → `observe` refuses and leaves the committed record untouched, so
  `build` never silently shrinks the file. There is deliberately no `--allow-incomplete`.
- **The declaration drifts from the catalogs** → the observation's added/removed report surfaces it at refresh, and
  `verify --strict` blocks the release. What gets reviewed is the declaration (a dozen lines), not the file.
- **Model definitions follow the observation's semantics** → a `protocols` set the declaration names but no protocol
  lists is a finding, not an emitted model with an empty protocol map.
- **The qualification record is per host** → a second machine reports every model unqualified until it qualifies them;
  this is honest, and `verify` without `--strict` still proves the file is reproducible there.

## Migration Plan

1. Land the declaration and the observation record, observed once live.
2. Land `tools/team build`; regenerate `manifests/team.toml` and require byte equality with the shipped file. Any
   difference is a declaration bug, fixed in the declaration, not in the file.
3. Land the equality test; confirm the gate passes.
4. Land `qualify` and `verify`; qualify every emitted model once and record the outcomes.
5. Rollback: the declaration, the observation and the tool are additive; deleting them leaves `team.toml` as it stands.
   No schema version changes, so a rollback needs no client file rewrite.

## Open Questions

None that change the specs, the approach or the task breakdown. The declaration's exact key names, and the variant
rule's spelling per provider, are settled in task 1.1 and proved by the first byte-for-byte comparison against the
current file.
