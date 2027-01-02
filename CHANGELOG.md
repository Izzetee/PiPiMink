# Changelog

All notable changes to PiPiMink will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

---

## [Unreleased]

### Added

- `POST /auth/tokens` accepts `expires_in` and returns `expiresAt`.
- Settings `USER_TOKEN_DEFAULT_TTL` (default `2160h`) and `USER_TOKEN_MAX_TTL` (default `8760h`).
- Swagger documentation of the token endpoints.

### Changed

- **Upgrade note:** new personal API tokens expire after 90 days by default. Tokens created before keep no expiry;
  revoke and recreate them to give them one.
- `POST /auth/tokens` answers `400` to a body it cannot decode instead of creating a token with default values. This
  includes `null` as the body or as `expires_in` and unknown fields: a client that sends extra fields now gets `400`.

## [0.8.2] — Go Security Update

### Security

- Built with Go 1.27.5 and `golang.org/x/net` v0.64.0: fixes GO-2026-7049, GO-2026-7051 and GO-2026-7052 in the
  HTTP/2 and `net/http` code of the server.

### Changed

- OpenTelemetry Go modules updated to v1.48.0.

## [0.8.1] — Personal API Tokens & Log Privacy

### Fixed

- Personal API tokens (`Authorization: Bearer ppm_…`) authenticate again: the user lookup behind the token selected a
  column that does not exist, so every token request was answered with 401.
- The server log no longer contains user prompts, upstream response bodies, model output, routing reasons, extracted tag
  output or benchmark judge explanations; it keeps model names, status codes, byte lengths and scores.
- Deleting a user now revokes that user's API tokens.

### Security

- A request authenticated by a personal API token can no longer create new tokens (`POST /auth/tokens` answers `403`);
  creating a token needs a signed-in session.

## [0.8.0] — Console Accessibility

### Fixed

- Console accessibility (`ui-a11y-controls`): every form control has a programmatic label, hints and errors are read
  with their field and required fields are exposed; the five tab bars follow the tabs pattern with arrow keys; the
  model and user tables expose their sort order and model rows expand with the keyboard; filter, time range, template
  and decision buttons expose their pressed state (with a check mark on the Models filter and "Custom"); the settings
  and "Add API Key" selects are native selects; the setup steps are an ordered list with the current step; the LDAP card
  is no longer dimmed; API key buttons appear on keyboard focus; fixed widths fit a 320 px viewport and the listed
  narrow rows wrap.

## [0.7.0] — Hardening, Container Platform Readiness & Accessibility

### Changed

- Console accessibility (sections): a signed-in OAuth user without the admin role and without an admin API key now sees "Admin access required" (with a field for the admin API key when the instance has one) instead of pages that failed and bounced to the sign-in page; an admin API key that the server rejects is removed from the browser instead of redirecting, and the console asks for the signed-in user without it; the Users page shows its errors as alerts; the eight section dialogs are named modal dialogs (focus moves in and stays inside, Escape cancels, focus returns); inline confirmations, the benchmark task form and the user row actions keep keyboard focus; every icon-only button has a name and is at least 24 by 24 px, kept so by a test.
- Swagger UI now uses `github.com/swaggo/http-swagger/v2` (v2.0.2); a test keeps `/swagger/index.html` serving.
- Dependencies (Renovate batch, approved in the Dependency Dashboard): Go 1.27.4 toolchain and builder, goose 3.30.2, prometheus client 1.25.0, go-oidc 3.22.0, oauth2 0.38.0; Node 26 builder; console lucide-react 1, React 19.3.1, Tailwind 4.3.5, jsdom 31, jest-dom 8; pinned Compose image digests; GitHub Actions majors.
- Console accessibility (part 2 of 2): the sidebar navigation is a labelled landmark with `aria-current` and expands on keyboard focus; the mobile menu is a named button that opens a modal drawer (focus moves in and is contained, Escape, the new close button and the backdrop close it and return focus); the user menu exposes its state and closes with Escape; the fixed settings, selection and benchmark-log bars no longer hide the focused control; error banners are alerts, loading indicators are status messages, model operations and unsaved settings changes are announced and progress bars expose their value; transitions and the menu fade-in stop with the reduced-motion setting.
- Console accessibility (part 1 of 2): faint grey, status and accent text reach 4.5:1 contrast and filled red and amber buttons are one step darker, form field borders and switch tracks reach 3:1, the eight on/off toggles are named switches with a state, keyboard focus shows a solid outline instead of the translucent rings, and the theme toggle in the user menu now controls the dark styles (it did not apply when it differed from the system setting). `product/design-system/contrast.md` is now a checked contrast table and a test scans the console source for these colours.
- Added the console's product and design source in Design OS layout under `product/` (overview, roadmap, data model, design tokens, shell and seven section specs) and a Vitest test that checks routes, sections and design tokens against the code. Fixed one `--color-secondary-200` hue digit in the console theme to match Tailwind amber (the token is unused, so nothing changes visually). Adds the `@types/node` dev dependency for the test.
- Console dependencies: `react-router` 8.5.3, `vite` 8.4.1 and the transitive `undici` 7.30.5 close the open Dependabot alerts (denial of service and path issues in the dev server and router).
- The database schema is now versioned with numbered migrations ([goose](https://github.com/pressly/goose), embedded in the binary) and the new bookkeeping table `goose_db_version`; existing tables are unchanged. By default pending migrations are applied at start under a PostgreSQL advisory lock, so existing installations upgrade in place. New command `pipimink migrate` applies them once and exits; new environment variable `DATABASE_MIGRATE_ON_START` (default `true`; `false` only checks and refuses to start while the database is behind). Start-up schema errors that were logged and skipped (column probes, the reasoning backfill) now fail the migration, which rolls back as a whole.
- The Go module path is now `github.com/Izzetee/pipimink` (was `PiPiMink`); forks and open branches must rewrite their imports (`go mod edit -module github.com/Izzetee/pipimink` and replace `"PiPiMink/` with `"github.com/Izzetee/pipimink/`). `go.mod` now has one direct and one indirect `require` block.
- `scripts/update_models.sh` now requires `ADMIN_API_KEY` in the environment (no built-in fallback key) and no longer reads `.env`; it and `scripts/test_chat_request.sh` pass credentials to `curl` on standard input instead of the command line.
- **BREAKING:** the container image no longer contains `.env`, `providers.json` or `providers.example.json`, runs as a non-root user (UID/GID `65532`) on a distroless base, and all base images are pinned by digest. Operators who baked a `.env` into a self-built image must mount it or pass the variables (the Compose files already mount them). On Linux, set `PIPIMINK_UID`/`PIPIMINK_GID` to the owner of bind-mounted files. A `.dockerignore` keeps config files and secrets out of the build context.
- Configuration write-back (`.env`, `providers.json`) falls back to an in-place write when the container user cannot create files in the working directory; `.env` is always kept at mode `0600` and a write that cannot set that mode is refused.
- The `X-API-Key` admin key is compared in constant time.
- Dependency updates now come from Renovate (`.github/renovate.json`) instead of Dependabot (`.github/dependabot.yml` removed): Go modules, console npm packages, Docker and Compose images, GitHub Actions and the workflow tool pins, with digests and action SHAs kept pinned and every PR labelled with its class (`deps:class-a`, `deps:class-b`, `deps:class-c`, `deps:guardrail`, `security`); only class A (test and lint tooling, patch and minor) automerges after the required checks.

- **BREAKING (API):** vault names (`PUT`/`DELETE /admin/api-keys/{envVarName}`) and `api_key_env` of providers and model configs must match `^[A-Z][A-Z0-9_]*$` and must not be a reserved name (PiPiMink settings, `PG*`, `OAUTH_*`, `SESSION_*`, `KUBERNETES_*`, `HOME`, `HOSTNAME`, `PATH`, proxy and TLS variables such as `HTTPS_PROXY` and `SSL_CERT_FILE`, Go runtime variables such as `GODEBUG`, `OTEL_*`); otherwise `400`. An empty `api_key_env` stays allowed. Masked secret values show at most the last 4 characters, none below 16 characters. `GET /admin/settings` shows `DATABASE_URL` with the password replaced by `****`.

### Removed

- The separate `lint.yml`, `security.yml`, `govulncheck.yml` and `codeql.yml` workflows (their jobs now run in `ci.yml`) and `.github/copilot-instructions.md` (`AGENTS.md` is the single source for agent instructions).
- `scripts/cleanup.sh`, the deprecated `config.LoadConfig()` and the legacy combined `docker-compose.yml` (use `./scripts/start-stack.sh`, which uses `docker-compose-db.yml` and `docker-compose-app.yml`).

### Added

- `CONFIG_READONLY=true` stops all writes to `.env` and the providers file: the settings, API key vault and provider write endpoints answer `409 Conflict`, reads keep working. `PROVIDERS_FILE` sets the providers file path (an explicit path that is missing or invalid stops the start). New `SETUP.md` section "Running on a container platform".
- Graceful shutdown: on `SIGTERM`/`SIGINT` the server stops accepting connections, lets in-flight requests finish for up to `SHUTDOWN_TIMEOUT` (default `25s`), stops the benchmark scheduler, closes the database, flushes telemetry and exits `0`. The HTTP server also closes connections whose request headers are not complete within 10 seconds.

- `GET /healthz` (liveness) and `GET /readyz` (readiness, database ping with a 2 s timeout): public, not access-logged.

- CI: one required check `ci-ok` (aggregate of all CI jobs), console ESLint (`npm run lint`), an image build for `linux/amd64` and `linux/arm64` with a Trivy scan on every pull request, a workflow lint (zizmor), blocking and pinned `govulncheck` and `golangci-lint`, a redacted full-history gitleaks scan without report artifact, all actions pinned to commit SHAs and least-privilege job permissions. Releases carry SBOM and provenance attestations and a keyless cosign signature (see `SECURITY.md`), run only on a `vX.Y.Z` tag ref and no longer accept a tag input.
- Release automation: pushing a `v*.*.*` tag (or dispatching the `Release` workflow on an existing tag) now builds a multi-arch Docker image (`linux/amd64`, `linux/arm64`), publishes it to the GitHub Container Registry (`ghcr.io/izzetee/pipimink`) with `vX.Y.Z`, `X.Y`, and `latest` tags, and creates a GitHub Release with notes extracted from this changelog.

## [0.6.0] — Authentication, Console & Judge Strictness

### Added

- **Benchmark judge strictness** (replaces the previously cosmetic "Difficulty" slider): each `llm-judge` task now carries a `judge_strictness` level (1 = lenient … 5 = strict, default 3). The level is persisted and injected into the judge system prompt, so the evaluator grades anywhere from "reward partial correctness" up to "demand a near-perfect match to the criteria". Adds a `judge_strictness` column to `benchmark_task_configs` (additive migration, defaults to 3); the console TaskForm/TaskCard now show a "Judge Strictness" control only for LLM-judge tasks. Fixes #50.
- Azure AI Foundry OpenAI models via the **Responses API** (`/openai/v1/responses`): new provider type `openai-responses` (plus auto-detection when a `chat_path` targets `/responses`). Requests use the `input` field and responses are parsed from the `output` array, so Foundry OpenAI deployments (e.g. `gpt-5.x`) can be tagged, routed, chatted, and benchmarked. `temperature` and `max_output_tokens` are omitted by default so reasoning models are not rejected. The console UI exposes the new type in the provider and per-model selectors. Fixes #47.
- 3-tier authentication model: Public (unauthenticated), User (session or Bearer token), Admin (X-API-Key or admin session)
  - Centralized auth middleware enforces tiers on all routes — new handlers must not perform inline auth checks
  - Bearer token support: per-user API tokens for programmatic access (`POST /auth/tokens`, `GET /auth/tokens`, `DELETE /auth/tokens/{id}`)
  - `REQUIRE_AUTH_FOR_CHAT` config flag: when `true`, chat and API endpoints require User or Admin auth (default: `false` for backward compatibility)
- User-scoped analytics: routing decisions now track `user_id`; admins see all data, regular users see only their own decisions
- Removed inline auth checks from 20+ handlers in favor of centralized middleware (`cmd/server/auth_middleware.go`)
- React console UI replacing the old inline HTML admin pages
  - Model dashboard with discovery, tagging, benchmarking workflow
  - Provider management with per-model config editing
  - Benchmark config and tagging prompt editor
  - Settings page with global save bar and API key vault
  - Analytics dashboard with KPI summary, latency charts, and routing decision log
  - Auth & Users: provider config, user/group management, routing rules, audit log
- OAuth2/OIDC authentication via Authentik as primary auth method
- Session management with encrypted cookies (`gorilla/securecookie`)
- Auth middleware supporting three modes: OAuth session, X-API-Key, passthrough
- User management with RBAC (admin/user roles)
- Group-based routing rules (allow/deny providers and models)
- GDPR-compliant user deletion with mandatory reason and audit trail
- 5 new database tables: auth_providers, users, groups, routing_rules, audit_log
- `docker-compose-authentik.yml` for local Authentik identity provider
- `--with-authentik` flag for `scripts/start-stack.sh`
- Login page with OAuth and API key fallback
- Setup wizard for zero-config first-run experience
- `GET /admin/status` endpoint for instance state detection
- Startup log message guiding users to Console when no admin key is set
- Analytics and routing decision tracking with KPI summaries
- Model reset (`POST /models/{name}/reset`) — clears tags, benchmarks, stats; keeps model entry
- Model full delete (`DELETE /models/{name}`) — removes all data; rediscovery starts fresh
- Benchmark model responses now persisted in database and viewable in the UI
  - `response TEXT` column added to `benchmark_results`
  - Expandable response viewer per model result in Config/Benchmarks section
- Benchmark overhaul: 49 builtin tasks (up from 27)
  - `coding-security` category with 3 tasks (SQL injection, JWT vulnerabilities, path traversal)
  - 18 language-specific coding tasks (C#, Go, Rust, Java, TypeScript, Python at easy/medium/hard)
  - Creative writing uniqueness test (3 distinct short stories)
  - Hard summarization test with strict judge criteria
- `SECURITY.md` — security policy and vulnerability disclosure process
- `CONTRIBUTING.md` — contributor guide with setup, branch, and test conventions
- GitHub issue templates (bug report, feature request)
- GitHub pull request template
- Dev-credential warnings in `docker-compose.yml` and `docker-compose-db.yml`
- Comprehensive Go unit tests for all new handlers (67 tests across 10 files)
  - Auth middleware, admin status, OAuth, console SPA, auth admin CRUD
  - Analytics, config, providers, API keys
- Frontend test infrastructure with Vitest + React Testing Library
  - Hooks: useSetupStatus, useAuth, useTheme
  - API client and App routing tests (22 tests across 5 files)
- Frontend CI job: TypeScript type check + Vitest in GitHub Actions
- OIDC discovery retry logic: `initOAuth()` retries up to 6 times with 5-second intervals in a background goroutine, so PiPiMink starts immediately and non-OAuth routes work while the identity provider is still booting
- First OAuth user automatically gets the `admin` role; subsequent users get `user`
- HTTPS cookie `Secure` flag auto-detection based on `X-Forwarded-Proto` header or `OAUTH_REDIRECT_URL` scheme
- `/auth/login` returns 503 with a user-friendly message during OIDC discovery retry window instead of generic "OAuth not configured"

### Changed

- `/admin` and `/admin/config` now redirect to `/console/models` and `/console/config`
- All model management moved from inline HTML to React console at `/console/`
- Authentik docker-compose upgraded from 2024.12 to 2026.2.2; Redis removed (dropped in Authentik 2025.10), PostgreSQL upgraded to 16-alpine
- `/auth/me` response `oauthEnabled` field now uses config check (`OAuthEnabled()`) instead of runtime `oauthConfig != nil`, so the frontend shows the OAuth login button even during OIDC discovery retry

### Removed

- Old inline HTML admin UI (`admin.go`, 834 lines of embedded HTML)
- Static `/assets/` file server (logos were only used by old HTML)
- Dead code in `internal/api/api.go` — orphaned Server implementation (validators retained)

### Fixed

- Azure AI Foundry: provider and per-model config changes made in the Console UI now persist to `providers.json`. `SaveProviders` used an atomic temp-file + rename, which fails with `EBUSY` on single-file Docker bind mounts; it now falls back to an in-place write. `providers.json` and `.env` are bind-mounted read-write in the compose files so UI changes survive container rebuilds.
- Provider config changes now propagate to the running LLM client immediately. The client held a provider snapshot from startup; a mutex-guarded `SetProviders()` is now invoked from every provider mutation handler, so chat, routing, and benchmark use the current config instead of a stale map (previously tagging worked but chat/benchmark hit the wrong endpoint).
- Anthropic response parsing now scans all content blocks: extended-thinking models (e.g. Claude on Azure Foundry) emit a `thinking` block before the `text` block, which previously caused "missing/empty content" failures during tagging, chat, and benchmarking.
- Anthropic policy refusals (`stop_reason=refusal`) are now surfaced as a distinct, clear error instead of a misleading "empty content" message.
- Anthropic extended-thinking models no longer fail benchmarks/chat with "missing text in Anthropic content block". `max_tokens` was hard-coded to 4096, and thinking tokens count toward that budget, so harder prompts were cut off (`stop_reason=max_tokens`) before producing any answer text. `max_tokens` is now configurable via `ANTHROPIC_MAX_TOKENS` (default 12800) across chat, judge, and routing calls, and a `max_tokens` truncation is reported as a distinct, actionable error. (#45)
- `scripts/start-stack.sh` now rebuilds the app image (`up -d --build`) so code changes are actually deployed to the running container.
- Analytics latency time series query using incorrect `date_trunc` unit strings (`"1 hour"` → `"hour"`)

---

## [0.5.0] — Benchmarking System

### Added

- Benchmark runner, scorer, suite, and task infrastructure (`internal/benchmark/`)
- System prompt management for benchmark tasks
- Per-model benchmark scoring stored in the database
- Benchmark scores surfaced as a secondary routing signal alongside capability tags
- Azure AI Foundry support: per-model provider entries with individual API key management

### Changed

- Routing priority clarified: capability tags (primary) → benchmark scores (secondary) → response time (tiebreaker)
- Sequence diagram in README updated to reflect benchmark score integration

---

## [0.4.0] — Azure & Multi-Endpoint Support

### Added

- Azure AI Foundry provider type with three supported endpoint patterns (Models-as-a-Service, Serverless API, Azure OpenAI)
- MLX detection: temperature parameter excluded for MLX-backed models
- o1/o3/o4-series compatibility: system messages automatically converted to user-role messages
- Multiple provider endpoints can be registered for the same underlying service

### Changed

- `providers.example.json` extended with Azure AI Foundry examples

---

## [0.3.0] — Observability & Compatibility

### Added

- OpenTelemetry tracing and metrics (`cmd/server/telemetry.go`, `http_tracing.go`, `http_metrics.go`)
- Prometheus/OpenMetrics endpoint (`GET /metrics`)
- Selection cache statistics logging and configuration (`SELECTION_CACHE_ENABLED`, `SELECTION_CACHE_TTL`, `SELECTION_CACHE_MAX_ENTRIES`)
- Multi-turn conversation support in `ChatWithModel`
- Ollama-compatible endpoints (`POST /api/chat`, `POST /api/generate`, `GET /api/tags`)
- Admin UI for model management and benchmark configuration

### Changed

- Default meta-routing model updated to `gpt-4-turbo`
- Improved model tag prompts for better routing accuracy

---

## [0.2.0] — Routing Core & Testing

### Added

- LRU + TTL routing decision cache (`internal/llm/decision_cache.go`)
- Rate limiter per provider (`internal/llm/rate_limiter.go`)
- OpenAI-compatible endpoints (`POST /v1/chat/completions`, `GET /v1/models`)
- Swagger UI (`GET /swagger/index.html`) and auto-generated OpenAPI docs
- Unit tests for model selection, cache, rate limiter, and API validation
- SQL mock-based database tests (`DATA-DOG/go-sqlmock`)
- GitHub Actions CI: `gofmt`, `go vet`, `go test`, Markdown lint, secret scan (Gitleaks)
- Dependabot configuration for Go modules and GitHub Actions

### Changed

- Models with empty capability tags (no valid strengths/weaknesses) are automatically disabled
- Non-chat models (embeddings, image generation) are deleted from the registry on refresh

---

## [0.1.0] — Initial Release

### Added

- Core routing loop: capability tagging (model self-assessment) + prompt-based model selection via a meta-model
- `POST /chat` native endpoint and `POST /models/update` admin endpoint
- PostgreSQL persistence for model metadata and capability tags
- Multi-provider support: OpenAI-compatible APIs and Anthropic Claude
- `providers.json` configuration with `providers.example.json` template
- Docker Compose stack (`docker-compose.yml`, `docker-compose-db.yml`, `docker-compose-app.yml`)
- Helper scripts in `scripts/`: `start-stack.sh`, `update_models.sh`, `test_chat_request.sh`, `generate-swagger.sh`
- Apache License 2.0
