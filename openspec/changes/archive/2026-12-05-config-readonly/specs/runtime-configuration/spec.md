# Spec Delta: runtime-configuration

## Purpose

Defines where PiPiMink reads its configuration at run time (environment, a `.env` file, a providers file), when it may
write configuration back, and which variable names an admin may manage, so it can run with a read-only file system and
externally managed secrets.

## ADDED Requirements

### Requirement: Environment-only start

The service SHALL start with configuration from environment variables alone, without a `.env` file, and resolve every
provider key from the variable named by that provider's `api_key_env`.

#### Scenario: No .env present

- **WHEN** the working directory has no `.env`, `DATABASE_URL`, `ADMIN_API_KEY` and a provider key variable are set in
  the environment
- **THEN** the service starts, `/readyz` answers `200`, and `GET /admin/api-keys` (admin) lists that variable with a
  non-empty masked value

### Requirement: Providers file location

The providers file SHALL be read from the path in `PROVIDERS_FILE`, or from `providers.json` in the working directory when
the variable is unset.

#### Scenario: Mounted providers file

- **WHEN** `PROVIDERS_FILE=/etc/pipimink/providers.json` points to a valid file with two providers
- **THEN** `GET /providers` (admin) lists exactly those two providers

#### Scenario: Explicit path missing

- **WHEN** `PROVIDERS_FILE` points to a file that does not exist or is not valid JSON
- **THEN** the start fails with an error naming `PROVIDERS_FILE` and the process exits non-zero

#### Scenario: Default path missing

- **WHEN** `PROVIDERS_FILE` is unset and the working directory has no `providers.json`
- **THEN** the service starts with the built-in default provider, as before

### Requirement: Read-only configuration mode

With `CONFIG_READONLY=true` the service SHALL NOT create, modify or delete any configuration file, and every
configuration-changing endpoint SHALL answer `409` with `configuration is read-only (CONFIG_READONLY=true)` without
changing in-memory state.

#### Scenario: Settings change rejected

- **WHEN** `CONFIG_READONLY=true` and an admin sends `PATCH /admin/settings` with a valid change
- **THEN** the response is `409` with that text, and `GET /admin/settings` still returns the old value

#### Scenario: Every configuration-changing route rejected

- **WHEN** `CONFIG_READONLY=true` and a Go test walks the router and sends every route with a method other than `GET`
  under `/admin/settings`, `/admin/api-keys` and `/providers`, except `POST /providers/{name}/test` (today: the
  settings `PATCH`, `PUT` and `DELETE /admin/api-keys/{name}`, `POST /providers`, `PUT` and `DELETE /providers/{name}`,
  `PATCH /providers/{name}/enable`, `PUT /providers/{name}/model-configs`)
- **THEN** each answers `409`, and the working directory and the providers file are byte-identical before and after

#### Scenario: Write helper refuses

- **WHEN** `CONFIG_READONLY=true` and code calls the configuration write helper directly
- **THEN** it returns `ErrConfigReadOnly` and no file is created or changed

#### Scenario: Reads keep working

- **WHEN** `CONFIG_READONLY=true` and an admin sends `GET /admin/settings`, `GET /providers` and `GET /admin/api-keys`
- **THEN** each answers `200`, and API key values stay masked

#### Scenario: Database-backed changes unaffected

- **WHEN** `CONFIG_READONLY=true` and an admin sends `PATCH /models/{name}/enable`
- **THEN** the change succeeds, because model state lives in the database

### Requirement: Managed variable names

The API key vault and every non-empty provider or per-model `api_key_env` SHALL accept only names that match
`^[A-Z][A-Z0-9_]*$`, are not one of PiPiMink's own configuration names or a platform name (`HOME`, `HOSTNAME`, `PATH`)
and do not start with `OAUTH_`, `SESSION_`, `PG` or `KUBERNETES_`; any other name SHALL be rejected with `400` before
any change. An empty provider or per-model `api_key_env` SHALL stay allowed.

#### Scenario: Reserved name in the vault

- **WHEN** an admin sends `PUT /admin/api-keys/DATABASE_URL`, `PUT /admin/api-keys/OAUTH_CLIENT_SECRET`,
  `PUT /admin/api-keys/ADMIN_API_KEY` or `PUT /admin/api-keys/PGSSLMODE`
- **THEN** each answers `400`, `.env` is byte-identical and the process environment value is unchanged

#### Scenario: Malformed name in the vault

- **WHEN** an admin sends `PUT /admin/api-keys/my_key` or a name that contains `=` or a newline (URL-encoded)
- **THEN** each answers `400` and `.env` is byte-identical

#### Scenario: Reserved name as a provider key variable

- **WHEN** an admin sends `POST /providers` with `api_key_env` set to `DATABASE_URL`
- **THEN** the response is `400` and the providers file is byte-identical

#### Scenario: Reserved name as a model key variable

- **WHEN** an admin sends `POST /providers` with one `model_configs` entry whose `api_key_env` is `DATABASE_URL`, or
  `PUT /providers/{name}/model-configs` for an existing provider with such an entry
- **THEN** each answers `400`, the providers file is byte-identical and `GET /providers` (admin) shows the provider list
  and model configs unchanged

#### Scenario: Keyless provider

- **WHEN** an admin sends `POST /providers` for a local provider with `api_key_env` set to `""`, then
  `PUT /providers/{name}` for it with `api_key_env` `""`
- **THEN** the create answers `201`, the update `200`, and the providers file holds the provider with an empty
  `api_key_env`

#### Scenario: Provider key name accepted

- **WHEN** an admin sends `PUT /admin/api-keys/EXAMPLE_PROVIDER_API_KEY` with a value
- **THEN** the response is `200`

### Requirement: Masked values

A masked key or secret value SHALL never show its first characters, SHALL show only a fixed mask for values shorter than
16 characters, and SHALL show at most the last 4 characters otherwise.

#### Scenario: Short value

- **WHEN** `GET /admin/api-keys` lists a variable whose value has 12 characters
- **THEN** the masked value is the fixed mask only

#### Scenario: Long value

- **WHEN** the value has 40 characters
- **THEN** the masked value ends with the last 4 characters of the value and contains no other part of it
