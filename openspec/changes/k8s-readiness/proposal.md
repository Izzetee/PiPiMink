# Proposal: k8s-readiness

## Why

PiPiMink should run on a container platform such as a Kubernetes homelab without patches: configuration from the
environment, provider definitions from a mounted read-only file, keys from a Secret, several replicas against one
database, and rolling updates. Today the service writes `.env` and `providers.json` back from the console (it fails on a
read-only file system), reads `providers.json` only from the working directory, migrates the schema with ad-hoc
`CREATE … IF NOT EXISTS` and column probes on every start (no version, no lock between replicas), and stops abruptly on
`SIGTERM` (`http.ListenAndServe`, no drain). The deployment itself lives in the operator's own deployment repository and
is not part of this change.

## What Changes

- **Read-only configuration mode**: with `CONFIG_READONLY=true` the service never writes `.env` or the providers file.
  The configuration-changing endpoints (settings, API key vault, provider CRUD, provider toggle, model configs) answer
  `409 Conflict` with the text `configuration is read-only (CONFIG_READONLY=true)`; reads keep working. Default `false`
  keeps today's behaviour.
- **Providers file path**: `PROVIDERS_FILE` names the providers JSON file (default `providers.json` in the working
  directory). When it is set explicitly and the file is missing or invalid, the start fails with a clear error instead of
  falling back to the built-in OpenAI default.
- **Write-back hygiene** (default mode): `.env` is written with mode `0600` and, like `providers.json` today, falls back to
  an in-place write when the atomic rename fails on a single-file bind mount.
- **Versioned migrations**: the schema moves to numbered SQL migrations embedded in the binary (owner decision D1:
  goose, recommended). Migration 1 is an idempotent baseline equal to today's schema, so existing databases upgrade in
  place. Migrations run under a PostgreSQL advisory lock. `DATABASE_MIGRATE_ON_START` (default `true`) runs them at
  start; the new command `pipimink migrate` runs them once and exits (for a one-off job per release). With
  `DATABASE_MIGRATE_ON_START=false` and a schema older than the binary, the start fails with a message naming
  `pipimink migrate`.
- **Graceful shutdown**: on `SIGTERM` or `SIGINT` the service marks itself not ready (`/readyz` answers `503`), stops
  accepting connections, lets in-flight requests finish within `SHUTDOWN_TIMEOUT` (default `25s`), stops the benchmark
  scheduler, closes the database and flushes telemetry, then exits `0`. The HTTP server gets header-read timeouts.
- Docs: `SETUP.md` gains a "Running on Kubernetes" section (generic: env, Secret, mounted providers file, read-only root
  file system, probes, migrate job, termination grace period); `.env.example` lists the new names.

## Capabilities

### New Capabilities

- `runtime-configuration`: where configuration comes from at run time and whether the service may write it back.
- `database-migrations`: how the database schema is versioned and upgraded.
- `server-lifecycle`: start-up and shutdown behaviour of the service process.

### Modified Capabilities

None (the `/readyz` shutdown behaviour is added under `server-lifecycle`, because `health-probes` from
`container-hardening` is not archived yet).

## Impact

- Code: `internal/config/config.go`, `internal/config/dotenv.go`, `cmd/server/settings_handlers.go`,
  `cmd/server/apikeys_handlers.go`, `cmd/server/providers.go`, `cmd/server/server.go`, `cmd/server/health_handlers.go`,
  `main.go` (command dispatch), `internal/database/database.go`, new `internal/database/migrations/` (SQL files and a
  Go baseline step), tests in each package, `SETUP.md`, `.env.example`, `README.md` (configuration table),
  `openspec/project.md` (Database row), `CHANGELOG.md`.
- **Database schema**: one new bookkeeping table (`goose_db_version` with D1); no change to existing tables. Migration 1
  is additive and idempotent; existing installations upgrade at the next start (default) or with `pipimink migrate`.
- HTTP API: no new endpoint; the configuration-changing endpoints can return `409` in read-only mode (Swagger
  annotations updated). Environment variable names (new): `CONFIG_READONLY`, `PROVIDERS_FILE`,
  `DATABASE_MIGRATE_ON_START`, `SHUTDOWN_TIMEOUT`. `providers.json` fields: none. Docker image: new command
  `pipimink migrate`; entry point unchanged.
- New Go dependency: `github.com/pressly/goose/v3` (D1).
- Depends on `container-hardening` (`/readyz`) and `cleanup` (module path).

## Out of scope

- Kubernetes manifests, Helm charts, Kustomize or any deployment (the operator's deployment repository does that).
- Storing settings or API keys in the database instead of files (backlog `config-in-db`).
- A console banner or disabled controls for read-only mode (console UI change, needs a `design-iteration` first; until
  then the console shows the API error text).
- `*_FILE` variants for secrets, `lib/pq` to `pgx` (backlog).
