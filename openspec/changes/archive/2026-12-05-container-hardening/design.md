# Design: container-hardening

## Context

See proposal.md. Current Dockerfile: `node:22-alpine` builds the console, `golang:1.25-alpine` runs `apk add git`,
`go mod download`, `COPY . .`, `go test -v ./...` and `CGO_ENABLED=0 go build`; the final `alpine:latest` stage copies
the binary, `.env*`, `providers.example.json`, `providers.json*` and `assets/`. The release workflow builds
`linux/amd64,linux/arm64` with QEMU, so today the arm64 Go build and its tests run emulated. Config write-back
(`config.SaveProviders`, `config.PatchDotEnv`) writes `<file>.tmp` next to the target in the working directory `/app`
and falls back to an in-place write for `providers.json` on a single-file bind mount. Unknown paths default to admin
auth in `authMiddleware`, so new probe paths must be listed in `isPublicPath`.

## Goals / Non-Goals

**Goals:** no secret can reach an image layer; non-root; reproducible bases; probes; keep both release platforms; no
change for an operator who runs the documented Compose stack beyond the optional UID/GID on Linux.

**Non-Goals:** read-only config mode, a CI image build, image signing.

## Decisions

- **D1 Runtime base: distroless static `nonroot`** (owner decision Q3; decided 2026-12-05). `gcr.io/distroless/static-debian<N>:nonroot`
  (current Debian release at implementation time) carries CA certificates, tzdata and `/etc/passwd` with UID 65532, no
  shell and no package manager: fewer scanner findings and a smaller attack surface; the binary is static
  (`CGO_ENABLED=0`). Alternative: `alpine:<version>@digest` with `adduser -u 65532` (keeps a shell for
  `docker exec` debugging, more CVE noise). The Dockerfile still states `USER 65532:65532` explicitly so the spec check
  does not depend on the base's default.
- **D2 Cross-compile on the build platform** (decided). `FROM --platform=$BUILDPLATFORM` for the node and Go stages,
  `GOOS=$TARGETOS GOARCH=$TARGETARCH` for `go build`; `go test ./...` runs once natively. The console `dist/` is
  platform-independent. This makes the PR build of both platforms in `ci-hardening` cheap and removes QEMU from the Go
  path of the release build.
- **D3 Pins** (decided). `node:22-alpine@sha256:…`, `golang:1.26-alpine@sha256:…` (minor from `go.mod`), distroless
  `…:nonroot@sha256:…`; the digest is the multi-arch index digest from `docker buildx imagetools inspect <tag>`. Renovate
  (`renovate` change) keeps them current; it groups the `golang` tag with the `go` line.
- **D4 `.dockerignore` instead of copy rules** (decided). The ignore file is the single guard: it excludes `.env*`,
  `providers*.json*` (the write-back leaves `providers.json.tmp`, operators keep backups), `.git`, `.plans/`, `.pi/`, `openspec/`, `node_modules/`, `web/console/dist/`, `pgdata/`,
  `pgadmin_data/`, `*.local.*`, `docker-compose*.yml`, `*.md` except what the build needs (none). The final stage copies
  only `/out/pipimink`. `apk add git` goes away (modules come from the proxy; no `.git` in the context, `-buildvcs=false`
  avoids the VCS stamp warning).
- **D5 `/app` owned by the runtime user, in-place fallback for other UIDs** (decided). An empty `/app` is copied with
  `--chown=65532:65532` so the temp-file-plus-rename write-back works for the default user. An operator who sets
  `PIPIMINK_UID` (D7) runs as a UID that cannot create files in `/app`; today `SaveProviders` fails at the temp file
  before its in-place fallback and `writeDotEnv` has no fallback at all. Both move onto one helper in `internal/config`
  (`writeFileReplacing(path, data, mode)`): temp file plus rename; when the temp file cannot be created or the rename
  fails, write the existing target in place (`O_WRONLY|O_TRUNC`, no create). The temp file is created by
  `os.CreateTemp` (mode `0600`) and set to the target mode before the rename. Before an in-place write the helper calls
  `os.Chmod(path, mode)` first, because `os.WriteFile` sets the mode on create only; for `.env` (`0600`, it holds keys;
  S20, R14) a failed `Chmod` returns an error before the file is opened, so the content stays unchanged and the request
  answers `500`. The providers file keeps `0644` for new files (names only) and is not chmodded on an in-place write:
  its existing mode stays. The fallback runs only for errors that mean "cannot create a file here" (permission denied,
  read-only filesystem, `EBUSY`); any other temp-file error (disk full, I/O) is returned. Making
  `/app` world-writable was rejected (any process in the container could replace the files).
- **D8 Constant-time admin key check** (decided). `identifyCaller` compares `X-API-Key` with
  `subtle.ConstantTimeCompare` instead of `==`; the file is touched for `isPublicPath` anyway.
- **D6 Probes** (decided). `/healthz` returns a constant; `/readyz` calls a new `DatabaseInterface.Ping(ctx)`
  (`PingContext` on the embedded `*sql.DB`) with a 2 s timeout. Both are added to `isPublicPath` as exact matches
  (`path == "/healthz"`, never a prefix) and skipped in
  `loggingMiddleware`; they stay in the metrics middleware (cheap, useful). Paths follow the Kubernetes convention; no
  `/livez` alias.
- **D7 Compose UID/GID** (decided). On macOS Docker Desktop bind mounts ignore ownership; on Linux a non-root container
  cannot write a host file owned by another UID. `user: "${PIPIMINK_UID:-65532}:${PIPIMINK_GID:-65532}"` lets the
  operator set `PIPIMINK_UID=$(id -u)` and `PIPIMINK_GID=$(id -g)` in the shell or the Compose `.env`; `SETUP.md`
  documents it. These are not secrets.

## Risks / Trade-offs

- [Operators lose a baked-in `.env`] → **BREAKING** note in `CHANGELOG.md` and the PR text; the documented Compose files
  already mount the files.
- [No shell in the image] → debugging via `docker run --rm -it --entrypoint` is no longer possible; logs, `/metrics` and
  the probes remain. D1 names alpine as the alternative.
- [Write-back fails on Linux bind mounts] → D7 plus the in-place fallback of D5 and a line in `SETUP.md`;
  `config-readonly` adds the read-only mode for clusters.
- [In-place write is not atomic] → only used when the atomic path is impossible, as `SaveProviders` already does for
  single-file bind mounts; a crash mid-write can truncate the file, the operator's copy on the host is the backup.
- [Unauthenticated `/readyz` triggers a database ping] → accepted: `PingContext` on a pooled connection is cheap and the
  endpoint has no input; caching the result for about 1 s is backlog if load ever shows up (S16). The pool has no
  connection limit today, so a request flood can exhaust PostgreSQL connections; a pool limit is backlog.
- [Swagger docs are about 1000 lines stale] → task 1.4 adds only the two probe blocks to the existing `docs/` files; a
  full regeneration is a separate change.
- [Digest pins go stale] → Renovate digest updates (`renovate`).

## Migration Plan

Merge; the next release tag publishes the new image. Operators pull, keep mounting `.env`/`providers.json` (or pass env
variables) and, on Linux with writable bind mounts, set `PIPIMINK_UID/GID`. Rollback: revert the PR or run the previous
image tag; no data or schema change.

## PR text

Title: `feat(docker): non-root pinned image without baked config, add /healthz and /readyz`

Body:

```markdown
## Description

OpenSpec change `container-hardening`: Go builder from go.mod, all base images pinned by digest, a .dockerignore, the
image no longer contains .env or providers.json, runs as UID 65532 on a distroless static base, cross-compiles amd64 and
arm64 on the build platform, and the service gets public /healthz (liveness) and /readyz (database ping) endpoints.
Config write-back falls back to an in-place write when the container runs under another UID, .env is kept at mode
0600 (a .env write that cannot set that mode is refused), and the admin key is compared in constant time.

BREAKING for self-built images that relied on a baked-in .env: mount it or pass the variables (as the Compose files do).
On Linux with writable bind mounts set PIPIMINK_UID/PIPIMINK_GID to the owner of the files (SETUP.md).

## Type of Change

- [x] New feature
- [x] CI / tooling

## Impact

- Database schema: none
- HTTP API: new public GET /healthz and GET /readyz (Swagger regenerated)
- Environment variable names: PIPIMINK_UID, PIPIMINK_GID (Compose only, optional)
- providers.json fields: none
- Docker image: new distroless non-root base, no config files inside, digest-pinned bases

## How Was This Tested?

go test -short ./... (probe handler tests), docker buildx build for both platforms, exported filesystem listing (count 0),
docker run --read-only with /healthz 200, write-back tests with a read-only directory.
```

## Review round 1

| Finding | Resolution |
| --- | --- |
| R2 UID override cannot write temp files in `/app` | fixed: D5, spec `config-write-back`, tasks 1.3 and 3.3 |
| S7 admin key compared with `==` | fixed: D8, task 1.2 |
| S15 `.dockerignore` misses `providers.json.tmp` and backups | fixed: D4, `.dockerignore` list, spec regex widened |
| S16 probe paths as prefixes; ping per request | fixed: exact match (D6, task 1.2); ping cache accepted as backlog (Risks) |
| S20 `.env` mode kept on in-place write | fixed here (D5, spec `config-write-back`); the mask part is in `config-readonly` |

## Review round 2

| Finding | Resolution |
| --- | --- |
| R14 warning-only `Chmod` leaves keys readable | fixed: `Chmod` before the in-place write, `.env` write refused when it fails (D5, spec scenario "Mode cannot be set", task 1.3) |
