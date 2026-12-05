# Spec Delta: benchmark-export

## Purpose

Provides a stable, versioned, authenticated export of PiPiMink's benchmark results per model and category, with
freshness information, so an external AI gateway can choose models from the same evidence PiPiMink uses.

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
category its average `score` in [0, 1], the number of scored `results` and the latest `last_run_at`.

#### Scenario: Scores match stored results

- **WHEN** `benchmark_results` holds scores 0.6 and 0.8 for model `m` of source `p` in category `coding`, run at T1 and T2
- **THEN** the entry `p/m` has `categories.coding.score` 0.7, `results` 2 and `last_run_at` T2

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

### Requirement: Cheap polling

The export SHALL send an `ETag` derived from its content and SHALL answer `304` without a body when `If-None-Match`
matches.

#### Scenario: Unchanged data

- **WHEN** a client repeats the request with the `ETag` it received and no result changed
- **THEN** the response is `304`

### Requirement: No sensitive content

The export SHALL NOT contain prompts, model responses, routing decisions, user data, base URLs or API key names.

#### Scenario: Content check

- **WHEN** a Go test serialises the export of a server whose results include model responses and whose providers have
  base URLs and key names
- **THEN** none of those strings appears in the document
