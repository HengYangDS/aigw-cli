## MODIFIED Requirements

### Requirement: Model discovery reports catalog evidence only

`aigw model search [query]` SHALL read the authenticated catalog of every
provider, or of each that repeatable `--provider` names, and report each
matching model once under its provider as `added`, `available`, `missing` or
`deprecated`. It SHALL share one observation path with the catalog checks of
`aigw use` and `aigw model add`, and a catalog SHALL count only as evidence of
what its provider lists when read, never as inference reachability or client
readiness.

#### Scenario: Search two providers

- **WHEN** `aigw model search sonnet --provider dmxapi --provider ucloud` runs
- **THEN** it SHALL read each distinct protocol source once, concurrently,
  within the existing 15-second bound
- **AND** each provider SHALL appear once, with each matching model on one line
  as `provider/model` with its state, even when several sources list it
- **AND** JSON output SHALL keep which protocol source listed each model.

#### Scenario: A configured model appears in the catalog

- **WHEN** an authenticated catalog lists the ID of an added model
- **THEN** `aigw model search` reports that model as `added`
- **AND** performs no inference or client invocation.

#### Scenario: A provider lists a new model

- **WHEN** a catalog read observes a model ID that the configuration does not
  name
- **THEN** `aigw model search` SHALL report it as `available`
- **AND** the configuration, recommendations, client selections and client
  configuration files SHALL stay unchanged until an operator adds it, and only
  a team file or the removal of a model SHALL change a recommendation.

#### Scenario: A model is absent from a successfully observed catalog

- **WHEN** every protocol source of a provider is read completely, and none
  lists the ID of an added model
- **THEN** `aigw model search` reports that model as `missing` rather than
  unavailable, even when it is deprecated
- **AND** AIGW SHALL NOT treat it as withdrawn, renamed or incompatible: it
  SHALL keep the model and every client's selection of it and infer no rename
  from a newly listed ID.

#### Scenario: A provider is read on one protocol but not another

- **WHEN** one protocol source of a provider can be read and another cannot
- **THEN** search SHALL show the models that it got and name the failed source
- **AND** it SHALL report no model of that provider as `missing`
- **AND** the command SHALL exit 1.

#### Scenario: Catalog observation fails

- **WHEN** the Token cannot be observed, the endpoint is absent, the request
  fails, or the response is incomplete or oversized
- **THEN** that provider has no established model membership, and SHALL get
  one line with its reason and fix while the other providers still print
- **AND** the command SHALL exit 1.

#### Scenario: A catalog response is ambiguous

- **WHEN** a successful HTTP response has a null model list, repeats that list,
  or repeats an identifier member within one item
- **THEN** that provider has no established model membership, and
  `aigw model search` SHALL NOT report its added models as `missing`
- **AND** an empty list, the supported identifier shapes and other provider
  fields SHALL still produce a successful observation.

#### Scenario: The catalog spans several pages

- **WHEN** a catalog page reports `has_more` with a `last_id`
- **THEN** AIGW SHALL request the next page with that cursor until `has_more` is
  false, within one 15-second bound and a bounded total response size
- **AND** the observation SHALL list every model of every page once, with the
  first page's URL as its source
- **AND** a page whose cursor cannot advance SHALL fail the observation instead
  of repeating a request.

## ADDED Requirements

### Requirement: Provider endpoints admit only a host, a valid port and a query that requests keep

A provider endpoint and forwarding root SHALL carry a host; a bracketed host
SHALL parse as an IPv6 address; a port SHALL be numeric and within
1 to 65535; and a hostname SHALL use ASCII host characters before it is
lowercased. Request builders SHALL keep the endpoint's query on the request they
construct.

#### Scenario: An authority has no host or an invalid port

- **WHEN** an endpoint is `https://:8443/v1`, or its port is `65536` or not
  numeric, or its bracketed host is not IPv6
- **THEN** validation SHALL refuse it before any write.

#### Scenario: An endpoint carries a query

- **WHEN** an endpoint is `https://gateway.example/v1/?region=west`
- **THEN** the models request and the inference request SHALL keep
  `region=west`.

### Requirement: Model labels stay distinct after shortening

The short label of a model SHALL be used only when it is unique among the
listed models; two models whose short labels collide SHALL keep their full
labels, and two labels that differ only by Unicode case folding SHALL be
treated as the same label.

#### Scenario: Two families share a short model name

- **WHEN** two listed models of different families shorten to the same name
- **THEN** both SHALL keep their full labels.
