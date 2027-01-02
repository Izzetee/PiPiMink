# Spec Delta: database-migrations

## ADDED Requirements

### Requirement: Forward-only SQL migrations

Every file in `internal/database/migrations/sql/` SHALL have a `-- +goose Up` section, no `-- +goose Down` section,
and no statement that drops, renames, truncates or deletes (`DROP`, `RENAME`, `TRUNCATE`, `DELETE FROM`) or changes a
column type (`ALTER COLUMN … TYPE`), so the previous release keeps working on the migrated schema.

#### Scenario: Current migrations pass

- **WHEN** `internal/database/migrations/forward_only_test.go` scans the SQL migrations
- **THEN** it passes for migrations 2, 3, 4, 5 and 6

#### Scenario: Destructive fixture fails

- **WHEN** the test scans fixtures with a Down section, `DROP COLUMN`, `ALTER TABLE x RENAME TO y` and
  `ALTER COLUMN c TYPE BIGINT`
- **THEN** each fails and names the file and the statement
