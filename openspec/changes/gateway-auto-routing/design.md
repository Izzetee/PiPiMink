# Design: gateway-auto-routing (plan only)

## Context

See proposal.md. `GET /benchmarks/leaderboard` (`cmd/server/handlers.go`) returns `{leaderboard: [{model, source,
scores, avg_score, rank}], categories, count, benchmarkJudge}` from `GetAllBenchmarkScores()` (`AVG(score)` per model,
source and category over all stored results). It follows the chat auth policy (`/benchmarks/` is public when
`REQUIRE_AUTH_FOR_CHAT=false`). `benchmark_results` has `model_name, source, category, task_id, score, latency_ms,
judge_model, response, run_at`, indexed on `(model_name, source)` and `(model_name, source, category)`. Scores are in
[0, 1] (`scorer.go`). PiPiMink itself feeds these scores to its meta-model as a secondary signal. The benchmark runner
and scorer have no tests.

## Goals / Non-Goals

**Goals:** a contract a gateway can rely on across releases; freshness the consumer can act on; least exposure.

**Non-Goals:** gateway-specific code or configuration; request classification; push delivery.

## Decisions

- **D1 New endpoint, leaderboard unchanged** (decided). The console keeps its endpoint; the export is a separate
  contract with its own version. Path `/benchmarks/export` (not under `/v1/`, which belongs to the OpenAI-compatible
  API). A breaking change creates `schema_version` `"2"` served with `?version=2`, while v1 stays for at least one
  release.
- **D2 Authentication always required** (owner decision, recommended). The export is for machines and reveals the model
  inventory; a dedicated service user with a `ppm_` token (revocable, audited) is the intended caller. Alternative:
  follow `REQUIRE_AUTH_FOR_CHAT` like the leaderboard (simpler for open lab setups, but anonymous by default).
- **D3 Pull, not push** (decided). Pull keeps PiPiMink free of gateway credentials and gateway-specific code, works with
  any gateway, and `ETag`/`If-None-Match` makes frequent polling cheap. Push would need per-gateway APIs, retries and
  secrets.
- **D4 Identity mapping on the consumer side** (decided). `id` = `<source>/<model>` is stable as long as the provider
  name in `providers.json` stays; the sync job maps it to gateway backend names in the operator's deployment repository.
  A mapping table inside PiPiMink was rejected: it would duplicate gateway configuration in two places.
- **D5 Freshness window** (decided). `BENCHMARK_EXPORT_MAX_AGE` default `168h` (a weekly benchmark schedule plus slack).
  `stale` per category and per model, `max_age` in the document; PiPiMink does not hide stale data, the consumer
  decides.
- **D6 Query** (decided). One read-only query: `SELECT model_name, source, category, AVG(score), COUNT(*), MAX(run_at)
  ... GROUP BY model_name, source, category`, joined in Go with `GetAllModels()` for `enabled`; same averaging as the
  leaderboard and routing, so all three agree.
- **D7 Schema file and validation** (decided). `docs/schemas/benchmark-export.v1.json` (JSON Schema 2020-12) is
  hand-written and reviewed (it is a contract, not generated). The Go test validates with
  `github.com/santhosh-tekuri/jsonschema/v6` as a test-only dependency.
- **D8 Consumer pattern** (described for operators in `SETUP.md`, decided): a scheduled job polls the export with a
  service token; on `200` it maps categories to gateway routes and `id` to backends, ranks by category score among
  non-stale entries, renders the gateway's routing configuration and applies it; on `304` it does nothing; on error or
  when everything is stale it keeps the last good configuration, and after `max_age` without fresh data it switches to
  the static default route. The gateway side lives in the operator's deployment repository.

## Risks / Trade-offs

- [Benchmark quality becomes a routing contract] → runner and scorer tests first (M1); the judge model is part of the
  document so consumers can tell which judge produced the scores.
- [Provider rename breaks `id`] → documented; renaming a provider is already a disruptive change in PiPiMink.
- [Averages over all history hide regressions] → same semantics as today; a per-run or windowed score is a later
  `schema_version` if needed.
- [Gateway and PiPiMink disagree on categories] → `categories` lists PiPiMink's names; the mapping is explicit in the
  sync job.

## Migration Plan

Additive endpoint; rollback by revert. Consumers pin `schema_version` `"1"`.

## PR text

Title: `docs(openspec): plan gateway-auto-routing (plan only)`

Body:

```markdown
## Description

Plan-only OpenSpec change `gateway-auto-routing`: a versioned, authenticated benchmark export (`GET /benchmarks/export`,
JSON Schema v1, per-category scores, freshness, stable model ids, ETag) that an external AI gateway can pull to choose
models automatically; consumer pattern and fallback described generically. No code.

## Type of Change

- [x] Documentation

## Impact

- Database schema: none
- HTTP API: none in this PR (planned: one new GET endpoint)
- Environment variable names: none in this PR (planned: BENCHMARK_EXPORT_MAX_AGE)
- providers.json fields: none
- Docker image: none

## How Was This Tested?

openspec validate gateway-auto-routing --strict; markdownlint.
```
