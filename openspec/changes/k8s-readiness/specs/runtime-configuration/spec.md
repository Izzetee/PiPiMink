# Spec Delta: runtime-configuration

## Purpose

Defines where PiPiMink reads its configuration at run time (environment, a `.env` file, a providers file) and when it may
write configuration back, so it can run with a read-only file system and externally managed secrets.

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

With `CONFIG_READONLY=true` the service SHALL NOT create, modify or delete any file, and every configuration-changing
endpoint SHALL answer `409` with `configuration is read-only (CONFIG_READONLY=true)` without changing in-memory state.

#### Scenario: Settings change rejected

- **WHEN** `CONFIG_READONLY=true` and an admin sends `PATCH /admin/settings` with a valid change
- **THEN** the response is `409` with that text, and `GET /admin/settings` still returns the old value

#### Scenario: Provider and key changes rejected

- **WHEN** `CONFIG_READONLY=true` and an admin sends `POST /providers`, `PUT /providers/{name}`,
  `DELETE /providers/{name}`, `PATCH /providers/{name}/enable`, `PUT /providers/{name}/model-configs`,
  `PUT /admin/api-keys/{name}` or `DELETE /admin/api-keys/{name}`
- **THEN** each answers `409` and the working directory and the providers file are byte-identical before and after

#### Scenario: Reads keep working

- **WHEN** `CONFIG_READONLY=true` and an admin sends `GET /admin/settings`, `GET /providers` and `GET /admin/api-keys`
- **THEN** each answers `200`, and API key values stay masked

#### Scenario: Database-backed changes unaffected

- **WHEN** `CONFIG_READONLY=true` and an admin sends `PATCH /models/{name}/enable`
- **THEN** the change succeeds, because model state lives in the database

### Requirement: Write-back protects secrets

In the default mode, a written `.env` file SHALL have permission mode `0600`, and a write to a single-file bind mount
SHALL succeed by writing in place when an atomic rename is not possible.

#### Scenario: File mode

- **WHEN** an admin stores an API key through `PUT /admin/api-keys/{name}` and `.env` did not exist
- **THEN** the created `.env` has mode `0600`

#### Scenario: Rename not possible

- **WHEN** the rename of the temporary file fails (simulated in a test)
- **THEN** the `.env` content is written in place and the request answers `200`
