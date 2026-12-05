# Tasks: gateway-auto-routing (milestones)

Each milestone is planned as its own OpenSpec change (or implemented from this one when the owner starts it); a checkbox
closes when its PR is merged and its check holds.

## 1. M1 Benchmark correctness

- [ ] 1.1 Tests for `internal/benchmark` runner and scorer (deterministic scoring, judge parsing for the three provider
  formats, normalisation to [0, 1]); check: `go test -short ./internal/benchmark/...` passes with the new tests

## 2. M2 Export endpoint

- [ ] 2.1 Read-only aggregate query (design D6) with sqlmock tests; check: the "Scores match stored results" scenario
  passes
- [ ] 2.2 `docs/schemas/benchmark-export.v1.json`, handler, `BENCHMARK_EXPORT_MAX_AGE`, `ETag`, auth rule (design D2),
  Swagger; check: the scenarios "Schema validation", "No results yet", "Old result", "Anonymous caller",
  "Service token", "Unchanged data" and "Content check" pass as Go tests, `./scripts/generate-swagger.sh` output committed
- [ ] 2.3 Docs: `SETUP.md` section on the export and the consumer pattern of design D8 (generic, no gateway
  configuration), `.env.example` name, `CHANGELOG.md`; check: markdownlint passes and the public text check prints `0`

## 3. M3 Reference consumer (outside this repository)

- [ ] 3.1 The operator's deployment repository builds the sync job against schema v1; check: in this repository only, a
  recorded export from a test instance validates against the committed schema (a Go test fixture)

## 4. Plan checks

- [ ] 4.1 `openspec validate gateway-auto-routing --strict` passes; secret grep and public text check print `0`

## Handoff

- Owner creates the service user and its `ppm_` token in his own instance and stores it in his secret store; the token
  never enters this repository.
- Gateway-side configuration and the sync job live in the owner's deployment repository.
