---
subject: aigw:decision-record-navigation
role: index
state: canonical
relations:
  canonical_for: durable product decision navigation
---

# Decision Records

Decision Records preserve durable product rationale after an OpenSpec change
closes. They do not duplicate specifications, task status, or incident history.

## File grammar

Use `dr-NNNN-description.md`: `NNNN` is a four-digit sequence and `description`
is a concise kebab-case name.

Sequences are stable and never reused. Records are amended, not silently
repurposed. A fully superseded record is removed once its retained rationale
and inbound links belong to the successor; the retired sequence stays unused.
Tool-mandated names such as `go.mod`, `spec.md`, and
OpenSpec carrier names keep their native grammar.

## Required sections

Front matter names the record's `decision_id`, matching its sequence, and its
`decision_status`. The body holds exactly the sections Context, Decision,
Alternatives Rejected, Consequences and Boundary, and Evidence and Revisit,
without lower headings; dates stay under the title. Records state rationale
and describe commands as behavior; usage belongs in the guides. A record is
required for a durable product boundary, foundational architecture or
dependency choice, compatibility or retention policy, release trust, security
posture, or another costly-to-reverse ruling.

## Register

| Record                                                                   | Decision                                                             |
| ------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| [DR-0001](dr-0001-control-plane-data-plane-boundary.md)                  | Keep AIGW configuration control separate from transport data planes. |
| [DR-0003](dr-0003-account-rename-credential-migration.md)                | Superseded by DR-0012: two-phase account credential migration.       |
| [DR-0004](dr-0004-account-route-client-binding-authority.md)             | Superseded by DR-0012: Account, Route and Client Binding authority.  |
| [DR-0005](dr-0005-admitted-client-adapter-boundary.md)                   | Admit client adapters explicitly.                                    |
| [DR-0006](dr-0006-transactional-client-projection.md)                    | Project all selected client state as one guarded transaction.        |
| [DR-0007](dr-0007-local-first-independent-forge-release.md)              | Publish one local signed product object to independent Forge peers.  |
| [DR-0008](dr-0008-non-fetchable-product-build-identity.md)               | Use a non-fetchable product build identity.                          |
| [DR-0009](dr-0009-forward-only-current-product-semantics.md)             | Keep only current product semantics.                                 |
| [DR-0010](dr-0010-lifecycle-scoped-ci-evidence.md)                       | Route one CI execution to each product lifecycle stage.              |
| [DR-0011](dr-0011-single-portable-token-backend.md)                      | Select one portable provider Token backend per installation.         |
| [DR-0012](dr-0012-provider-model-client-and-upgrade-without-importer.md) | Name providers, models and clients, and upgrade without an importer. |
| [DR-0013](dr-0013-configuration-holds-intent.md)                         | Keep intent in configuration; a provider is an endpoint or a cloud.  |
| [DR-0014](dr-0014-one-forge.md)                                          | Narrow the open Forge peer set to the one declared peer, GitHub.     |
| [DR-0015](dr-0015-remove-versioned-credential-readers.md)                | Remove versioned credential readers once no client is enabled.       |
