# Spec Delta: benchmark-export

## Purpose

Provides a stable, versioned, authenticated export of PiPiMink's benchmark results per model and category, with
freshness and judge provenance, so an external AI gateway can choose models from the same evidence PiPiMink uses.

## ADDED Requirements

### Requirement: Versioned export document

`GET /benchmarks/export` SHALL return `200` with `Content-Type: application/json` and a document that validates against
`docs/schemas/benchmark-export.v1.json` and has `schema_version` `"1"`.

#### Scenario: Schema validation

- **WHEN** a Go test fetches the export from a server with benchmark results for two models and validates it against the
  committed schema
- **THEN** validation succeeds and `schema_version` is `"1"`

#### Scenario: No results yet

- **WHEN** no benchmark has run
- **THEN** the document validates and `models` is an empty array

### Requirement: Per-category scores with stable identity

Each model entry SHALL carry `id` as `<source>/<model>`, the upstream `model` name, `source`, `enabled`, and for each
category its average `score` in [0, 1], the number of scored `results`, the sorted distinct `judges` whose verdicts are
in them and the latest `last_run_at`.

#### Scenario: Scores match stored results

- **WHEN** model `m` of source `p` has a complete `coding` result with score 0.7 from 2 tasks at T2, and older rows in
  `benchmark_results`
- **THEN** the entry `p/m` has `categories.coding.score` 0.7, `results` 2 and `last_run_at` T2

#### Scenario: Mixed judges

- **WHEN** the panel is `judge-c`, `judge-b` and `judge-a`, `judge-c` is of the family of `p/m`, and `p/m` has complete
  results in `coding` and in a category of fixed answers
- **THEN** `categories.coding.judges` is `["judge-a","judge-b"]` and that of the other category is `[]`

### Requirement: Constrained strings

Every `id`, `model`, `source`, category name and judge name in the export SHALL match the pattern and maximum length of
the committed schema; a model entry that would not conform SHALL be left out of the export.

#### Scenario: Non-conforming model name

- **WHEN** the registry holds a model whose name contains a newline or the sequence `{{`, next to a model with a normal
  name, both with benchmark results
- **THEN** the export validates against the schema, lists only the normal model, and the server log holds a count of
  left-out entries but not the name

### Requirement: Freshness marking

A category result whose `last_run_at` is older than `BENCHMARK_EXPORT_MAX_AGE` (default 168 hours) SHALL be marked
`stale: true`, and a model SHALL be `stale` when all its categories are stale; the document SHALL state `max_age`.

#### Scenario: Old result

- **WHEN** a category result is 200 hours old and the default window applies
- **THEN** that category has `stale: true` and `max_age` is `"168h0m0s"`

### Requirement: Export requires authentication

The export SHALL require a valid bearer token or the admin key, regardless of `REQUIRE_AUTH_FOR_CHAT`, and SHALL answer
`401` otherwise.

#### Scenario: Anonymous caller

- **WHEN** `REQUIRE_AUTH_FOR_CHAT=false` and a client calls the export without credentials
- **THEN** the response is `401`

#### Scenario: Service token

- **WHEN** a client calls the export with a valid `ppm_` token of a user-level account
- **THEN** the response is `200`

### Requirement: No sensitive content

The export SHALL NOT contain prompts, model responses, routing decisions, user data, base URLs or API key names.

#### Scenario: Content check

- **WHEN** a Go test serialises the export of a server whose results include model responses and whose providers have
  base URLs and key names
- **THEN** none of those strings appears in the document
