# Spec Delta: admin-scripts

## Purpose

Defines how the helper scripts in `scripts/` handle the admin credential, so that a missing key stops the script instead
of silently using a placeholder and no credential appears in a process list.

## ADDED Requirements

### Requirement: Model refresh script fails closed

`scripts/update_models.sh` SHALL stop with a non-zero exit code and an error message that names `ADMIN_API_KEY` when that
variable is unset or empty, and SHALL send no HTTP request in that case. The script SHALL contain no fallback key value.

#### Scenario: Key missing

- **WHEN** the script runs in an empty temporary directory without `ADMIN_API_KEY`, with a stub `curl` first on `PATH`
  that counts its calls
- **THEN** it exits non-zero, its error output names `ADMIN_API_KEY`, and the stub reports `0` calls

#### Scenario: No placeholder in the script

- **WHEN** `grep -c 'ADMIN_API_KEY:-' scripts/update_models.sh` runs
- **THEN** it prints `0`

### Requirement: Credentials never on the command line

The helper scripts SHALL pass the admin key or a bearer token to `curl` through standard input (`-H @-`), never as a
command-line argument.

#### Scenario: Key set

- **WHEN** `scripts/update_models.sh` runs with `ADMIN_API_KEY=test-key` and a stub `curl` that records its arguments and
  its standard input
- **THEN** the stub receives the `X-API-Key` header on standard input, and the recorded arguments contain `0` occurrences
  of `test-key`

#### Scenario: Chat smoke script with a token

- **WHEN** `scripts/test_chat_request.sh` runs with `PIPIMINK_API_KEY=ppm_test` and the same stub `curl`
- **THEN** the recorded arguments contain `0` occurrences of `ppm_test`
