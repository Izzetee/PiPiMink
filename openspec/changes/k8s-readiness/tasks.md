# Tasks: k8s-readiness

## 1. Configuration source

- [ ] 1.1 Add `PROVIDERS_FILE` to `config.Load` with the strictness of design D5, keep the default path and fallback;
  check: table tests in `internal/config/config_test.go` cover set-valid, set-missing, set-invalid and unset-missing
  (scenarios "Mounted providers file", "Explicit path missing", "Default path missing")
- [ ] 1.2 Make `SaveProviders` callers use the resolved providers path; check: a provider edit in a test with
  `PROVIDERS_FILE` in a temp dir changes that file and no file in the working directory
- [ ] 1.3 Environment-only start test; check: a server test without `.env` resolves a provider key from the environment
  and `GET /admin/api-keys` shows a non-empty masked value

## 2. Read-only mode and write-back

- [ ] 2.1 Add `CONFIG_READONLY` and the route wrapper of design D2 on the seven configuration-changing routes, Swagger
  `409` annotations; check: handler tests for every route listed in the "Provider and key changes rejected" and
  "Settings change rejected" scenarios assert `409`, the exact text, unchanged in-memory state and byte-identical files
  in a temp working directory
- [ ] 2.2 Reads and database-backed changes in read-only mode; check: tests for "Reads keep working" and
  "Database-backed changes unaffected"
- [ ] 2.3 `writeDotEnv` mode `0600` and in-place fallback (D7); check: tests for "File mode" and "Rename not possible"
  in `internal/config`
- [ ] 2.4 Read-only container run; check: the image started with `docker run --read-only`, `CONFIG_READONLY=true`,
  `PROVIDERS_FILE=/etc/pipimink/providers.json` and a read-only directory mount at `/etc/pipimink` against the dev
  database starts, `/readyz` prints `200`, a settings PATCH prints `409`

## 3. Versioned migrations

- [ ] 3.1 Add `github.com/pressly/goose/v3` (or the owner's D1 choice), `internal/database/migrations/` with migration 1
  as a Go migration that runs today's `InitSchema` body (D3), the advisory-lock session locker; check: `go mod tidy`
  leaves no diff, `go vet ./...` passes
- [ ] 3.2 Replace the `InitSchema` call at start with the migration runner when `DATABASE_MIGRATE_ON_START=true`, and the
  behind/ahead check when `false` (D4); check: sqlmock or live tests for "Database behind" (non-zero exit, message names
  `pipimink migrate`) and "Database ahead after a rollback" (warning, start)
- [ ] 3.3 Add the `migrate` command in `main.go`; check: against a local PostgreSQL
  (`docker compose -f docker-compose-db.yml up -d`), `go run . migrate` prints old and new version and exits `0`, a
  second run applies nothing
- [ ] 3.4 Live-database tests in `internal/database` (skipped with `-short`): fresh database, upgrade of a database built
  by the previous release's start-up code with sample rows (rows kept, `pg_dump --schema-only` equal apart from the
  version table), two concurrent runners; check: `go test ./internal/database/...` with `DATABASE_URL` to the dev
  database passes

## 4. Graceful shutdown

- [ ] 4.1 Refactor start-up into `Run(ctx)` with `http.Server{ReadHeaderTimeout: 10s}`, signal handling in `main.go`,
  `SHUTDOWN_TIMEOUT`, scheduler stop, database close, telemetry flush (D6); check: tests for "In-flight request
  completes", "Timeout reached" and "Slow client" in `cmd/server`
- [ ] 4.2 `/readyz` returns `503` once shutdown began; check: test "Probe during shutdown" (`/readyz` 503, `/healthz` 200)

## 5. Docs and final checks

- [ ] 5.1 `.env.example` (the four new names with comments, no values beyond defaults), `README.md` configuration table,
  `SETUP.md` section "Running on Kubernetes" (generic: env and Secret, mounted providers file, read-only root file system,
  probes, `pipimink migrate` job per release, `DATABASE_MIGRATE_ON_START=false`, termination grace period above
  `SHUTDOWN_TIMEOUT`, scheduled benchmarks on one replica only), `openspec/project.md` Database row, `CHANGELOG.md`
  (migration and new names called out); check: markdownlint passes and
  `grep -c 'CONFIG_READONLY\|PROVIDERS_FILE\|DATABASE_MIGRATE_ON_START\|SHUTDOWN_TIMEOUT' .env.example` prints `4`
- [ ] 5.2 `cd web/console && npm ci && npm run build`, `gofmt -l .` (empty), `go vet ./...`, `go test -short ./...`,
  `golangci-lint run` when installed, `./scripts/generate-swagger.sh` with `docs/` committed; secret grep and public
  text check print `0`; `openspec validate k8s-readiness --strict` passes

## Handoff

- Operators (including the owner's own deployment repository) set `CONFIG_READONLY`, `PROVIDERS_FILE`,
  `DATABASE_MIGRATE_ON_START` and run `pipimink migrate` per release; that deployment work happens outside this
  repository.
- The release note for the next tag must say: new table `goose_db_version`, migrations at start by default, four new
  environment variable names.
