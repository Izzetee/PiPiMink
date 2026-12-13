# Spec Delta: user-api-tokens

## Purpose

Defines how a personal Bearer token (`ppm_…`) authenticates a user and how tokens are created and revoked.

## ADDED Requirements

### Requirement: Default token lifetime

`POST /auth/tokens` SHALL give a token created without `expires_in` the expiry `now + USER_TOKEN_DEFAULT_TTL`, or no
expiry when `USER_TOKEN_DEFAULT_TTL` is `0`, and SHALL return the expiry as `expiresAt` (RFC 3339, `null` for no
expiry). `USER_TOKEN_DEFAULT_TTL` defaults to `2160h`.

#### Scenario: Default expiry

- **WHEN** a signed-in user creates a token without `expires_in` and the default lifetime is `2160h`
- **THEN** the answer is `201`, `expiresAt` is about 90 days after the request, and the stored row has the same
  `expires_at` (`cmd/server/token_handlers_test.go`, sqlmock test of the insert in `internal/database/`)

#### Scenario: No default expiry

- **WHEN** both `USER_TOKEN_MAX_TTL` and `USER_TOKEN_DEFAULT_TTL` are `0` and a token is created without `expires_in`
- **THEN** `expiresAt` is `null` and the stored `expires_at` is `NULL`

### Requirement: Requested lifetime is bounded

`POST /auth/tokens` SHALL accept the optional `expires_in` as a Go duration string. An absent or empty `expires_in`
SHALL mean the default lifetime. A non-empty value SHALL be answered with `400`, and no token SHALL be created, when it
is not parseable, not positive or longer than `USER_TOKEN_MAX_TTL` (when that is not `0`). `USER_TOKEN_MAX_TTL` defaults
to `8760h`.

#### Scenario: Valid requested lifetime

- **WHEN** a signed-in user creates a token with `expires_in` `720h` and the maximum is `8760h`
- **THEN** the answer is `201` and `expiresAt` is about 30 days after the request

#### Scenario: Invalid requested lifetime

- **WHEN** `expires_in` is `abc`, `0s`, `-1h` or `8761h` with the maximum `8760h`
- **THEN** each answer is `400` with a message naming `expires_in`, and `CreateUserAPIToken` is not called

#### Scenario: Empty requested lifetime

- **WHEN** a signed-in user creates a token with the body `{"name":"ci","expires_in":""}`, and again with
  `{"name":"ci"}`
- **THEN** both answers are `201` with the default lifetime in `expiresAt` (`cmd/server/token_handlers_test.go`)

#### Scenario: No cap

- **WHEN** `USER_TOKEN_MAX_TTL` is `0` and `expires_in` is `87600h`
- **THEN** the answer is `201`

### Requirement: Lifetime settings are consistent

Both settings SHALL be non-negative durations. `USER_TOKEN_MAX_TTL=0` means no cap, and only then may
`USER_TOKEN_DEFAULT_TTL` be `0`; with a non-zero maximum the default is positive and at most the maximum. One function
SHALL serve `Load()`, which fails on a violation, and `PATCH /admin/settings`, which validates before it writes and, on
a failure, answers `400` and changes nothing.

#### Scenario: Default zero with a cap

- **WHEN** `USER_TOKEN_DEFAULT_TTL=0` and `USER_TOKEN_MAX_TTL=8760h` are set at start
- **THEN** `Load()` returns an error naming both variables (`internal/config` test)

#### Scenario: PATCH that breaks the rule

- **WHEN** an admin patches `USER_TOKEN_DEFAULT_TTL` to `0` while `USER_TOKEN_MAX_TTL` is `8760h`, or patches the
  default to `9000h`
- **THEN** each answer is `400`, `GET /admin/settings` shows the old values and the configuration file is unchanged
  (settings handler test)

#### Scenario: PATCH with a value that is not a duration

- **WHEN** an admin patches `USER_TOKEN_MAX_TTL` to `soon`, or to `-1h`, or sends `USER_TOKEN_DEFAULT_TTL` twice in one
  request
- **THEN** each answer is `400` and neither the running values nor the configuration file changed (no write happened
  before the validation)

#### Scenario: Unparseable value at start

- **WHEN** `USER_TOKEN_MAX_TTL=soon` is set at start
- **THEN** `Load()` returns an error naming the variable (`internal/config` test)

#### Scenario: PATCH of both values

- **WHEN** an admin patches `USER_TOKEN_MAX_TTL` to `0` and `USER_TOKEN_DEFAULT_TTL` to `0` in one request
- **THEN** the answer is `200` and both values are stored

### Requirement: Expired tokens are rejected

A Bearer token whose `expires_at` is in the past SHALL be answered with `401` on every endpoint that requires a user.

#### Scenario: Expired token

- **WHEN** a token with `expires_at` one second in the past is presented
- **THEN** the answer is `401` (live database test, run with `scripts/df-check.sh --db`)

### Requirement: Tokens without expiry stay valid

A token with `expires_at` `NULL` SHALL keep authenticating until revoked. No migration or start-up step SHALL set an
expiry on a token that exists before this change.

#### Scenario: Existing token

- **WHEN** a token row with `expires_at` `NULL` is presented
- **THEN** it authenticates as before (live database test, run with `scripts/df-check.sh --db`)

## MODIFIED Requirements

### Requirement: Token creation needs a session

`POST /auth/tokens` SHALL answer `403` to a request authenticated by a Bearer token, with or without `expires_in`, and
SHALL create no token.

#### Scenario: Bearer token tries to mint a token

- **WHEN** a request to `POST /auth/tokens` carries a valid Bearer token of a user with role `user`
- **THEN** the answer is `403` and `CreateUserAPIToken` is not called

#### Scenario: Bearer-authenticated token creation stays 403

- **WHEN** a request to `POST /auth/tokens` carries a valid Bearer token and the body `{"expires_in":"1h"}`, and again
  with an empty body
- **THEN** both answers are `403`, `CreateUserAPIToken` is not called and no token is created
  (`cmd/server/token_handlers_test.go`)
