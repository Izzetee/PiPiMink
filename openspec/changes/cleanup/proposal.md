# Proposal: cleanup

## Why

Small debts make every later phase-2 change noisier: the Go module path `PiPiMink` is not the repository path, `go.mod`
has five hand-labelled `require` blocks, `scripts/update_models.sh` falls back to a built-in placeholder admin key, and a
few files and docs are stale (Go 1.25 in the docs while `go.mod` says 1.26, an unused deprecated function, a duplicate
Compose file, a lint helper that calls the archived `golint`). This change runs first because the module rename touches
every Go import and would conflict with any parallel branch.

## What Changes

- Module path `PiPiMink` becomes `github.com/Izzetee/pipimink`; every import, `main.go` and the Swagger import follow.
  The binary, the image and the API do not change.
- `go.mod` is rewritten into one direct and one indirect `require` block; `go mod tidy` leaves it unchanged.
- `scripts/update_models.sh` fails closed: without `ADMIN_API_KEY` in the environment it prints an error naming the
  variable, exits non-zero and sends no request. It no longer sources `.env` (that file is written by the server, so
  sourcing it would run whatever an admin-API caller stored there). It passes the key to `curl` on standard input, never
  as a command-line argument. `scripts/test_chat_request.sh` passes its optional credential the same way and reads each
  request body from a temporary file, because standard input now carries the header.
- Removed (named deletions): `scripts/cleanup.sh` (superseded by the checks in `CONTRIBUTING.md` and CI),
  `config.LoadConfig()` (deprecated, no caller) and the legacy combined `docker-compose.yml` (design D2; its own header
  says it was split; `scripts/start-stack.sh` uses the split files).
- Docs: `SETUP.md` and `CONTRIBUTING.md` name the Go version from `go.mod`; the helper-script table drops `cleanup.sh`
  and marks `release-check.sh` as a local, untracked helper; `SECURITY.md` names the remaining Compose files.
- Decision recorded, no code: keep `gorilla/mux` and `lib/pq` now; moving to `pgx` and to the standard `net/http` router
  goes to the backlog (roadmap in `openspec/project.md`).

## Capabilities

### New Capabilities

- `go-module`: the public Go module identity of PiPiMink (`go install`, imports by other modules).
- `admin-scripts`: behaviour of the helper scripts in `scripts/` that call the admin API.

### Modified Capabilities

None.

## Impact

- Code: every `.go` file with a `PiPiMink/...` import (mechanical), `go.mod`, `internal/config/config.go`,
  `scripts/update_models.sh`, `scripts/test_chat_request.sh`, `SETUP.md`, `CONTRIBUTING.md`, `SECURITY.md`,
  `CHANGELOG.md`.
- Database schema: none. HTTP API: none (Swagger regenerated, expected byte-identical). Environment variable names: none
  new; `update_models.sh` now requires `ADMIN_API_KEY`. `providers.json` fields: none. Docker image: none (same binary
  name and entry point).
- **BREAKING (contributors only)**: forks and open branches must rewrite `PiPiMink/` imports
  (`go mod edit -module` plus a mechanical replace); `./scripts/update_models.sh` without `ADMIN_API_KEY` in the
  environment now stops instead of using the placeholder, and it no longer reads `.env` (export the variable in the
  shell instead).
- No guardrail path is touched (`AGENTS.md` still lists `scripts/cleanup.sh`; `ci-hardening` fixes that table because it
  edits `AGENTS.md` anyway).

## Out of scope

- Replacing `lib/pq` with `pgx` or `gorilla/mux` with `net/http` routing (backlog).
- Removing `joho/godotenv` (still used for `.env`; `config-readonly` makes write-back optional).
- Any change to the Dockerfile, CI or `.github/` (later changes).
