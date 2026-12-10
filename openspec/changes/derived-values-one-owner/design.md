# Design

## Context

Four derived values in `internal/domain` have a second owner beside the one that should own them. The measurements
below are from `2f930ece0`, read on 2026-12-10.

- Auxiliary choice: `Config.FamilyModels` lists one model per family, in the order of the provider's model array
  (`internal/domain/model.go:618-634`), which `internal/store/file.go:18` declares to be display order. The auxiliary
  lookup takes that first representative (`internal/domain/auxiliary_model.go:22-33`). The shipped team file
  `manifests/team.toml` lists 110 models; 18 provider/family/protocol combinations hold more than one model of a
  family, for example DMXAPI's `claude-haiku-5-5` and `claude-haiku-5-5-cc`, both `anthropic`.
- Rewrite decision: `Runtime.Equal` sets `Listed` aside and compares everything else with `reflect.DeepEqual`
  (`model.go:259-262`). Its only consumers are Hermes and Claude Desktop (`hermes/adapter.go:357`,
  `claudedesktop/adapter.go:115`). `familyVariants` returns nil when no model is a variant (`model.go:638-650`).
- Provider identity: the map key is the provider's ID; `Provider.ID` is written by three call sites on copies
  (`model_validation.go:164`, `model.go:353`, `model.go:552`) and by nobody else, so a value read from the map carries
  an empty ID.
- Protocol: three switches over the same three constants — `Endpoints.For` (`clients.go:218-229`), the catalog
  request's protocol check (`probe.go:37-43`), and `authenticate` (`probe.go:54-60`).

## Goals / Non-Goals

**Goals:**

- One owner for each of the four derived values, so that changing an unrelated declaration cannot change which model
  does background work, which clients a sync rewrites, or what a provider's ID reads as.
- A configuration whose auxiliary family lists several models resolves to the family's own model, not to whichever the
  operator happened to declare first.

**Non-Goals:**

- Deriving the build declarations that cross tools: the release platform matrix in
  `.config/release/goreleaser/.goreleaser.yaml`, the mise lockfile platforms, the native client layouts and the Go
  version in `.config/mise/config.toml` and `go.mod`. Each needs a generator or a different owner, and goreleaser and
  mise read static files AIGW does not generate today; they are a Change of their own.
- The capability list beside the capability constants: it states display order, and the constants already own
  existence. Not a duplicate.
- Any change to `aigw.toml`'s schema, a client file's keys, a command's output field, or request-time behaviour.
  AIGW still decides nothing at request time, proxies nothing and retries nothing (DR-0001, DR-0013 point 5).

## Decisions

### 1. The auxiliary family's own model wins over its first variant

Of the models of the auxiliary family on the selected provider and protocol, AIGW takes the one whose model ID equals
the family ID; where the provider lists only variants, the first in configuration order, as today.

Rejected: refusing an ambiguous family, because the shipped team file holds 18 such families and refusal would make it
invalid. Rejected: naming the model per client, which duplicates a family-level fact four times. Rejected: choosing by
declared window or by price, because AIGW has no price fact and the auxiliary family need not order by window.

Consequence: a configuration whose auxiliary family lists the family's own ID resolves as before when that ID was
declared first, and takes it when a variant was declared first. The report text, `docs/guides/team-file.md` and the
`auxiliary-models` specification state the rule.

### 2. Rewrite decisions compare named fields

`Runtime.Equal` compares an explicit field list, and `Config.familyVariants` returns an empty map rather than nil, so
two resolutions that agree always compare equal.

Rejected: keeping reflection in `Equal`, and rejected too a test that restates the field list, which falls out of date
silently. The guard test derives the field set from the type instead: every field is set in its fixture and either
changes the comparison or is named as no part of the route, so a field added to `Runtime` fails the test until it is
given a decision.

The `client-adapters` delta restates the merged requirement and its scenarios unchanged and adds one: a
synchronization whose own resolution matches the one it recorded rewrites nothing, including when one side holds no
variant map and the other an empty one. The parity test below pins which fields the comparison reads.

### 3. A provider read from a configuration names itself

`Config.Provider(id)` returns the stored provider with `ID` set from the map key, and every domain and command read
goes through it or through the key it already holds: the selection, validation, catalog and retry paths use
`model.Provider`, and the credential view reads each element's own ID, which its loader sets from the file.

Rejected: relying on every writer to set the field. `Config.Providers` is exported and written directly by the team
merge, the clone and four command paths, so a writer that forgets the field leaves a value that disagrees with its
key; reading the key cannot disagree with it. `AppendProvider` still sets the field, so a stored value names itself
too. Rejected: removing the field. `ClientSpec.ResolveEndpoint` names the provider in its errors and is called by the
probe and the acceptance fixtures, so the field stays as the identity that those messages carry.

### 4. One protocol table

A single declaration in `internal/domain` states, per protocol, the endpoint it selects from `Endpoints`, whether the
protocol is known, and how a catalog request is authenticated. `Endpoints.For`, the catalog check and `authenticate`
read it.

## Risks / Trade-offs

- `Runtime.Equal`'s explicit list could omit a field that must trigger a rewrite. The parity test reads the field set
  from the struct, so an added field fails the test until it is placed on one side deliberately.
- `Provider.ID` written at `AppendProvider` could double-write where a caller sets it before appending; the call
  overwrites, so the argument wins. A store test reads a decoded provider back from the map.
- A configuration listing the auxiliary family under several IDs with a variant first moves its background work to
  the family's own model. That is the family's own name; the previous program reads the same file unchanged, so
  rollback needs no migration.
- The protocol table is a pure refactor and carries no behaviour change; it is included because it is the same
  question — one owner per derived value — and touches five sites in one package.
