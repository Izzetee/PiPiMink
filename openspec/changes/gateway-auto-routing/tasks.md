# Tasks: gateway-auto-routing (milestones)

Each milestone is planned as its own OpenSpec change (or implemented from this one when the owner starts it); a checkbox
closes when its PR is merged and its check holds. Only work inside this repository is a checkbox.

## 1. M1 Benchmark correctness

- [ ] 1.1 Tests for `internal/benchmark` runner and scorer (deterministic scoring, judge parsing for the three provider
  formats, normalisation to [0, 1]); check: `go test -short ./internal/benchmark/...` passes with the new tests

## 2. M2 Export endpoint

- [ ] 2.1 Read-only aggregate query with distinct judges (design D6) and sqlmock tests; check: the scenarios "Scores
  match stored results" and "Mixed judges" pass
- [ ] 2.2 `docs/schemas/benchmark-export.v1.json` with the constraints of D7, handler with entry filtering,
  `BENCHMARK_EXPORT_MAX_AGE`, the exact-path auth rule `path == "/benchmarks/export"` before the `/benchmarks/` prefix
  rule in `requiredLevel` (D2), Swagger; check: the scenarios "Schema validation", "No results yet", "Old result",
  "Non-conforming model name", "Anonymous caller", "Service token" and "Content check" pass as Go tests (the schema
  test also validates a committed synthetic fixture `docs/schemas/testdata/benchmark-export.v1.example.json`), and
  `./scripts/generate-swagger.sh` output is committed
- [ ] 2.3 Docs: `SETUP.md` section on the export and the consumer pattern of design D8 (generic, no gateway
  configuration), `.env.example` name, `CHANGELOG.md`; check: markdownlint passes and the public text check prints `0`

## 3. Plan checks

- [ ] 3.1 `openspec validate gateway-auto-routing --strict` passes; secret grep and public text check print `0`

## Handoff

- An operator who wants gateway routing creates a service user and its `ppm_` token in their own instance and keeps
  the token in their own secret store; the token never enters this repository.
- The sync job and the gateway-side configuration (milestone M3, the reference consumer) are built against schema v1 in
  the operator's own deployment, outside this repository; the team does not build or run them.
