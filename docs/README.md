---
subject: aigw:docs
role: index
state: canonical
relations:
  canonical_for: AIGW documentation navigation
---

# Documentation

Choose the audience and follow one journey. This page routes to topic groups;
each group README owns its local navigation and each document owns one subject.

Place a document by its responsibility, not the task that produced it:
`research` records observations and comparisons; `decisions` records adopted
choices and their rationale; `architecture` explains the current design.
`reference` defines the product vocabulary and what configuration holds,
`architecture` explains the design and the interaction it produces,
`guides` teach journeys and procedures, and `governance` owns contributor policy. Active intent and progress belong to
OpenSpec; generated verification output does not become current documentation.

## Operators

| Journey                                             | Start                                                                                                        |
| --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Evaluate product scope and ownership                | [Project overview](../README.md) and [authority boundary](architecture/authority-and-projection-boundary.md) |
| Compare existing configuration and gateway products | [Competitor capabilities and evidence](research/provider-tooling-assessment.md)                              |
| Install or uninstall                                | [Portable installation lifecycle](../README.md#install)                                                      |
| Add the first provider                              | [Interactive or team-file setup](../README.md#add-a-provider)                                                |
| Select and verify daily use                         | [Daily commands](../README.md#use-it-every-day)                                                              |
| Add a client after setup                            | [Deferred client synchronization](guides/team-rollout.md#install-a-client-later)                             |
| Choose a credential backend                         | [Credential storage](architecture/security-model.md#credential-storage)                                      |
| Diagnose and recover                                | [Troubleshooting journey](architecture/terminal-experience.md#troubleshooting-journey)                       |
| Look up a term or a field                           | [Product vocabulary](reference/product-concepts.md) and [team file](reference/team-file.md)                  |
| Use a direct or compatibility URL                   | [External endpoint boundary](architecture/authority-and-projection-boundary.md#external-endpoints)           |

## Team maintainers

| Journey                          | Start                                                                                                  |
| -------------------------------- | ------------------------------------------------------------------------------------------------------ |
| Review and distribute capability | [Team rollout](guides/team-rollout.md)                                                                 |
| Understand security boundaries   | [Security model](architecture/security-model.md)                                                       |
| Operate GitLab and GitHub        | [Forge operations](guides/forge-operations.md)                                                         |
| Review release evidence          | [Quality and platform evidence](governance/change-and-release-policy.md#quality-and-platform-evidence) |

## Contributors and extenders

| Journey                         | Start                                                                                |
| ------------------------------- | ------------------------------------------------------------------------------------ |
| Prepare a development Work Lane | [Contribution workflow](../CONTRIBUTING.md)                                          |
| Add a Provider or model         | [Extension model](architecture/authority-and-projection-boundary.md#extension-model) |
| Add a client                    | [Adapter admission](governance/adapter-admission.md)                                 |
| Understand durable decisions    | [Decision Records](decisions/README.md)                                              |
| Change or release the product   | [Change and release policy](governance/change-and-release-policy.md)                 |

For verification, distinguish [source checks](../CONTRIBUTING.md#source-checks),
[native artifact lifecycle](../CONTRIBUTING.md#native-upgrade-acceptance),
[real-client execution](guides/real-client-acceptance.md), and
[historical upgrades](../CONTRIBUTING.md#historical-release-qualification).
They answer different questions; none substitutes for all the others.

## Reference map

- **Architecture:** [Architecture](architecture/README.md) explains current
  authority, client files and security, and the
  [terminal experience](architecture/terminal-experience.md) defines
  navigation, layout and recovery language.
- **Decisions:** [Decision Records](decisions/README.md) preserves durable
  rulings and their rationale.
- **Governance:** [Contributor contracts](governance/README.md) governs
  layout, extension and release.
- **Guides:** [Guides](guides/README.md) cover configuration distribution,
  member setup, release artifacts and updates in the
  [team rollout](guides/team-rollout.md), plus independent
  [Forge publication](guides/forge-operations.md) and
  [real-client acceptance](guides/real-client-acceptance.md).
- **Reference:** [Product concepts](reference/product-concepts.md) holds the
  product glossary and defines providers, models, families, clients, Adapters,
  endpoints and updates; the [team file reference](reference/team-file.md)
  defines the team file's fields, layout and admission rules.
- **Research:** [Research](research/README.md) separates comparisons and
  dated provider and platform evidence from adopted decisions.
- **History and legal:** [Changelog](../CHANGELOG.md) records releases;
  [License](../LICENSE) supplies the MIT terms.

Stable product and journey documentation lives here. Contributor evidence and
release acceptance live with the [change and release policy](governance/change-and-release-policy.md),
not in an independent evidence directory. Code, tests, schemas, and CI outrank
prose. AIGW-owned client artifacts are derived from canonical AIGW
configuration; client runtime and external service state are evidence, not
AIGW source of truth.

`AGENTS.md` is the repository entry point for automated contributors rather than
reader documentation, so it is intentionally not listed as a documentation
destination here.
