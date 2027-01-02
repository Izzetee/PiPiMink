# Design: gateway-auto-routing (plan only)

## Context

See proposal.md. `GET /benchmarks/leaderboard` (`cmd/server/handlers.go`) returns `{leaderboard: [{model, source,
scores, avg_score, rank}], categories, count, benchmarkJudge}` from `GetAllBenchmarkScores()` (`AVG(score)` per model,
source and category over all stored results). It follows the chat auth policy (`/benchmarks/` is a prefix rule in
`requiredLevel`, public when `REQUIRE_AUTH_FOR_CHAT=false`). `benchmark_results` has `model_name, source, category,
task_id, score, latency_ms, judge_model, response, run_at`, indexed on `(model_name, source)` and
`(model_name, source, category)`. Scores are in [0, 1] (`scorer.go`); each result stores the judge that scored it, and
the averages span every judge ever configured. Model names come from upstream providers' model lists. PiPiMink itself
feeds these scores to its meta-model as a secondary signal. The benchmark runner and scorer have no tests.

## Goals / Non-Goals

**Goals:** a contract a gateway can rely on across releases; freshness the consumer can act on; honest provenance;
least exposure; strings safe to hand to a configuration renderer.

**Non-Goals:** gateway-specific code or configuration; request classification; push delivery; conditional requests.

## Decisions

- **D1 New endpoint, leaderboard unchanged** (decided). The console keeps its endpoint; the export is a separate
  contract with its own version. Path `/benchmarks/export` (not under `/v1/`, which belongs to the OpenAI-compatible
  API). A breaking change creates `schema_version` `"2"` served with `?version=2`, while v1 stays for at least one
  release.
- **D2 Authentication always required** (owner decision Q10; decided 2026-12-05). The export is for machines and reveals the model inventory; a dedicated service user with
  a `ppm_` token (revocable, audited) is the intended caller. `requiredLevel` gets an exact-path rule
  `path == "/benchmarks/export"` → `AuthUser` placed before the `/benchmarks/` prefix rule, otherwise the prefix rule
  would make it public. The leaderboard keeps following `REQUIRE_AUTH_FOR_CHAT` and shows a similar model inventory
  anonymously in the default setting; that existing exposure is accepted here and not changed (S14). Alternative for
  D2: follow `REQUIRE_AUTH_FOR_CHAT` like the leaderboard (simpler for open lab setups, but anonymous by default).
- **D3 Pull, no conditional requests in v1** (decided). Pull keeps PiPiMink free of gateway credentials and
  gateway-specific code and works with any gateway. An `ETag` was dropped (R5): the document carries `generated_at` and
  freshness flags that change without new results, so a content hash would either change on every poll or hide a
  stale transition, and getting it right needs a clock-aware validator. The document is small (models × categories)
  and the query is one indexed aggregate; consumers compare documents themselves. Push would need per-gateway APIs,
  retries and secrets.
- **D4 Identity mapping on the consumer side** (decided). `id` = `<source>/<model>` is stable as long as the provider
  name in `providers.json` stays; the sync job maps it to gateway backend names in the operator's own deployment. A
  mapping table inside PiPiMink was rejected: it would duplicate gateway configuration in two places.
- **D5 Freshness window** (decided). `BENCHMARK_EXPORT_MAX_AGE` default `168h` (a weekly benchmark schedule plus slack).
  `stale` per category and per model, `max_age` in the document; PiPiMink does not hide stale data, the consumer
  decides.
- **D6 Source and judge provenance** (decided; changed by `benchmark-v2`). The export reads the evidence the router
  reads (`benchmark-v2` D9), joined in Go with `GetAllModels()` for `enabled`: complete categories of one yardstick
  each, own ones included, never results of the old benchmark. So it may differ from the leaderboard until everything is
  measured anew. `results` is the number of tasks; `judges` per category lists the judges whose verdicts are in that
  result, which the evidence carries: a judge of the model's own family is missing, and code-scored categories have none
  (R11). The former single top-level `judge` field was dropped, because it did not describe historical results.
- **D7 Schema file, constraints and validation** (decided). `docs/schemas/benchmark-export.v1.json` (JSON Schema
  2020-12) is hand-written and reviewed (it is a contract, not generated). Constraints (S12): `source` and category
  names `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`; `model` and judge names `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$`; `id` is
  `source` + `/` + `model` with `maxLength` 264; `models` has `maxItems` 2000 and `categories` `maxItems` 64. The
  handler validates each entry against the same patterns before it adds it and leaves non-conforming entries out (a
  log line with the count, never the value), so the document always validates. The Go test validates with
  `github.com/santhosh-tekuri/jsonschema/v6` as a test-only dependency.
- **D8 Consumer pattern** (described for operators in `SETUP.md`, decided): a scheduled job polls the export with a
  service token; it validates the document against the schema, treats every string as data, escapes it for the
  target format and rejects entries that do not conform; it maps categories to gateway routes and `id` to backends,
  ranks by category score among non-stale entries, renders the gateway's routing configuration and applies it; on an
  error or when everything is stale it keeps the last good configuration, and after `max_age` without fresh data it
  switches to the static default route. The gateway side lives in the operator's own deployment.

## Risks / Trade-offs

- [Benchmark quality becomes a routing contract] → runner and scorer tests first (M1); `judges` per category tells
  consumers which judges produced the scores.
- [Provider rename breaks `id`] → documented; renaming a provider is already a disruptive change in PiPiMink.
- [Averages over all history hide regressions] → solved by `benchmark-v2`; formerly: same semantics as today; a per-run or windowed score is a later
  `schema_version` if needed.
- [Gateway and PiPiMink disagree on categories] → `categories` lists PiPiMink's names; the mapping is explicit in the
  sync job.
- [A model with an unusual upstream name disappears from the export] → logged with a count; the pattern admits the
  name forms of the supported providers (`/`, `:`, `.`, `@`, `+`, `-`, `_`).

## Migration Plan

Additive endpoint; rollback by revert. Consumers pin `schema_version` `"1"`.

## Review round 1

| Finding | Resolution |
| --- | --- |
| R4 outside-repository work as checkboxes | fixed: M3 moved to Handoff; repository checks stay in M2 |
| R5 `ETag` semantics vs. `generated_at` and freshness | fixed by removing `ETag` from v1 (D3, proposal out of scope) |
| R11 one judge field cannot describe historical averages | fixed: `judges` per category (D6), scenario "Mixed judges" |
| S12 provider-set strings rendered into gateway config | fixed: schema patterns and limits, server-side filtering, consumer pattern (D7, D8), scenario "Non-conforming model name" |
| S14 export under the `/benchmarks/` prefix rule; leaderboard exposure | fixed: exact-path rule (D2, task 2.2b); leaderboard exposure accepted (D2) |
| S17 private-setup wording | fixed: generic wording in proposal, design and Handoff |

## PR text

Title: `docs(openspec): plan gateway-auto-routing (plan only)`

Body:

```markdown
## Description

Plan-only OpenSpec change `gateway-auto-routing`: a versioned, authenticated benchmark export (`GET /benchmarks/export`,
JSON Schema v1 with constrained strings, per-category scores, judge provenance, freshness, stable model ids) that an
external AI gateway can pull to choose models automatically; consumer pattern and fallback described generically. No
code.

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
