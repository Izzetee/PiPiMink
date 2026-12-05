# Tasks: container-hardening

## 1. Probes, admin key check and write-back

- [x] 1.1 Add `Ping(ctx context.Context) error` to `DatabaseInterface` and the database type, extend the mocks in
  `cmd/server/test_utils.go`; check: `go vet ./...` and `go test -short ./...` pass
- [x] 1.2 Add `cmd/server/health_handlers.go` with `GET /healthz` and `GET /readyz` (2 s ping timeout, fixed bodies), list
  both in `isPublicPath` as exact matches, skip them in `loggingMiddleware`, add Swagger annotations; compare
  `X-API-Key` with `subtle.ConstantTimeCompare` (D8); check: new tests in `cmd/server/health_handlers_test.go` cover
  every scenario of `specs/health-probes/spec.md` (database up, down, slow; `REQUIRE_AUTH_FOR_CHAT=true` with OAuth;
  body equality; no access-log line; `/healthz/x` and `/readyz/x` answer `404`), the existing auth middleware tests
  pass, and `grep -c 'apiKey == s.config.AdminAPIKey' cmd/server/auth_middleware.go` prints `0`
- [x] 1.3 Shared write helper (D5) used by `SaveProviders` and `writeDotEnv`; check: new tests in
  `internal/config` cover every scenario of `specs/config-write-back/spec.md` (the read-only-directory cases skip when
  the test runs as root; "Mode cannot be set" is a handler test with the failure injected into the helper)
- [x] 1.4 Add the generated probe blocks (`/healthz`, `/readyz`) to the existing `docs/` files; check: the `docs/` diff
  contains only the two endpoints (a full regeneration is a separate change, see design Risks)

## 2. Image

- [x] 2.1 Add `.dockerignore` (design D4); check: after a build from a tree that contains `.env`, `providers.json` and
  `providers.json.tmp`, the `docker export … | tar -t | grep -cE …` command of `specs/container-image/spec.md` prints
  `0` (names only, never file contents)
- [x] 2.2 Rewrite the Dockerfile: `--platform=$BUILDPLATFORM` stages, `golang:<go.mod minor>-alpine@sha256:…`,
  `node:22-alpine@sha256:…`, distroless `nonroot@sha256:…`, `go test ./...` in the builder, cross-compiled static
  binary, `/app` owned by `65532:65532`, `USER 65532:65532`, no `assets/` and no config copies; check: the "All bases
  pinned", "Builder matches go.mod" and "Dockerfile declares the user" scenarios pass
- [x] 2.3 Build both platforms; check: `docker buildx build --platform linux/amd64,linux/arm64 .` succeeds without push
- [x] 2.4 Run the image read-only; check: `docker run --read-only` with `DATABASE_URL` to the dev database from
  `docker-compose-db.yml` and `curl -s -o /dev/null -w '%{http_code}' localhost:8080/healthz` prints `200`, `/readyz`
  prints `200`, and `503` after the database container is stopped

## 3. Compose and docs

- [x] 3.1 `docker-compose-app.yml` (`cleanup` removed the combined `docker-compose.yml`): `user:` line with
  `PIPIMINK_UID/GID` defaults, one development-only comment per placeholder credential in `docker-compose-db.yml`; check:
  `docker compose -f docker-compose-app.yml config -q` exits `0`
- [x] 3.2 `SETUP.md`: image contents, non-root user, `PIPIMINK_UID/GID` on Linux, the probe endpoints; `README.md` only if
  it shows image usage; `CHANGELOG.md` `[Unreleased]` with the **BREAKING** note; check: markdownlint passes
- [x] 3.3 Start the documented stack; check: `./scripts/start-stack.sh` comes up, a provider edit in the console persists
  to the bind-mounted `providers.json` on the host (owner of the file unchanged), and storing an API key leaves the
  host `.env` at mode `0600`
  - Orchestrator run 2026-12-05: 2.3 buildx both platforms ok; 2.4 read-only run `/healthz` 200, `/readyz` 200, 503
    with the database stopped; 3.3 run with the same bind mounts and a throwaway database (the owner's local stack was
    not touched): provider edit persisted, host owner unchanged, `.env` mode 600 after storing a key. The Linux
    `PIPIMINK_UID/GID` variant moved to the Handoff (no Linux host).

## 4. Final checks

- [x] 4.1 `cd web/console && npm ci && npm run build`, then `gofmt -l .` (empty), `go vet ./...`, `go test -short ./...`,
  `golangci-lint run` when installed; secret grep and public text check print `0`; `openspec validate
  container-hardening --strict` passes

## Handoff

- Owner check on a Linux host (moved from task 3.4 at archive): the same bind-mount check with `PIPIMINK_UID=$(id -u) PIPIMINK_GID=$(id -g)` and files owned by that user persists the provider edit, and `stat -c %a .env` prints `600` after storing an API key - Orchestrator run 2026-12-05: 2.3 buildx both platforms ok; 2.4 read-only run `/healthz` 200, `/readyz` 200, 503 with the database stopped; 3.3 run with the same bind mounts and a throwaway database (the owner's local stack was not touched): provider edit persisted, host owner unchanged, `.env` mode 600 after storing a key. The Linux `PIPIMINK_UID/GID` variant (3.4) was not run (no Linux host).

- After the next release tag, the owner (or the `verifier` on his request) checks that the published image for both
  platforms starts as a non-root user and answers `/healthz`.
