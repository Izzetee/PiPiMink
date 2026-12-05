# Proposal: container-hardening

## Why

The image is the way most operators run PiPiMink, and today it has four problems: the Go builder (`golang:1.25-alpine`)
is older than the `go 1.26.0` line of `go.mod`; there is no `.dockerignore` and the final stage copies `.env*` and
`providers.json*`, so an image built in a working tree with real keys contains them; the process runs as root on
`alpine:latest`; and no base image is pinned. There is also no liveness or readiness endpoint for an orchestrator
(`/admin/status` is a setup-wizard endpoint, `/metrics` says nothing about the database).

## What Changes

- Dockerfile: Go builder from the `go` line of `go.mod`, all `FROM` lines `tag@digest` (multi-arch index digests), the
  frontend and Go stages run on the build platform and cross-compile for `linux/amd64` and `linux/arm64` (no QEMU for
  the Go build or the tests), `go test ./...` still runs during the build.
- **BREAKING**: the image no longer contains `.env`, `providers.json` or `providers.example.json`; configuration comes
  from the environment and mounted files at run time (as the Compose files already do).
- New `.dockerignore`: `.git`, `.env*`, `providers.json`, `.plans/`, `.pi/`, `openspec/`, `node_modules/`,
  `web/console/dist/`, `pgdata/`, `*.local.*` and other non-build files.
- Runtime stage: distroless static `nonroot` image (owner decision D1, recommended) running as UID/GID `65532`; only the
  binary is copied (the console and Swagger are embedded); `/app` is owned by the runtime user so the existing
  write-back to bind-mounted files keeps working. The unused `assets/` copy is dropped (README images only).
- New public endpoints `GET /healthz` (liveness, no dependencies) and `GET /readyz` (readiness, database ping with a short
  timeout); both skip authentication and the access log.
- Compose files: the placeholder credentials are labelled development-only in one place each, the app service gets
  `user: "${PIPIMINK_UID:-65532}:${PIPIMINK_GID:-65532}"` so a Linux host can match the owner of the bind-mounted
  `.env` and `providers.json`; `SETUP.md` explains it.

## Capabilities

### New Capabilities

- `container-image`: what the published image contains, which user it runs as, which platforms it supports.
- `health-probes`: liveness and readiness endpoints for orchestrators and load balancers.

### Modified Capabilities

None.

## Impact

- Code: `Dockerfile`, new `.dockerignore`, `cmd/server/server.go` (routes), new `cmd/server/health_handlers.go` with
  tests, `cmd/server/auth_middleware.go` (`isPublicPath`), `cmd/server/interfaces.go` (a `Ping` method on
  `DatabaseInterface`), `internal/database/database.go`, `docker-compose-app.yml`, `docker-compose-db.yml`,
  `SETUP.md`, `README.md` (if it shows a `docker run`), `CHANGELOG.md`.
- Database schema: none. HTTP API: two new public `GET` endpoints, Swagger regenerated. Environment variable names:
  `PIPIMINK_UID`, `PIPIMINK_GID` (Compose interpolation only, optional). `providers.json` fields: none.
- Docker image: **BREAKING** as above; new base and user; size shrinks. Operators who baked a `.env` into a self-built
  image must mount it or pass the variables. Operators who bind-mount config on Linux may need `PIPIMINK_UID/GID`.
- No guardrail path is touched. CI does not yet build the image on pull requests; `ci-hardening` adds that.

## Out of scope

- CI image build, Trivy, SBOM, signing (`ci-hardening`).
- Read-only configuration mode, migrations, graceful shutdown (`k8s-readiness`).
- A Docker `HEALTHCHECK` instruction (distroless has no shell or HTTP client; orchestrators use the HTTP probes).
- The Authentik Compose file (`user: root` there is the upstream recommendation for its worker).
