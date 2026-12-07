# Spec Delta: user-api-tokens

## Purpose

Defines how a personal Bearer token (`ppm_…`) authenticates a user and how tokens are created and revoked.

## ADDED Requirements

### Requirement: Bearer token resolves its user

A request with a valid, unrevoked, unexpired `Authorization: Bearer ppm_…` token SHALL be authenticated as the token's
user with that user's current role; any other Bearer token SHALL be answered with `401`.

#### Scenario: Valid token

- **WHEN** a token of an existing user is presented
- **THEN** the user is resolved (`GetUserByID` selects the columns of `GetUserByEmail`) and the request passes the
  authentication of its path

#### Scenario: Unknown token

- **WHEN** a token that is not stored is presented
- **THEN** the answer is `401`

### Requirement: Token creation needs a session

`POST /auth/tokens` SHALL answer `403` to a request authenticated by a Bearer token and SHALL create no token.

#### Scenario: Bearer token tries to mint a token

- **WHEN** a request to `POST /auth/tokens` carries a valid Bearer token of a user with role `user`
- **THEN** the answer is `403` and `CreateUserAPIToken` is not called

### Requirement: Deleting a user revokes the user's tokens

`DeleteUser` SHALL mark all API tokens of the user revoked in the same transaction that deletes the user.

#### Scenario: User deleted

- **WHEN** `DeleteUser("user-1")` runs
- **THEN** `UPDATE user_api_tokens SET revoked = TRUE WHERE user_id = $1` and `DELETE FROM users WHERE id = $1` run in one
  transaction that commits
