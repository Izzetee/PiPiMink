# Proposal: gateway-auto-routing (plan only)

## Why

PiPiMink measures how well each model does per task category (`benchmark_results`, `GET /benchmarks/leaderboard`).
Operators who put an external AI gateway such as agentgateway in front of their models want that gateway to choose
models automatically from the same evidence, without asking PiPiMink per request. The leaderboard endpoint is shaped for
the console (averages only, no freshness, no version, no stable model identity, auth tied to the chat policy). A
versioned, documented export makes the benchmark data consumable by any gateway. This change plans it; implementation
is a later, separately planned autonomous build project.

## What Changes

- New endpoint `GET /benchmarks/export` returning a versioned JSON document described by a committed JSON Schema
  (`docs/schemas/benchmark-export.v1.json`):
  - `schema_version` (`"1"`), `generated_at`, `max_age` (freshness window), `categories` (the benchmark categories);
  - `models[]`: `id` (`<source>/<model>`, stable), `model` (the name PiPiMink sends upstream), `source` (provider name
    from `providers.json`), `provider_type`, `enabled`, `avg_score`, `last_run_at`, `stale`, and `categories` with
    `score` in [0, 1], `results` (count of scored results), `judges` (the judge models that produced those results),
    `last_run_at` and `stale` per category;
  - every string the consumer may render into configuration (`id`, `model`, `source`, category names, judge names) is
    constrained by a pattern and a maximum length in the schema, and `models[]` has a maximum size; entries that do not
    conform are left out of the export and counted in the server log.
- **Pull model**: the gateway side fetches the export; PiPiMink pushes nothing and holds no gateway credentials. No
  conditional requests in v1 (the document is small; see design D3).
- **Auth**: the export always requires a caller with at least user level (a `ppm_` bearer token of a dedicated service
  user, or the admin key), independent of `REQUIRE_AUTH_FOR_CHAT` (design D2, decided-provisional).
- **Freshness**: `BENCHMARK_EXPORT_MAX_AGE` (default `168h`) marks category results older than the window as
  `stale: true`; consumers must ignore stale scores and fall back to their static default route.
- **Consumption, described generically** in `SETUP.md`: a small sync job in the operator's own deployment pulls the
  export, treats every string as data (validates against the schema, escapes for the target format, rejects
  non-conforming entries), maps `id` to the gateway's backend names and categories to the gateway's routes, writes the
  gateway's routing configuration, keeps the last good configuration when the export is unreachable or stale, and falls
  back to a static default after `max_age`. Gateway-side configuration never lives in this repository.
- Benchmark runner and scorer tests, because the export makes their output a contract.

## Capabilities

### New Capabilities

- `benchmark-export`: a versioned, authenticated, machine-readable export of benchmark results with freshness, for
  external routers and gateways.

### Modified Capabilities

None.

## Impact

- This change: planning artifacts only.
- Later implementation: `cmd/server/handlers.go` (or a new `benchmark_export_handlers.go`), `cmd/server/server.go`,
  `cmd/server/auth_middleware.go` (an exact-path rule for the export before the `/benchmarks/` prefix rule), a
  read-only query in `internal/database/database.go` (per model and category: average score, result count, distinct
  judges, latest `run_at`), `docs/schemas/benchmark-export.v1.json`, Swagger, `SETUP.md`, `.env.example`.
- Database schema: none (reads `benchmark_results` and `models`; existing indexes cover the query). HTTP API: one new
  `GET` endpoint. Environment variable names: `BENCHMARK_EXPORT_MAX_AGE` (new). `providers.json` fields: none. Docker
  image: none.

## Out of scope

- Push delivery to a gateway, gateway plugins, gateway configuration files, the sync job itself, any deployment.
- `ETag` and conditional requests (backlog, if polling cost ever matters).
- Prompt classification for the gateway (how a gateway maps a request to a category is the gateway's concern).
- Exporting model responses, prompts, routing decisions or user data.
- Changing how PiPiMink itself routes, or the leaderboard's public exposure when `REQUIRE_AUTH_FOR_CHAT=false`.
