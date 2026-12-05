# Proposal: config-readonly

## Why

PiPiMink should run on a container platform without patches: configuration from the environment, provider definitions
from a mounted read-only file, keys from the platform's secret mechanism. Today the service writes `.env` and
`providers.json` back from the console (it fails on a read-only file system) and reads `providers.json` only from the
working directory. The API key vault and the provider `api_key_env` field accept any variable name, so an admin-API
caller can overwrite PiPiMink's own configuration (`DATABASE_URL`, OAuth secrets) in `.env` or have such a value sent to
a provider base URL as a bearer token. Masked key values show 8 characters, most of a short key. This is the first of
three changes split from the former `k8s-readiness` plan (`versioned-migrations` and `graceful-shutdown` follow).

## What Changes

- **Read-only configuration mode**: with `CONFIG_READONLY=true` the service never writes `.env` or the providers file.
  The eight configuration-changing endpoints (settings PATCH, API key vault PUT and DELETE, provider create, update,
  delete, toggle and model configs) answer `409 Conflict` with the text
  `configuration is read-only (CONFIG_READONLY=true)` before any in-memory change; reads keep working. The shared write
  helper refuses as well, so a future write path cannot fail open. Default `false` keeps today's behaviour.
- **Providers file path**: `PROVIDERS_FILE` names the providers JSON file (default `providers.json` in the working
  directory). When it is set explicitly and the file is missing or invalid, the start fails with a clear error instead of
  falling back to the built-in OpenAI default.
- **Variable names validated**: the vault `{envVarName}` and every non-empty provider or per-model `api_key_env` must
  match `^[A-Z][A-Z0-9_]*$` and must not be a name PiPiMink reads for its own configuration, a PostgreSQL driver
  variable (`PG*`) or a platform name; otherwise `400`. An empty `api_key_env` (keyless local providers) stays allowed.
  Existing files are read as before.
- **Masking**: a masked value shows at most its last 4 characters, and none for values shorter than 16 characters.
- Docs: `SETUP.md` gains a section "Running on a container platform" (generic: environment and secrets, mounted
  providers file, read-only root file system, probes); `.env.example` lists the new names.

## Capabilities

### New Capabilities

- `runtime-configuration`: where configuration comes from at run time, whether the service may write it back, and which
  variable names an admin may manage.

### Modified Capabilities

None.

## Impact

- Code: `internal/config/config.go`, `internal/config/dotenv.go` (read-only flag in the write helper of
  `container-hardening`), `cmd/server/settings_handlers.go`, `cmd/server/apikeys_handlers.go`,
  `cmd/server/providers.go`, `cmd/server/server.go` (route wrapper), tests in each package, `SETUP.md`, `.env.example`,
  `README.md` (configuration table), `CHANGELOG.md`.
- Database schema: none. HTTP API: no new endpoint; the configuration-changing endpoints can return `409` in read-only
  mode, the vault and provider endpoints return `400` for an invalid or reserved variable name (Swagger annotations
  updated). Environment variable names (new): `CONFIG_READONLY`, `PROVIDERS_FILE`. `providers.json` fields: none (the
  existing `api_key_env` and `model_configs[].api_key_env` are validated on API writes). Docker image: none.
- **BREAKING (API)**: storing a key under a lower-case or reserved name, or a provider or model config whose
  `api_key_env` is reserved, now answers `400`; reserved names are managed through `PATCH /admin/settings` as before.
- Depends on `cleanup` (module path) and `container-hardening` (shared write helper).

## Out of scope

- Kubernetes manifests, Helm charts, Kustomize or any deployment (operators keep those in their own deployment).
- Storing settings or API keys in the database instead of files (backlog `config-in-db`).
- A console banner or disabled controls for read-only mode (console UI change, needs a `design-iteration` first; until
  then the console shows the API error text).
- `*_FILE` variants for secrets, versioned migrations (`versioned-migrations`), graceful shutdown
  (`graceful-shutdown`).
