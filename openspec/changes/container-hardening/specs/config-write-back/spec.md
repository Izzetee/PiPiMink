# Spec Delta: config-write-back

## Purpose

Defines how the service writes `.env` and the providers file back when an admin changes settings, API keys or providers
in the default (writable) mode, so that write-back works under any container user and keys stay private on disk.

## ADDED Requirements

### Requirement: Write-back without a writable directory

When the service writes `.env` or the providers file and cannot create the temporary file next to the target or cannot
rename it over the target because of permission denied, a read-only file system or a busy target (`EBUSY`), it SHALL
write the existing target file in place and the request SHALL succeed, unless the `.env` mode cannot be set (requirement
"Private .env file"). Any other error SHALL be returned and the target SHALL stay unchanged.

#### Scenario: Directory not writable

- **WHEN** a Go test (skipped when it runs as root) points the service at a directory with mode `0555` that holds a
  writable `providers.json` and a writable `.env`, then an admin adds a provider and stores an API key
- **THEN** both requests succeed, both files hold the new content, and the directory has no `.tmp` file

#### Scenario: Rename not possible

- **WHEN** the rename of the temporary file fails (simulated in a test)
- **THEN** the target is written in place, the temporary file is removed and the request succeeds

### Requirement: Private .env file

Every `.env` file the service creates or writes SHALL end with permission mode `0600`, also after an in-place write. The
service SHALL set the mode before it writes; when the mode cannot be set, it SHALL NOT write the file and the request
SHALL fail.

#### Scenario: New file

- **WHEN** an admin stores an API key through `PUT /admin/api-keys/{name}` and `.env` did not exist
- **THEN** the created `.env` has mode `0600`

#### Scenario: Existing file written in place

- **WHEN** `.env` exists with mode `0644` and the write falls back to an in-place write
- **THEN** `.env` has mode `0600` afterwards

#### Scenario: Mode cannot be set

- **WHEN** the write falls back to an in-place write of `.env` and setting mode `0600` fails (simulated in a Go test),
  then an admin stores an API key through `PUT /admin/api-keys/{name}`
- **THEN** the response is `500`, `.env` is byte-identical and the process environment value is unchanged
