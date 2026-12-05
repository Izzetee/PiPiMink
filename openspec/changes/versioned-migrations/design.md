# Design: versioned-migrations

## Context

See proposal.md. `database.InitSchema()` runs on every start: `CREATE TABLE IF NOT EXISTS`, column probes plus
`ALTER TABLE`, a one-time reasoning backfill in Go (`MigrateExistingModelsReasoning`, run only when the `has_reasoning`
column is added), indexes. A failing column probe is logged and skipped (`internal/database/database.go`, around the
`enabled`, `updated_at` and `has_reasoning` probes), and a failing backfill is logged as a warning; the next start sees
the column and never re-runs the backfill. No version table, no lock. All statements run on the `*sql.DB`.

## Goals / Non-Goals

**Goals:** safe multi-replica start; one migration run per release possible; a failed baseline is never recorded as
done; zero change for today's Compose users.

**Non-Goals:** new schema changes, seeds in migrations, a driver change.

## Decisions

- **D1 Migration tool: goose** (owner decision Q8; decided-provisional: the recommended default, the owner confirms at
  the plan gate). `github.com/pressly/goose/v3` with its `Provider` API, migrations embedded via `embed.FS`,
  `lock.NewPostgresSessionLocker()` (advisory lock) for concurrent replicas, works on `database/sql` with `lib/pq` today
  and `pgx` later, and supports Go migrations with a transaction, which the baseline needs (D2). Alternative:
  `golang-migrate/migrate/v4` (also advisory-locked, SQL-only up/down pairs, a dirty-state flag that needs manual repair
  after a failed migration). Both are additive to the schema; goose adds the table `goose_db_version`.
- **D2 Baseline = today's code as one transactional Go migration** (decided). The body of `InitSchema` (including the
  reasoning backfill) becomes `initSchema(q execQuerier)` over a small interface that both `*sql.DB` and `*sql.Tx`
  satisfy (`Exec`, `Query`, `QueryRow`), and every error it meets is returned, not logged. Migration 1 calls it through
  goose's transactional Go migration (`RunTx`). PostgreSQL DDL is transactional, so on any error the `ALTER TABLE`, the
  backfill and the version row roll back together and a retry starts from the same state; this closes the gap where a
  column was added but its backfill never ran. The body stays idempotent, so it is a no-op on an up-to-date database.
  New schema changes from migration 2 on are SQL files.
- **D3 When migrations run** (decided). `DATABASE_MIGRATE_ON_START=true` (default) migrates before serving, under the
  lock. `pipimink migrate` (first argument of the binary, no flag library) migrates and exits, for a one-off job or a
  pre-upgrade hook per release; replicas then run with `DATABASE_MIGRATE_ON_START=false` and refuse to start while the
  database is behind. A database ahead of the binary (rollback) is accepted with a warning, because migrations stay
  additive and backward compatible (`AGENTS.md`).

## Risks / Trade-offs

- [Baseline misses an old schema variant] → the upgrade test starts from a database created by the previous release's
  code with sample rows; `pg_dump --schema-only` comparison (task 2.3).
- [A start that tolerated an error before now fails] → intended: the error was hidden data damage; the log names the
  statement, and the transaction leaves the database as it was.
- [Long transaction on a large `models` table during the backfill] → the backfill touches only rows of the `models`
  table (a few hundred at most); accepted.
- [Seeding at start races between replicas] → the seed functions insert only into empty tables; a duplicate-key error is
  logged as a warning today and stays harmless; moving seeds into migrations is backlog.

## Migration Plan

Upgrade: deploy the new image. Default settings migrate at start under the lock (Compose users notice nothing but a new
table). Container-platform operators run `pipimink migrate` as a one-off job per release and set
`DATABASE_MIGRATE_ON_START=false`. Rollback: run the previous image; the extra table is ignored by it (it still runs its
idempotent start-up schema code).

## Review round 1

| Finding | Resolution |
| --- | --- |
| R3 baseline can record success despite swallowed errors | fixed: D2 (errors returned, one transaction), scenarios "Failed baseline is not recorded" and "Retry after a failure", task 1.2 |
| R9 split | fixed: this change is the migration part of the former `k8s-readiness` |

## PR text

Title: `feat(db): versioned migrations with goose, pipimink migrate`

Body:

```markdown
## Description

OpenSpec change `versioned-migrations`: the schema is versioned with goose. Migration 1 is today's start-up schema code
as one transactional baseline (errors that were logged and skipped now fail the migration and roll back), migrations
run under an advisory lock, `pipimink migrate` runs them as a one-off job, and DATABASE_MIGRATE_ON_START=false skips
them at start and refuses to start while the database is behind.

## Type of Change

- [x] New feature

## Impact

- Database schema: new bookkeeping table goose_db_version; existing tables unchanged; applied at the next start or with
  `pipimink migrate`
- HTTP API: none
- Environment variable names: DATABASE_MIGRATE_ON_START (new)
- providers.json fields: none
- Docker image: new command `pipimink migrate`

## How Was This Tested?

go test -short ./... (sqlmock: failure rolls back, retry applies); go test ./internal/database/... against a local
PostgreSQL (fresh, upgrade from the previous release, concurrent runners, schema equality).
```
