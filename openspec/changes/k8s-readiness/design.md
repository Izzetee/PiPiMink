# Design: k8s-readiness

## Context

See proposal.md. Facts from the code:

- `config.Load()` loads `.env` from the working directory if present (`godotenv.Load`, which does not override variables
  already set), then reads `providers.json` from the working directory; a missing or invalid file yields the built-in
  OpenAI default. Provider keys come from `os.Getenv(api_key_env)`.
- Write-back: `PATCH /admin/settings` and `PUT/DELETE /admin/api-keys/{name}` call `config.PatchDotEnv` /
  `RemoveDotEnvKey` (temp file, mode `0644`, rename, no fallback); provider CRUD, toggle and model configs mutate
  `s.config.Providers` and call `config.SaveProviders` (temp file, rename, in-place fallback).
- Schema: `database.InitSchema()` runs on every start: `CREATE TABLE IF NOT EXISTS`, column probes plus `ALTER TABLE`, a
  one-time reasoning backfill in Go, indexes. No version table, no lock.
- Lifecycle: `server.Start()` seeds defaults, loads models, starts the benchmark scheduler goroutine (`for range
  ticker.C`) and calls `http.ListenAndServe`; telemetry is flushed by a `defer` that never runs on a signal.

## Goals / Non-Goals

**Goals:** run with a read-only root file system and a read-only config mount; safe multi-replica start; one migration
run per release possible; clean rolling updates; zero change for today's Compose users.

**Non-Goals:** manifests or charts, config in the database, leader election.

## Decisions

- **D1 Migration tool: goose** (owner decision, recommended). `github.com/pressly/goose/v3` with its `Provider` API,
  migrations embedded via `embed.FS`, `lock.NewPostgresSessionLocker()` (advisory lock) for concurrent replicas, works on
  `database/sql` with `lib/pq` today and `pgx` later, and supports Go migrations, which the baseline needs (D3).
  Alternative: `golang-migrate/migrate/v4` (also advisory-locked, SQL-only up/down pairs, a dirty-state flag that needs
  manual repair after a failed migration, and its postgres driver pins its own driver choice). Both are additive to the
  schema; goose adds the table `goose_db_version`.
- **D2 Read-only mode rejects writes** (decided). A route wrapper `s.requireWritableConfig(h)` applied in `setupRoutes`
  to the seven configuration-changing routes answers `409` before any in-memory mutation. Applying changes in memory only
  was rejected: replicas would diverge and lose the change at restart.
- **D3 Baseline = today's code as migration 1** (decided). Migration 1 is a Go migration that runs the existing,
  idempotent `InitSchema` body (including the reasoning backfill) inside the migration; it is a no-op on an up-to-date
  database and upgrades any older one exactly as a start does today. New schema changes from migration 2 on are SQL
  files. This keeps the first diff small and makes "fresh equals upgraded" true by construction; a test still proves it
  against a database built by the previous release.
- **D4 When migrations run** (decided). `DATABASE_MIGRATE_ON_START=true` (default) migrates before serving, under the
  lock. `pipimink migrate` (first argument of the binary, no flag library) migrates and exits, for a one-off job or a
  pre-upgrade hook per release; replicas then run with `DATABASE_MIGRATE_ON_START=false` and refuse to start while the
  database is behind. A database ahead of the binary (rollback) is accepted with a warning, because migrations stay
  additive and backward compatible (`AGENTS.md`).
- **D5 `PROVIDERS_FILE` strictness** (decided). Unset: today's fallback. Set: missing or invalid is fatal, because an
  operator who points to a file expects it to be used; silently routing with a default provider would be worse.
- **D6 Shutdown** (decided). `main` uses `signal.NotifyContext(ctx, SIGTERM, SIGINT)`; `server.Run(ctx)` owns an
  `http.Server{ReadHeaderTimeout: 10s}`. On cancel: set the not-ready flag (atomic) read by `/readyz`, call
  `Shutdown(ctx with SHUTDOWN_TIMEOUT)`, then `Close()` for stragglers, stop the scheduler (its loop selects on
  `ctx.Done()`), close the database, flush telemetry, return `nil` (exit `0`). Running background tag or benchmark jobs
  are abandoned; they can be re-run from the console. Default `25s` stays under the usual 30 s termination grace
  period.
- **D7 `.env` write mode and fallback** (decided). `writeDotEnv` writes `0600` and reuses the in-place fallback of
  `SaveProviders` when the rename fails (single-file bind mount, as in `docker-compose-app.yml`).

## Risks / Trade-offs

- [Baseline misses an old schema variant] → the upgrade test starts from a database created by the previous release's
  code with sample rows; `pg_dump --schema-only` comparison (task 3.4).
- [Several replicas run scheduled benchmarks] → documented: enable `BENCHMARK_SCHEDULE_ENABLED` on one replica only;
  a lock for scheduled runs is backlog.
- [Seeding at start races between replicas] → the seed functions insert only into empty tables; a duplicate-key error is
  logged as a warning today and stays harmless; moving seeds into migrations is backlog.
- [Change size] → four parts in one change; tasks are grouped so review can follow them; if the plan review finds it too
  large, split after group 2 into `config-readonly` and `versioned-migrations` (same specs, two PRs).
- [Console shows a raw `409` text] → accepted until the follow-up console change; the text names the variable.

## Migration Plan

Upgrade: deploy the new image. Default settings migrate at start under the lock (Compose users notice nothing but a new
table). Cluster operators: run `pipimink migrate` as a one-off job per release, set `DATABASE_MIGRATE_ON_START=false`,
`CONFIG_READONLY=true`, `PROVIDERS_FILE` to the mounted file, keys from a Secret. Rollback: run the previous image; the
extra table and versions are ignored by it (it still runs its idempotent start-up schema code).

## PR text

Title: `feat: read-only config mode, providers file path, versioned migrations, graceful shutdown`

Body:

```markdown
## Description

OpenSpec change `k8s-readiness`: PiPiMink can run with a read-only file system and externally managed configuration.
CONFIG_READONLY=true turns off all writes to .env and the providers file (config-changing endpoints answer 409),
PROVIDERS_FILE points to a mounted providers file, the schema is versioned with goose (baseline = today's schema,
advisory-locked, `pipimink migrate` for one-off jobs, DATABASE_MIGRATE_ON_START to skip at start), and SIGTERM drains
in-flight requests within SHUTDOWN_TIMEOUT while /readyz reports 503. .env is now written with mode 0600.

## Type of Change

- [x] New feature

## Impact

- Database schema: new bookkeeping table goose_db_version; existing tables unchanged; applied at the next start or with
  `pipimink migrate`
- HTTP API: config-changing endpoints may return 409 in read-only mode (Swagger updated)
- Environment variable names: CONFIG_READONLY, PROVIDERS_FILE, DATABASE_MIGRATE_ON_START, SHUTDOWN_TIMEOUT (new)
- providers.json fields: none
- Docker image: new command `pipimink migrate`

## How Was This Tested?

go test -short ./...; go test ./... against a local PostgreSQL (migration upgrade, concurrency, schema equality);
docker run --read-only with CONFIG_READONLY=true; SIGTERM drain test.
```
