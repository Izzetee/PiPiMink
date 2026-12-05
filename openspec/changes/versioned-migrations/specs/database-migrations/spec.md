# Spec Delta: database-migrations

## Purpose

Defines how the PiPiMink database schema is versioned and upgraded: numbered migrations shipped in the binary, one
runner at a time, at start or as a one-off command, always backward compatible with the previous release.

## ADDED Requirements

### Requirement: Versioned schema

The database SHALL record which numbered migrations have been applied, and the binary SHALL contain every migration it
needs.

#### Scenario: Fresh database

- **WHEN** the service starts against an empty database with default settings
- **THEN** all migrations are applied, the version table reports the highest embedded version, and `/readyz` answers `200`

### Requirement: Baseline upgrade of existing installations

The first migration SHALL bring a database created by any earlier release to the current schema without data loss and
SHALL be a no-op on a database that already has it.

#### Scenario: Database from the previous release

- **WHEN** a database created by the previous release (old start-up schema code, kept as a frozen `pg_dump --schema-only`
  fixture) and populated with sample rows is migrated
- **THEN** all rows remain, and a normalized catalog comparison (columns, indexes, constraints) of it equals that of a
  fresh migrated database, apart from the version table

#### Scenario: Re-run

- **WHEN** migrations run twice against the same database
- **THEN** the second run applies nothing and exits successfully

### Requirement: Failed migrations are not recorded

A migration SHALL either apply completely and record its version, or leave the schema, the data and the version table
unchanged and report the error; no step of the baseline SHALL log an error and continue.

#### Scenario: Failed baseline is not recorded

- **WHEN** a column probe, an `ALTER TABLE` or the reasoning backfill of migration 1 fails (simulated with sqlmock)
- **THEN** the migration run returns the error, the transaction is rolled back and no version row for migration 1 is
  written

#### Scenario: Retry after a failure

- **WHEN** migration 1 failed once and the cause is gone
- **THEN** the next run applies migration 1 completely, including the reasoning backfill, and records its version

### Requirement: One runner at a time

Concurrent migration runs against the same database SHALL be serialised so that each migration is applied exactly once.

#### Scenario: Two replicas start together

- **WHEN** two processes start migrations against the same empty database at the same time
- **THEN** both finish successfully and every migration appears once in the version table

### Requirement: Migration command

`pipimink migrate` SHALL apply pending migrations and exit `0` without starting the HTTP server, and exit non-zero on
failure.

#### Scenario: One-off job

- **WHEN** `pipimink migrate` runs against a database one version behind
- **THEN** it applies the pending migration, prints the old and new version, and exits `0`

### Requirement: Start without migrating

With `DATABASE_MIGRATE_ON_START=false` the service SHALL NOT change the schema; it SHALL refuse to start when the database
is behind the binary and SHALL start when the database is at or ahead of it.

#### Scenario: Database behind

- **WHEN** `DATABASE_MIGRATE_ON_START=false` and the database lacks an embedded migration
- **THEN** the process exits non-zero with a message that names `pipimink migrate`

#### Scenario: Database ahead after a rollback

- **WHEN** `DATABASE_MIGRATE_ON_START=false` and the database has a migration newer than the binary
- **THEN** the service logs a warning and starts, because migrations are backward compatible
