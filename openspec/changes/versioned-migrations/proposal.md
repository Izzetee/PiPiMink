# Proposal: versioned-migrations

## Why

The schema is migrated with ad-hoc `CREATE … IF NOT EXISTS` and column probes on every start: no version, no lock between
replicas, no way to migrate once per release before rolling out several replicas. `InitSchema` also logs and swallows
some errors (column probes, the reasoning backfill), so a half-applied start goes unnoticed. This is the second of three
changes split from the former `k8s-readiness` plan.

## What Changes

- **Versioned migrations**: the schema moves to numbered migrations embedded in the binary (design D1: goose,
  decided-provisional). Migration 1 is a baseline equal to today's schema that runs in one transaction, so existing
  databases upgrade in place and a failure leaves neither schema changes nor a version row. Migrations run under a
  PostgreSQL advisory lock.
- **Errors surface**: the baseline body returns every error of a column probe, `ALTER TABLE` or the reasoning backfill
  instead of logging it.
- `DATABASE_MIGRATE_ON_START` (default `true`) runs pending migrations at start; the new command `pipimink migrate`
  runs them once and exits (for a one-off job per release). With `DATABASE_MIGRATE_ON_START=false` and a schema older
  than the binary, the start fails with a message naming `pipimink migrate`.
- Docs: `SETUP.md` (the container-platform section of `config-readonly`) gains the migrate job; `.env.example` lists the
  new name; `openspec/project.md` Database row names the migrations.

## Capabilities

### New Capabilities

- `database-migrations`: how the database schema is versioned and upgraded.

### Modified Capabilities

None.

## Impact

- Code: `main.go` (command dispatch), `internal/database/database.go` (baseline body takes a transaction and returns
  its errors), new `internal/database/migrations/`, `cmd/server/server.go` (start-up call), tests, `SETUP.md`,
  `.env.example`, `README.md` (configuration table), `openspec/project.md`, `CHANGELOG.md`.
- **Database schema**: one new bookkeeping table (`goose_db_version`); no change to existing tables. Migration 1 is
  additive and idempotent; existing installations upgrade at the next start (default) or with `pipimink migrate`.
- HTTP API: none. Environment variable names (new): `DATABASE_MIGRATE_ON_START`. `providers.json` fields: none. Docker
  image: new command `pipimink migrate`; entry point unchanged.
- New Go dependency: `github.com/pressly/goose/v3` (D1).
- Depends on `cleanup` (module path), `container-hardening` (`/readyz`) and `config-readonly` (its `SETUP.md` section;
  both edit `cmd/server/server.go`). `graceful-shutdown` follows, because both edit `main.go` and the start-up path.

## Out of scope

- Kubernetes manifests, Helm charts or any deployment.
- Moving seed data into migrations; `lib/pq` to `pgx` (backlog).
- New schema changes (each later change adds its own numbered migration).
