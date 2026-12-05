# Design: cleanup

## Context

See proposal.md. Facts from the code: `go.mod` declares `module PiPiMink` and `go 1.26.0`; imports use `PiPiMink/...`
in `main.go`, `cmd/server/`, `internal/`, `tests/` and `web/embed.go` users. CI already runs `go mod tidy` plus
`git diff --exit-code`, so the blocks are tidy in content but split by hand-written comments. `update_models.sh` uses
`${ADMIN_API_KEY:-<placeholder>}` and passes the key with `-H` on the command line. `config.LoadConfig()` is marked
deprecated and has no caller. `scripts/cleanup.sh` calls `golint` (archived upstream) and repeats checks CI runs.

## Goals / Non-Goals

**Goals:** one mechanical, reviewable diff that later changes can rebase onto; no behaviour change of the service.

**Non-Goals:** dependency swaps, Dockerfile or CI edits, guardrail paths.

## Decisions

- **D1 Module path `github.com/Izzetee/pipimink`** (owner decision Q1; decided-provisional: the recommended default,
  the owner confirms at the plan gate). Lower-case path: Go module paths are
  case-sensitive and the module proxy escapes capitals (`!i!pi!mink`), lower case avoids that while GitHub resolves the
  repository case-insensitively. Benefits: `go install github.com/Izzetee/pipimink@<tag>` works, pkg.go.dev and
  `govulncheck` report the real module, `goimports -local` and `golangci-lint` work with the default prefix rules.
  Alternative kept as option: stay on `PiPiMink` (no churn, but the module stays un-importable and tools treat it as a
  non-domain path). Done with `go mod edit -module github.com/Izzetee/pipimink` and a mechanical replace of `"PiPiMink/`
  by `"github.com/Izzetee/pipimink/`, then `gofmt -l .` and `goimports` ordering.
- **D2 Legacy `docker-compose.yml`: remove** (owner decision Q2; decided-provisional: the recommended default, the owner
  confirms at the plan gate). It duplicates `docker-compose-db.yml` plus
  `docker-compose-app.yml`, its header says it was split, and no doc or script uses it. Removing it halves the Compose
  files that `container-hardening` must edit. Alternative: keep it and edit three files later.
- **D3 Keep `gorilla/mux` and `lib/pq`** (decided). `gorilla/mux` v1.8.1 is maintained again and every route and
  `mux.Vars` call depends on it; the standard router since Go 1.22 can replace it, but that is a wide diff with no user
  value now. `lib/pq` is used only as a `database/sql` driver (no `pq.` symbol in the code), so a later move to
  `github.com/jackc/pgx/v5/stdlib` is a small driver swap; it goes to the backlog together with the migration tool
  choice in `versioned-migrations`, which must work with either driver.
- **D4 Credential via standard input** (decided). `printf 'X-API-Key: %s\n' "$ADMIN_API_KEY" | curl -H @- ...` keeps the
  key out of `ps` output and shell traces; `curl` has supported `-H @file` since 7.55. Standard input can carry only one
  of header and body: `scripts/test_chat_request.sh` already sends its JSON bodies with `--data-binary @-` from here
  documents, so its request functions first copy the body into a `mktemp` file (removed in the same function, also on
  failure), send it with `--data-binary @"$body_file"`, and pipe the auth header on standard input; without a credential
  they pass no `-H @-` at all. A process substitution (`-H @<(printf …)`) was the alternative; a temporary file is
  plainer to test with a stub `curl`.
- **D6 No `.env` sourcing in scripts** (decided). `update_models.sh` sources `.env` today. The server writes that file
  (settings and API key vault endpoints) without validating key names, so an admin-API caller could plant shell code
  that runs on the machine of whoever runs the script. The script reads `ADMIN_API_KEY` from the environment only.
- **D5 `go.mod` layout** (decided). Delete the comment lines and hand-made blocks, let `go mod tidy` write one direct and
  one indirect block.

## Risks / Trade-offs

- [Open branches and forks break on the rename] → this change goes first in the roadmap; the PR text gives the two-line
  migration (`go mod edit -module ...` and the replace).
- [Swagger output changes because of the import path] → regenerate with `./scripts/generate-swagger.sh`; the diff in
  `docs/` is expected to be empty, any difference is reviewed.
- [Someone relies on `docker compose up` with the root file] → named in the PR text and `CHANGELOG.md`; `start-stack.sh`
  is the documented path.
- [Someone relies on `update_models.sh` reading `.env`] → named in the PR text and `CHANGELOG.md`; the error message
  says to export `ADMIN_API_KEY`.

## Migration Plan

Merge, then rebase other branches. Rollback: revert the PR (no data, schema or image impact).

## PR text

Title: `chore: canonical module path, tidy go.mod, fail-closed admin script`

Body:

```markdown
## Description

Phase-2 cleanup (OpenSpec change `cleanup`): the Go module path becomes `github.com/Izzetee/pipimink`, `go.mod` is
tidied into one direct and one indirect block, `scripts/update_models.sh` fails closed without `ADMIN_API_KEY` and passes
credentials to curl on stdin (it no longer sources .env), stale files are removed (`scripts/cleanup.sh`, `config.LoadConfig()`, the legacy combined
`docker-compose.yml`) and the docs name the Go version from `go.mod`.

Migration for forks and open branches: `go mod edit -module github.com/Izzetee/pipimink` and replace `"PiPiMink/` with
`"github.com/Izzetee/pipimink/` in Go imports.

## Type of Change

- [x] Refactor (no behaviour change)
- [x] CI / tooling

## Impact

- Database schema: none
- HTTP API: none (Swagger regenerated, unchanged)
- Environment variable names: none (`update_models.sh` now requires `ADMIN_API_KEY` in the environment)
- `providers.json` fields: none
- Docker image: none

## How Was This Tested?

go test -short ./..., go vet ./..., gofmt -l ., go mod tidy (no diff), script tests with a stub curl.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| R1 header and body compete for stdin | fixed: D4, task 2.2, scenarios "Chat smoke script with a token" and "Chat smoke script without a token" |
| S5 `source .env` in `update_models.sh` | fixed: D6, task 2.1, scenario "Script ignores .env" |
