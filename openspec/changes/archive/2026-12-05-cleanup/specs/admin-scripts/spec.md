# Spec Delta: admin-scripts

## Purpose

Defines how the helper scripts in `scripts/` handle the admin credential, so that a missing key stops the script instead
of silently using a placeholder and no credential appears in a process list.

## ADDED Requirements

### Requirement: Model refresh script fails closed

`scripts/update_models.sh` SHALL take `ADMIN_API_KEY` from the environment only, SHALL NOT read or execute `.env`, and
SHALL stop with a non-zero exit code and an error message that names `ADMIN_API_KEY` when that variable is unset or
empty, sending no HTTP request in that case. The script SHALL contain no fallback key value.

#### Scenario: Key missing

- **WHEN** the script runs in an empty temporary directory without `ADMIN_API_KEY`, with a stub `curl` first on `PATH`
  that counts its calls
- **THEN** it exits non-zero, its error output names `ADMIN_API_KEY`, and the stub reports `0` calls

#### Scenario: Script ignores .env

- **WHEN** the script runs without `ADMIN_API_KEY` in the environment, in a temporary directory whose `.env` sets
  `ADMIN_API_KEY=from-dotenv` and contains a line that would create a marker file when sourced, with the counting stub
  `curl` first on `PATH`
- **THEN** it exits non-zero, the stub reports `0` calls and the marker file does not exist

#### Scenario: No placeholder in the script

- **WHEN** `grep -c 'ADMIN_API_KEY:-' scripts/update_models.sh` runs
- **THEN** it prints `0`

### Requirement: Credentials never on the command line

The helper scripts SHALL pass the admin key or a bearer token to `curl` through standard input (`-H @-`), never as a
command-line argument; a request body SHALL then come from a file, so header and body both reach the server.

#### Scenario: Key set

- **WHEN** `scripts/update_models.sh` runs with `ADMIN_API_KEY=test-key` and a stub `curl` that records its arguments and
  its standard input
- **THEN** the stub receives the `X-API-Key` header on standard input, and the recorded arguments contain `0` occurrences
  of `test-key`

#### Scenario: Chat smoke script with a token

- **WHEN** `scripts/test_chat_request.sh` runs once with `PIPIMINK_API_KEY=ppm_test` and once with
  `PIPIMINK_API_KEY=test-admin-key`, with a stub `curl` that records its arguments, its standard input and the content
  of the file named by `--data-binary @<file>`
- **THEN** every recorded call has `Authorization: Bearer ppm_test` (first run) or `X-API-Key: test-admin-key` (second
  run) on standard input, a recorded body that is valid JSON with a `message` or `messages` field, for both the `/chat`
  and the `/v1/chat/completions` calls, and the recorded arguments contain `0` occurrences of either credential

#### Scenario: Chat smoke script without a token

- **WHEN** `scripts/test_chat_request.sh` runs without `PIPIMINK_API_KEY` and the same stub `curl`
- **THEN** no call has `-H @-` in its arguments, and every call still has a recorded JSON body
