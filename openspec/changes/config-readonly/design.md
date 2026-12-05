# Design: config-readonly

## Context

See proposal.md. Facts from the code:

- `config.Load()` loads `.env` from the working directory if present (`godotenv.Load`, which does not override variables
  already set), then reads `providers.json` from the working directory; a missing or invalid file yields the built-in
  OpenAI default. Provider keys come from `os.Getenv(api_key_env)`.
- Write-back: `PATCH /admin/settings` and `PUT/DELETE /admin/api-keys/{envVarName}` call `config.PatchDotEnv` /
  `RemoveDotEnvKey`; provider create, update, delete, toggle and model configs mutate `s.config.Providers` and call
  `config.SaveProviders`. After `container-hardening` both write through one helper (`writeFileReplacing`).
- `handleSetApiKey` takes `{envVarName}` from the path unchecked and calls `os.Setenv`; `api_key_env` of a provider is
  unchecked. `maskValue` shows the first 4 and the last 4 characters of values longer than 8.

## Goals / Non-Goals

**Goals:** run with a read-only root file system and a read-only config mount; no admin-API path to PiPiMink's own
configuration through the vault; zero change for today's Compose users apart from the name check.

**Non-Goals:** manifests or charts, config in the database, migrations, shutdown.

## Decisions

- **D1 Read-only mode rejects writes at the route and at the sink** (decided). A route wrapper
  `s.requireWritableConfig(h)` applied in `setupRoutes` to the eight configuration-changing routes answers `409` before
  any in-memory mutation. The write helper returns `config.ErrConfigReadOnly` when the flag is set, so a write path
  added later fails closed instead of writing. A test walks the router (`mux.Router.Walk`) and asserts `409` for every
  non-`GET` route under `/admin/settings`, `/admin/api-keys` and `/providers` except `POST /providers/{name}/test`, so a
  new route without the wrapper fails the test. Applying changes in memory only was rejected: replicas would diverge
  and lose the change at restart.
- **D2 `PROVIDERS_FILE` strictness** (decided). Unset: today's fallback. Set: missing or invalid is fatal, because an
  operator who points to a file expects it to be used; silently routing with a default provider would be worse.
  `SaveProviders` callers use the resolved path.
- **D3 Variable name rule** (decided). `config.ValidateKeyName(name)` requires `^[A-Z][A-Z0-9_]*$` and rejects reserved
  names: every key of the settings registry (`internal/config/settings_registry.go`, which already holds
  `ADMIN_API_KEY` and `DATABASE_URL`), every name starting with `OAUTH_` or `SESSION_`, and the other names PiPiMink
  reads for itself (`ENVIRONMENT`, `LOG_LEVEL`, `ENABLE_CORS`, `RATE_LIMIT_ENABLED`, `TAGGING_MAX_TOKENS`,
  `ANTHROPIC_MAX_TOKENS`, `OPENAI_BASE_URL`, `CONFIG_READONLY`, `PROVIDERS_FILE` and the names of later changes). It is
  checked in `PUT` and `DELETE /admin/api-keys/{envVarName}` and for `api_key_env` in `POST` and `PUT /providers`; a
  violation answers `400` naming the rule, before any change. Reserved names stay manageable through
  `PATCH /admin/settings`, which validates per setting. Loading existing files is unchanged, so no running instance
  breaks at start.
- **D4 Masking** (decided). `maskValue` returns a fixed mask for values shorter than 16 characters and the fixed mask
  plus the last 4 characters otherwise; the first characters are never shown.

## Risks / Trade-offs

- [Console shows a raw `409` or `400` text] → accepted until the follow-up console change; the texts name the variable
  or the rule.
- [An operator stores a provider key under a reserved-looking name today] → the `400` names the rule; keys under such
  names still load from existing files, so only new writes need a rename.
- [Reserved list drifts from the code] → a test asserts that every settings registry key and `OAUTH_CLIENT_SECRET`,
  `SESSION_SECRET` are rejected; a new configuration variable is added to the list in the change that introduces it.
- [Several replicas run scheduled benchmarks] → documented in the `SETUP.md` section: enable
  `BENCHMARK_SCHEDULE_ENABLED` on one replica only; a lock for scheduled runs is backlog.

## Migration Plan

Upgrade: deploy the new image; Compose users notice nothing unless they store keys under lower-case or reserved names.
Container-platform operators set `CONFIG_READONLY=true`, `PROVIDERS_FILE` to the mounted file and provide keys from
their secret mechanism. Rollback: run the previous image; no data or schema change.

## Review round 1

| Finding | Resolution |
| --- | --- |
| R9 three review surfaces in one change | fixed: `k8s-readiness` split into `config-readonly`, `versioned-migrations`, `graceful-shutdown`; roadmap in `openspec/project.md` updated |
| S4 route count and fail-open route guard | fixed: eight routes named, sink guard and router walk test (D1, task 2.1) |
| S6 unvalidated vault and `api_key_env` names | fixed: D3, task 3.1, requirement "Managed variable names" |
| S20 mask shows 8 characters | fixed: D4, task 3.2; the file-mode part is in `container-hardening` |
| S17 private-setup wording | fixed: generic wording in proposal and Handoff |

## PR text

Title: `feat: read-only config mode, providers file path, validated key names`

Body:

```markdown
## Description

OpenSpec change `config-readonly`: PiPiMink can run with a read-only file system and externally managed configuration.
CONFIG_READONLY=true turns off all writes to .env and the providers file (the eight config-changing endpoints answer
409, the write helper refuses as well), PROVIDERS_FILE points to a mounted providers file, vault and provider key names
must match ^[A-Z][A-Z0-9_]*$ and must not be one of PiPiMink's own configuration names (400 otherwise), and masked
values show at most the last 4 characters.

## Type of Change

- [x] New feature

## Impact

- Database schema: none
- HTTP API: config-changing endpoints may return 409 in read-only mode; vault and provider endpoints return 400 for an
  invalid or reserved variable name (Swagger updated)
- Environment variable names: CONFIG_READONLY, PROVIDERS_FILE (new)
- providers.json fields: none (api_key_env validated on API writes)
- Docker image: none

## How Was This Tested?

go test -short ./... (router walk, handler and config tests); docker run --read-only with CONFIG_READONLY=true and a
read-only providers mount.
```
