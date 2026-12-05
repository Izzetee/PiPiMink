# Tasks: versioned-migrations

## 1. Baseline

- [x] 1.1 Add `github.com/pressly/goose/v3` (D1) and `internal/database/migrations/` with migration 1 as a
  transactional Go migration and the advisory-lock session locker; check: `go mod tidy` leaves no diff,
  `go vet ./...` passes
- [x] 1.2 Turn the `InitSchema` body into `initSchema(q execQuerier)` that returns every error (column probes,
  `ALTER TABLE`, reasoning backfill) (D2); check: sqlmock tests for the scenarios "Failed baseline is not recorded"
  (probe error and backfill error each end in a rollback and no version insert) and "Retry after a failure"

## 2. Runner and command

- [x] 2.1 Replace the `InitSchema` call at start with the migration runner when `DATABASE_MIGRATE_ON_START=true`, and the
  behind/ahead check when `false` (D3); check: sqlmock or live tests for "Database behind" (non-zero exit, message
  names `pipimink migrate`) and "Database ahead after a rollback" (warning, start)
- [x] 2.2 Add the `migrate` command in `main.go`; check: against a local PostgreSQL
  (`docker compose -f docker-compose-db.yml up -d`), `go run . migrate` prints old and new version and exits `0`, a
  second run applies nothing
- [x] 2.3 Live-database tests in `internal/database` (skipped with `-short`): fresh database, upgrade of a database built
  from a frozen `pg_dump --schema-only` fixture of the previous release's database (`testdata/`) with sample rows (rows
  kept, normalized catalog comparison equal apart from the version table), two concurrent runners; check:
  `go test ./internal/database/...` with `DATABASE_URL` to the dev database passes
  - Orchestrator run 2026-12-05 against a throwaway PostgreSQL 16: the four live tests pass; `go run . migrate`
    moved 0 to 1, a second run applied nothing; with `DATABASE_MIGRATE_ON_START=false` on an empty database the
    server exits 1 naming `pipimink migrate`

## 3. Docs and final checks

- [x] 3.1 `.env.example` (`DATABASE_MIGRATE_ON_START` with a comment), `README.md` pointer to the SETUP.md
  section (the README has no configuration table), `SETUP.md` (migrate job per release, `DATABASE_MIGRATE_ON_START=false` for replicas), `openspec/project.md` Database row,
  `CHANGELOG.md` (new table and name called out); check: markdownlint passes and
  `grep -c 'DATABASE_MIGRATE_ON_START' .env.example` prints `1`
- [x] 3.2 `cd web/console && npm ci && npm run build`, `gofmt -l .` (empty), `go vet ./...`, `go test -short ./...`,
  `golangci-lint run` when installed; secret grep and public text check print `0`;
  `openspec validate versioned-migrations --strict` passes

## Handoff

- Operators who run several replicas add a `pipimink migrate` job per release in their own deployment; that work happens
  outside this repository.
- The release note for the next tag must say: new table `goose_db_version`, migrations at start by default, new
  environment variable `DATABASE_MIGRATE_ON_START`.
