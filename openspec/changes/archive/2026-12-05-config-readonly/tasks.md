# Tasks: config-readonly

## 1. Configuration source

- [x] 1.1 Add `PROVIDERS_FILE` to `config.Load` with the strictness of design D2, keep the default path and fallback;
  check: table tests in `internal/config/config_test.go` cover set-valid, set-missing, set-invalid and unset-missing
  (scenarios "Mounted providers file", "Explicit path missing", "Default path missing")
- [x] 1.2 Make `SaveProviders` callers use the resolved providers path; check: a provider edit in a test with
  `PROVIDERS_FILE` in a temp dir changes that file and no file in the working directory
- [x] 1.3 Environment-only start test; check: a server test without `.env` resolves a provider key from the environment
  and `GET /admin/api-keys` shows a non-empty masked value

## 2. Read-only mode

- [x] 2.1 Add `CONFIG_READONLY`, the route wrapper on the eight configuration-changing routes and the
  `ErrConfigReadOnly` check in the write helper (D1), Swagger `409` annotations; check: handler tests for the
  scenarios "Settings change rejected", "Every configuration-changing route rejected" (router walk) and "Write helper
  refuses" assert `409`, the exact text, unchanged in-memory state and byte-identical files in a temp working directory
- [x] 2.2 Reads and database-backed changes in read-only mode; check: tests for "Reads keep working" and
  "Database-backed changes unaffected"
- [x] 2.3 Read-only container run; check: the image started with `docker run --read-only`, `CONFIG_READONLY=true`,
  `PROVIDERS_FILE=/etc/pipimink/providers.json` and a read-only directory mount at `/etc/pipimink` against the dev
  database starts, `/readyz` prints `200`, a settings PATCH prints `409`
  - Orchestrator run 2026-12-05 (Dockerfile test step skipped locally, see ci-hardening): `/readyz` 200, settings
    PATCH 409, vault PUT 409, `GET /providers` 200 from the read-only mount

## 3. Names and masking

- [x] 3.1 `config.ValidateKeyName` (D3) in the vault `PUT`/`DELETE`, the provider `POST`/`PUT` and the
  `PUT /providers/{name}/model-configs` handlers (non-empty names only, nested `model_configs` included), Swagger `400`
  annotations; check: tests for the scenarios of requirement "Managed variable names", including every settings
  registry key and one name per deny prefix as a rejected name, `DATABASE_URL` as a model key variable through both
  provider routes, and the keyless provider
- [x] 3.2 `maskValue` per D4; check: tests for the scenarios of requirement "Masked values"

## 4. Docs and final checks

- [x] 4.1 `.env.example` (the two new names with comments, no values beyond defaults), a `README.md` pointer to `SETUP.md` (README has no configuration table),
  `SETUP.md` section "Running on a container platform" (generic: environment and secrets, mounted providers file,
  read-only root file system, probes, scheduled benchmarks on one replica only, the name rule), `CHANGELOG.md` (new
  names, `400` on reserved names called out); check: markdownlint passes and
  `grep -c 'CONFIG_READONLY\|PROVIDERS_FILE' .env.example` prints `2`
- [x] 4.2 `cd web/console && npm ci && npm run build`, `gofmt -l .` (empty), `go vet ./...`, `go test -short ./...`,
  `golangci-lint run` when installed, `./scripts/generate-swagger.sh` (a full regeneration rewrites about 800 unrelated stale lines, so only the blocks of the eight changed config routes and their definitions are committed in `docs/`, as in container-hardening); secret grep and public
  text check print `0`; `openspec validate config-readonly --strict` passes
  - Done 2026-12-05: local checks and PR #100 ci-ok green on the merged head.

## Handoff

- Operators who run PiPiMink on a container platform set `CONFIG_READONLY` and `PROVIDERS_FILE` in their own deployment;
  that work happens outside this repository.
- The release note for the next tag must name the two new environment variables and the `400` for reserved key names.
